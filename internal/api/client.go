// Package api sends requests to the Hoxly API: bearer auth, retries with
// backoff and Retry-After, and an Idempotency-Key reused across retries.
package api

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	mrand "math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Client holds what every request needs.
type Client struct {
	APIKey     string
	BaseURL    string
	UserAgent  string
	Timeout    time.Duration
	MaxRetries int
	HTTP       *http.Client
	// Sleep waits between retries; tests replace it.
	Sleep func(time.Duration)
}

// Request is one call.
type Request struct {
	Method string
	Path   string
	Query  url.Values
	// Body is sent as JSON when not nil. Use json.RawMessage for bytes you already have.
	Body any
	// IdempotencyKey is sent as Idempotency-Key when not empty.
	IdempotencyKey string
}

// Response is a successful answer.
type Response struct {
	Status      int
	Body        []byte
	ContentType string
	RequestID   string
}

// KeyPrefix starts every Hoxly API key.
const KeyPrefix = "hxk_"

var keyPattern = regexp.MustCompile(`^hxk_[A-Za-z0-9_-]{43}$`)

// ValidKey reports whether key has the shape of a Hoxly API key: hxk_ and 43
// base64url characters.
func ValidKey(key string) bool { return keyPattern.MatchString(key) }

// Loopback reports whether a URL's host name is this machine.
func Loopback(hostname string) bool {
	return hostname == "localhost" || hostname == "127.0.0.1" || hostname == "::1"
}

// CheckBaseURL refuses anything but HTTPS, except http to this machine,
// because the API key goes with every request.
func CheckBaseURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("the base URL %q is not a valid URL", raw)
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && Loopback(u.Hostname())) {
		return "", errors.New("the base URL must use https:// (http:// is only allowed for localhost)")
	}
	return strings.TrimRight(raw, "/"), nil
}

// NewIdempotencyKey returns a random UUID v4.
func NewIdempotencyKey() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// DefaultUserAgent is hoxly-cli/<version> go/<version> (<os>; <arch>).
func DefaultUserAgent(version string) string {
	return fmt.Sprintf("hoxly-cli/%s %s (%s; %s)", version, strings.Replace(runtime.Version(), "go", "go/", 1), runtime.GOOS, runtime.GOARCH)
}

// Repeatable reports whether sending r twice does what sending it once does:
// GET, HEAD, PUT and DELETE, and any request with an Idempotency-Key. Hoxly's
// POST and PATCH operations without one (bulk price changes, publishing a
// schedule) are not, so they are retried only when the API refused them
// before doing anything (429).
func (r Request) Repeatable() bool {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodPut, http.MethodDelete:
		return true
	}
	return r.IdempotencyKey != ""
}

func retryable(r Request, status int) bool {
	if status == 429 {
		return true
	}
	return r.Repeatable() && (status == 408 || status >= 500)
}

// Do sends the request, retrying 429 and, for requests that can be repeated,
// network errors, timeouts, 408 and 5xx. A non-2xx answer comes back as *Error.
func (c *Client) Do(ctx context.Context, r Request) (*Response, error) {
	if c.APIKey == "" {
		return nil, errors.New("no API key: run `hoxly login`, set HOXLY_API_KEY or pass --api-key")
	}
	target := c.BaseURL + r.Path
	if len(r.Query) > 0 {
		target += "?" + r.Query.Encode()
	}
	var body []byte
	if r.Body != nil {
		var err error
		if body, err = json.Marshal(r.Body); err != nil {
			return nil, err
		}
	}
	httpClient := c.HTTP
	if httpClient == nil {
		// Redirects are not followed, so the API key is never sent to another URL.
		httpClient = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	sleep := c.Sleep
	if sleep == nil {
		sleep = time.Sleep
	}
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}

	for attempt := 0; ; attempt++ {
		res, err := c.attempt(ctx, httpClient, timeout, r, target, body)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if attempt < c.MaxRetries && r.Repeatable() {
				sleep(backoff(attempt))
				continue
			}
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				return nil, &ConnectionError{Message: fmt.Sprintf("the request timed out after %s", timeout), Err: err}
			}
			return nil, &ConnectionError{Message: "could not reach the Hoxly API", Err: err}
		}
		if res.Status >= 200 && res.Status < 300 {
			return &Response{Status: res.Status, Body: res.Body, ContentType: res.Header.Get("Content-Type"), RequestID: requestID(res.Header)}, nil
		}
		if retryable(r, res.Status) && attempt < c.MaxRetries {
			if d, ok := retryAfter(res.Header); ok {
				sleep(d)
			} else {
				sleep(backoff(attempt))
			}
			continue
		}
		e := errorFrom(res.Status, res.Body, res.Header)
		e.Method = r.Method
		return nil, e
	}
}

type rawResponse struct {
	Status int
	Header http.Header
	Body   []byte
}

func (c *Client) attempt(ctx context.Context, hc *http.Client, timeout time.Duration, r Request, target string, body []byte) (*rawResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, r.Method, target, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.UserAgent)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if r.IdempotencyKey != "" {
		req.Header.Set("Idempotency-Key", r.IdempotencyKey)
	}
	res, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	return &rawResponse{Status: res.StatusCode, Header: res.Header, Body: b}, nil
}

// requestID is the id the API or its edge gave the request, if any.
func requestID(h http.Header) string {
	for _, k := range []string{"Request-Id", "X-Request-Id"} {
		if v := h.Get(k); v != "" {
			return v
		}
	}
	return ""
}

// retryAfter reads Retry-After in seconds, up to a minute.
func retryAfter(h http.Header) (time.Duration, bool) {
	s, err := strconv.ParseFloat(h.Get("Retry-After"), 64)
	if err != nil || s < 0 || s > 60 || math.IsNaN(s) {
		return 0, false
	}
	return time.Duration(s * float64(time.Second)), true
}

// backoff is 0.5 s doubled per attempt up to 8 s, with jitter in its upper half.
func backoff(attempt int) time.Duration {
	base := math.Min(500*math.Pow(2, float64(attempt)), 8000)
	ms := base/2 + mrand.Float64()*(base/2)
	return time.Duration(ms * float64(time.Millisecond))
}
