package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// Error is a non-2xx answer from the API: {"error": {"code", "message", "details"?}}.
type Error struct {
	Status  int
	Code    string
	Message string
	// Details is the error's details as sent, such as the fields a 400 refused.
	Details   json.RawMessage
	RequestID string
	// Method of the request, to explain a 403 on a write.
	Method string
	// Body is the answer as received.
	Body []byte
}

func (e *Error) Error() string {
	details := []string{fmt.Sprintf("status %d", e.Status)}
	if e.Code != "" {
		details = append(details, "code "+e.Code)
	}
	if e.RequestID != "" {
		details = append(details, "request "+e.RequestID)
	}
	msg := fmt.Sprintf("%s (%s)", e.Message, strings.Join(details, ", "))
	if d := e.detailLines(); d != "" {
		msg += "\n" + d
	}
	return msg
}

// detailLines shows validation details ([{path, message}]) one per line, and
// anything else as compact JSON.
func (e *Error) detailLines() string {
	if len(bytes.TrimSpace(e.Details)) == 0 || string(e.Details) == "null" {
		return ""
	}
	var issues []struct {
		Path    string `json:"path"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(e.Details, &issues); err == nil && len(issues) > 0 && issues[0].Message != "" {
		lines := make([]string, len(issues))
		for i, is := range issues {
			if is.Path == "" {
				lines[i] = "  - " + is.Message
			} else {
				lines[i] = fmt.Sprintf("  - %s: %s", is.Path, is.Message)
			}
		}
		return strings.Join(lines, "\n")
	}
	var buf bytes.Buffer
	if json.Compact(&buf, e.Details) != nil {
		return ""
	}
	return "  details: " + buf.String()
}

// Hint is advice for errors with a usual cause, or "".
func (e *Error) Hint() string {
	switch {
	case e.Status == 401:
		return "The API did not accept the key: check it, or run hoxly login with a new one."
	case e.Status == 403 && e.Code == "PLAN_REQUIRED":
		return ""
	case e.Status == 403 && e.Method != "" && e.Method != http.MethodGet && e.Method != http.MethodHead:
		return "A read-only key can only send GET requests. To change data, use a key with write access (Dashboard › Settings › API)."
	case e.Status == 403:
		return "The key may lack a scope this operation needs; the command's help lists them."
	}
	return ""
}

// ConnectionError is a request that got no answer.
type ConnectionError struct {
	Message string
	Err     error
}

func (e *ConnectionError) Error() string { return e.Message + ": " + e.Err.Error() }
func (e *ConnectionError) Unwrap() error { return e.Err }

func errorFrom(status int, body []byte, h http.Header) *Error {
	var env struct {
		Error struct {
			Code    string          `json:"code"`
			Message string          `json:"message"`
			Details json.RawMessage `json:"details"`
		} `json:"error"`
	}
	_ = json.Unmarshal(body, &env)
	e := &Error{
		Status:    status,
		Code:      env.Error.Code,
		Message:   env.Error.Message,
		Details:   env.Error.Details,
		RequestID: requestID(h),
		Body:      body,
	}
	if e.Message == "" {
		e.Message = fmt.Sprintf("the Hoxly API answered %d", status)
	}
	return e
}
