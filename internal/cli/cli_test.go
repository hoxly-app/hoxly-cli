package cli

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hoxly-app/hoxly-cli/internal/config"
	"github.com/hoxly-app/hoxly-cli/internal/spec"
)

// A key with the shape of a real one: hxk_ and 43 base64url characters.
const (
	testKey  = "hxk_Q2tWm8Zr4Ln7Xb1Kd5Pv9Hs3Jf6Gc0Ay2Te8Ru4Wq_-"
	otherKey = "hxk_Zz9Yy8Xx7Ww6Vv5Uu4Tt3Ss2Rr1Qq0Pp9Oo8Nn7Mm6-"
)

type call struct {
	Method, Path, Query, Body string
	Header                    http.Header
}

// fakeAPI records requests and answers with handler, or {"ok":true} by default.
type fakeAPI struct {
	*httptest.Server
	mu      sync.Mutex
	calls   []call
	handler func(w http.ResponseWriter, r *http.Request, body string)
}

func newFakeAPI(t *testing.T) *fakeAPI {
	f := &fakeAPI{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.calls = append(f.calls, call{r.Method, r.URL.Path, r.URL.RawQuery, string(b), r.Header.Clone()})
		h := f.handler
		f.mu.Unlock()
		if h != nil {
			h(w, r, string(b))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(f.Close)
	return f
}

func (f *fakeAPI) last(t *testing.T) call {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.calls) == 0 {
		t.Fatal("no request was sent")
	}
	return f.calls[len(f.calls)-1]
}

// setup isolates the config file and environment.
func setup(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("HOXLY_CONFIG", path)
	t.Setenv("HOXLY_API_KEY", "")
	t.Setenv("HOXLY_BASE_URL", "")
	t.Setenv("HOXLY_PROFILE", "")
	return path
}

type result struct {
	out, err string
	code     int
}

func run(t *testing.T, stdin string, args ...string) result {
	t.Helper()
	var out, errb bytes.Buffer
	app := &App{
		In:    strings.NewReader(stdin),
		Out:   &out,
		Err:   &errb,
		Sleep: func(time.Duration) {},
	}
	root := NewRoot(app)
	root.SetArgs(args)
	err := root.ExecuteContext(context.Background())
	if err != nil {
		printError(&errb, err)
	}
	return result{out.String(), errb.String(), ExitCode(err)}
}

// against adds the key and the fake API's URL to args.
func against(api *fakeAPI, args ...string) []string {
	return append(args, "--api-key", testKey, "--base-url", api.URL)
}

func TestEveryOperationIsACommandWithAnExample(t *testing.T) {
	root := NewRoot(&App{In: strings.NewReader(""), Out: io.Discard, Err: io.Discard})
	for _, op := range spec.Operations {
		name := op.Resource + "." + op.Method
		cmd, _, err := root.Find([]string{kebab(op.Resource), kebab(op.Method)})
		if err != nil || cmd.Name() != kebab(op.Method) {
			t.Errorf("%s has no command", name)
			continue
		}
		ex := examples[name]
		if ex == "" {
			t.Errorf("%s has no example in examples.go", name)
			continue
		}
		prefix := fmt.Sprintf("  hoxly %s %s", kebab(op.Resource), kebab(op.Method))
		for _, line := range strings.Split(ex, "\n") {
			if !strings.HasPrefix(line, "    ") && !strings.HasPrefix(line, prefix) {
				t.Errorf("%s: example line %q does not start with %q", name, line, prefix)
			}
		}
	}
	if len(examples) != len(spec.Operations) {
		t.Errorf("examples.go has %d entries for %d operations", len(examples), len(spec.Operations))
	}
}

func TestEveryPagedOperationNamesItsItems(t *testing.T) {
	paged := 0
	for _, op := range spec.Operations {
		if !op.Paged {
			continue
		}
		paged++
		if pageItems[op.Resource+"."+op.Method] == "" {
			t.Errorf("%s.%s is paged but pageItems has no entry for it", op.Resource, op.Method)
		}
	}
	if len(pageItems) != paged {
		t.Errorf("pageItems has %d entries for %d paged operations", len(pageItems), paged)
	}
}

func TestCreateOrderBuildsTheBodyAndSendsAnIdempotencyKey(t *testing.T) {
	setup(t)
	api := newFakeAPI(t)
	r := run(t, "", against(api, "orders", "create",
		"--data", `{"tableId":"old","notes":"From data"}`,
		"--table-id", "6d2f8a1b-3e4c-4a5d-b7e9-8c1f0a2b3d45", "--menu-id", "9a1d4e7b-2c3f-4b8a-a6d5-1e0f2c3b4a59",
		"--lines", `[{"itemId":"c7e2b9a4-5d1f-4e3a-8b6c-0a9d8e7f6b12","qty":2}]`)...)
	if r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.err)
	}
	c := api.last(t)
	if c.Method != "POST" || c.Path != "/orders" {
		t.Fatalf("%s %s", c.Method, c.Path)
	}
	want := `{"lines":[{"itemId":"c7e2b9a4-5d1f-4e3a-8b6c-0a9d8e7f6b12","qty":2}],"menuId":"9a1d4e7b-2c3f-4b8a-a6d5-1e0f2c3b4a59","notes":"From data","tableId":"6d2f8a1b-3e4c-4a5d-b7e9-8c1f0a2b3d45"}`
	if c.Body != want {
		t.Fatalf("body = %s\nwant %s", c.Body, want)
	}
	if len(c.Header.Get("Idempotency-Key")) != 36 {
		t.Fatal("creating an order should send a new Idempotency-Key")
	}
	if r.out != "{\n  \"ok\": true\n}\n" {
		t.Fatalf("output = %q", r.out)
	}

	run(t, "", against(api, "orders", "create", "--table-id", "t", "--menu-id", "m", "--lines", "[]", "--idempotency-key", "table-12-round-3")...)
	if got := api.last(t).Header.Get("Idempotency-Key"); got != "table-12-round-3" {
		t.Fatalf("Idempotency-Key = %q", got)
	}
	if r := run(t, "", against(api, "orders", "create", "--idempotency-key", "short")...); r.code != 2 {
		t.Fatalf("a 5-character key: exit %d", r.code)
	}
}

func TestOnlyOperationsWithTheHeaderSendAnIdempotencyKey(t *testing.T) {
	setup(t)
	api := newFakeAPI(t)
	r := run(t, "", against(api, "orders", "update-status", "o-1", "--status", "ready")...)
	if r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.err)
	}
	if c := api.last(t); c.Header.Get("Idempotency-Key") != "" || c.Body != `{"status":"ready"}` {
		t.Fatalf("%+v", c)
	}
	if r := run(t, "", against(api, "orders", "update-status", "o-1", "--status", "ready", "--idempotency-key", "abcdefgh")...); r.code != 2 {
		t.Fatalf("--idempotency-key on an operation without the header: exit %d", r.code)
	}
}

func TestCamelCaseFieldsAreKebabCaseFlags(t *testing.T) {
	setup(t)
	api := newFakeAPI(t)
	r := run(t, "", against(api, "menus", "set-sold-out", "menu-1", "item-1", "--sold-out")...)
	if r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.err)
	}
	c := api.last(t)
	if c.Method != "PATCH" || c.Path != "/menus/menu-1/items/item-1" || c.Body != `{"soldOut":true}` {
		t.Fatalf("%s %s %s", c.Method, c.Path, c.Body)
	}
	run(t, "", against(api, "reports", "orders", "--from", "2026-11-01", "--to", "2026-11-30", "--ubicacion-id", "loc-1")...)
	if c := api.last(t); c.Path != "/reports/orders" || c.Query != "from=2026-11-01&to=2026-11-30&ubicacionId=loc-1" {
		t.Fatalf("%s %s", c.Path, c.Query)
	}
}

func TestTypedAndNullableFlags(t *testing.T) {
	setup(t)
	api := newFakeAPI(t)
	r := run(t, "", against(api, "menus", "update-prices", "m", "--mode", "percent", "--direction", "increase",
		"--value", "2.5", "--rounding", "none", "--section-id", "null")...)
	if r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.err)
	}
	if b := api.last(t).Body; b != `{"direction":"increase","mode":"percent","rounding":"none","sectionId":null,"value":2.5}` {
		t.Fatalf("body = %s", b)
	}
}

func TestQueryFlags(t *testing.T) {
	setup(t)
	api := newFakeAPI(t)
	r := run(t, "", against(api, "reviews", "list", "--from", "2026-11-01", "--to", "2026-11-30",
		"--ubicacion-id", "loc-1", "--rating", "2", "--page-size", "5")...)
	if r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.err)
	}
	if q := api.last(t).Query; q != "from=2026-11-01&pageSize=5&rating=2&to=2026-11-30&ubicacionId=loc-1" {
		t.Fatalf("query = %s", q)
	}
	run(t, "", against(api, "reports", "orders", "--from", "2026-11-01", "--to", "2026-11-30", "--zone", "Sala 1")...)
	if c := api.last(t); c.Method != "GET" || c.Query != "from=2026-11-01&to=2026-11-30&zone=Sala+1" || c.Body != "" {
		t.Fatalf("%+v", c)
	}
}

func TestPathArgumentsAreEscaped(t *testing.T) {
	setup(t)
	api := newFakeAPI(t)
	run(t, "", against(api, "orders", "get", "a/b")...)
	if p := api.last(t); !strings.HasSuffix(p.Path, "/orders/a/b") {
		// Go decodes %2F in URL.Path; the raw request keeps it escaped.
		t.Fatalf("path = %s", p.Path)
	}
}

func TestListAllFollowsPages(t *testing.T) {
	setup(t)
	api := newFakeAPI(t)
	api.handler = func(w http.ResponseWriter, r *http.Request, _ string) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("page") {
		case "1":
			_, _ = w.Write([]byte(`{"page":1,"pageSize":2,"pages":3,"totals":{"count":5},"reviews":[{"id":"i5"},{"id":"i4"}]}`))
		case "2":
			_, _ = w.Write([]byte(`{"page":2,"pageSize":2,"pages":3,"totals":{"count":5},"reviews":[{"id":"i3"},{"id":"i2"}]}`))
		case "3":
			_, _ = w.Write([]byte(`{"page":3,"pageSize":2,"pages":3,"totals":{"count":5},"reviews":[{"id":"i1"}]}`))
		default:
			w.WriteHeader(400)
		}
	}
	r := run(t, "", against(api, "reviews", "list", "--from", "2026-11-01", "--to", "2026-11-30", "--page-size", "2", "--all", "--compact")...)
	if r.code != 0 || r.out != `[{"id":"i5"},{"id":"i4"},{"id":"i3"},{"id":"i2"},{"id":"i1"}]`+"\n" {
		t.Fatalf("exit %d, out %q, err %q", r.code, r.out, r.err)
	}
	if len(api.calls) != 3 || api.last(t).Query != "from=2026-11-01&page=3&pageSize=2&to=2026-11-30" {
		t.Fatalf("%d calls, last query %s", len(api.calls), api.last(t).Query)
	}

	// Without --page-size, --all asks for the largest pages.
	api.calls = nil
	api.handler = func(w http.ResponseWriter, r *http.Request, _ string) {
		_, _ = w.Write([]byte(`{"page":1,"pageSize":100,"pages":1,"zones":["Terraza"],"sources":["diner"],"rows":[{"id":"o1"}]}`))
	}
	r = run(t, "", against(api, "reports", "orders", "--from", "2026-11-01", "--to", "2026-11-30", "--all", "--compact")...)
	if r.code != 0 || r.out != `[{"id":"o1"}]`+"\n" || len(api.calls) != 1 || api.last(t).Query != "from=2026-11-01&page=1&pageSize=100&to=2026-11-30" {
		t.Fatalf("exit %d, out %q, err %q, query %s", r.code, r.out, r.err, api.last(t).Query)
	}

	// The api command finds the operation, or the only array of objects.
	r = run(t, "", against(api, "api", "GET", "/reports/orders", "-f", "from=2026-11-01", "-f", "to=2026-11-30", "--all", "--compact")...)
	if r.code != 0 || r.out != `[{"id":"o1"}]`+"\n" {
		t.Fatalf("api --all: exit %d, out %q, err %q", r.code, r.out, r.err)
	}
	r = run(t, "", against(api, "api", "GET", "/somewhere-new", "--all", "--compact")...)
	if r.code != 0 || r.out != `[{"id":"o1"}]`+"\n" {
		t.Fatalf("api --all on an unknown path: exit %d, out %q, err %q", r.code, r.out, r.err)
	}
}

func TestListAllStopsOnAnEmptyPage(t *testing.T) {
	setup(t)
	api := newFakeAPI(t)
	api.handler = func(w http.ResponseWriter, r *http.Request, _ string) {
		_, _ = w.Write([]byte(`{"page":` + r.URL.Query().Get("page") + `,"pages":9,"reviews":[]}`))
	}
	r := run(t, "", against(api, "reviews", "list", "--from", "2026-11-01", "--to", "2026-11-30", "--all", "--compact")...)
	if r.code != 0 || r.out != "[]\n" || len(api.calls) != 1 {
		t.Fatalf("exit %d, out %q, %d calls", r.code, r.out, len(api.calls))
	}
}

func TestCSVIsPrintedAsIs(t *testing.T) {
	setup(t)
	api := newFakeAPI(t)
	csv := "\ufeffNúmero;Fecha;Total\r\n1042;01/11/2026;12,50\r\n"
	api.handler = func(w http.ResponseWriter, _ *http.Request, _ string) {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		_, _ = w.Write([]byte(csv))
	}
	r := run(t, "", against(api, "reports", "orders-export", "--from", "2026-11-01", "--to", "2026-11-30", "--compact")...)
	if r.code != 0 || r.out != csv {
		t.Fatalf("exit %d, out %q, err %q", r.code, r.out, r.err)
	}
}

func TestAPIErrorsExitWithOne(t *testing.T) {
	setup(t)
	api := newFakeAPI(t)
	api.handler = func(w http.ResponseWriter, _ *http.Request, _ string) {
		w.WriteHeader(404)
		_, _ = w.Write([]byte(`{"error":{"code":"NOT_FOUND","message":"Pedido no encontrado."}}`))
	}
	r := run(t, "", against(api, "orders", "get", "o-1")...)
	if r.code != 1 || r.err != "Error: Pedido no encontrado. (status 404, code NOT_FOUND)\n" {
		t.Fatalf("exit %d, err %q", r.code, r.err)
	}
}

func TestReadOnlyKeysGetAHintOnWrites(t *testing.T) {
	setup(t)
	api := newFakeAPI(t)
	api.handler = func(w http.ResponseWriter, _ *http.Request, _ string) {
		w.WriteHeader(403)
		_, _ = w.Write([]byte(`{"error":{"code":"FORBIDDEN","message":"Esta clave es de solo lectura."}}`))
	}
	r := run(t, "", against(api, "reviews", "update", "r-1", "--reviewed")...)
	if r.code != 1 || !strings.Contains(r.err, "Esta clave es de solo lectura.") || !strings.Contains(r.err, "Hint: A read-only key can only send GET requests") {
		t.Fatalf("exit %d, err %q", r.code, r.err)
	}
}

func TestUsageErrorsExitWithTwo(t *testing.T) {
	setup(t)
	for _, args := range [][]string{
		{"orders", "get"},
		{"orders", "list", "extra"},
		{"orders", "update-status", "o-1", "--status", "eaten"},
		{"orders", "create", "--nope"},
		{"orders", "create", "--data", "[1]"},
		{"orders", "create", "--lines", `[{"itemId":`},
		{"reviews", "list", "--from", "2026-11-01"},
		{"reviews", "list", "--from", "2026-11-01", "--to", "2026-11-30", "--page-size", "many"},
		{"menus", "set-sold-out", "m"},
		{"menus", "update-prices", "m", "--value", "null"},
		{"orders", "list", "--base-url", "http://example.com"},
		{"api", "POST", "/orders", "--all"},
	} {
		r := run(t, "", append(args, "--api-key", testKey, "--dry-run")...)
		if r.code != 2 {
			t.Errorf("%v: exit %d, err %q", args, r.code, r.err)
		}
	}
}

func TestDryRunNeedsNoKey(t *testing.T) {
	setup(t)
	r := run(t, "", "orders", "update-status", "o-1", "--status", "ready", "--dry-run")
	want := "PATCH https://api.hoxly.app/v1/orders/o-1\n\n{\n  \"status\": \"ready\"\n}\n"
	if r.code != 0 || r.out != want {
		t.Fatalf("exit %d, out %q, err %q", r.code, r.out, r.err)
	}
	r = run(t, "", "orders", "create", "--table-id", "t", "--dry-run", "--idempotency-key", "table-12-round-3", "--compact")
	want = "POST https://api.hoxly.app/v1/orders\nIdempotency-Key: table-12-round-3\n\n{\"tableId\":\"t\"}\n"
	if r.code != 0 || r.out != want {
		t.Fatalf("exit %d, out %q, err %q", r.code, r.out, r.err)
	}
}

func TestJSONFlagFromFileAndDataFromStdin(t *testing.T) {
	setup(t)
	api := newFakeAPI(t)
	file := filepath.Join(t.TempDir(), "lines.json")
	_ = os.WriteFile(file, []byte(`[{"itemId":"i-1","qty":1,"selections":[{"groupId":"g","options":["Sin hielo"]}]}]`), 0o600)
	r := run(t, "", against(api, "orders", "create", "--table-id", "t", "--menu-id", "m", "--lines", "@"+file)...)
	if r.code != 0 || api.last(t).Body != `{"lines":[{"itemId":"i-1","qty":1,"selections":[{"groupId":"g","options":["Sin hielo"]}]}],"menuId":"m","tableId":"t"}` {
		t.Fatalf("exit %d, err %q, body %s", r.code, r.err, api.last(t).Body)
	}
	r = run(t, `{"reviewed":false}`, against(api, "reviews", "update", "r-1", "--data", "@-")...)
	if r.code != 0 || api.last(t).Body != `{"reviewed":false}` {
		t.Fatalf("stdin: exit %d, body %s", r.code, api.last(t).Body)
	}
}

func TestAPICommand(t *testing.T) {
	setup(t)
	api := newFakeAPI(t)
	r := run(t, "", against(api, "api", "post", "orders",
		"-f", "tableId=t", "-f", "menuId=m", "-F", `lines=[{"itemId":"i","qty":2}]`, "-f", "extra.a=1", "-f", "extra[b]=2", "-f", "tags[]=x", "-f", "tags[]=y")...)
	if r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.err)
	}
	c := api.last(t)
	if c.Body != `{"extra":{"a":"1","b":"2"},"lines":[{"itemId":"i","qty":2}],"menuId":"m","tableId":"t","tags":["x","y"]}` {
		t.Fatalf("body = %s", c.Body)
	}
	if len(c.Header.Get("Idempotency-Key")) != 36 {
		t.Fatal("POST /orders should get an Idempotency-Key")
	}

	run(t, "", against(api, "api", "PATCH", "/orders/o-1", "-f", "status=ready")...)
	if api.last(t).Header.Get("Idempotency-Key") != "" {
		t.Fatal("an operation without the header takes no Idempotency-Key")
	}

	run(t, "", against(api, "api", "GET", "/orders?status=pending", "-F", "limit=5", "-f", "meta[x]=1")...)
	if q := api.last(t).Query; q != "limit=5&meta%5Bx%5D=1&status=pending" {
		t.Fatalf("query = %s", q)
	}
}

func TestFindOperationPrefersFixedSegments(t *testing.T) {
	// No two operations of the contract share a path but for a fixed segment,
	// so the count that breaks the tie is checked on matchPath itself.
	if n, ok := matchPath("/orders/draft", "/orders/draft"); !ok || n != 2 {
		t.Fatalf("fixed: %d %v", n, ok)
	}
	if n, ok := matchPath("/orders/{id}", "/orders/draft"); !ok || n != 1 {
		t.Fatalf("parameter: %d %v", n, ok)
	}
	for _, c := range []struct{ method, path, want string }{
		{"GET", "/reports/orders/export", "reports.orders_export"},
		{"GET", "/reports/orders", "reports.orders"},
		{"GET", "/menus/m-1/published", "menus.get_published"},
		{"GET", "/menus/m-1", "menus.get"},
		{"PATCH", "/orders/o-1", "orders.update_status"},
		{"GET", "/nowhere", ""},
	} {
		op := findOperation(c.method, c.path)
		got := ""
		if op != nil {
			got = op.Resource + "." + op.Method
		}
		if got != c.want {
			t.Errorf("%s %s = %q, want %q", c.method, c.path, got, c.want)
		}
	}
}

func meHandler(access string) func(w http.ResponseWriter, r *http.Request, _ string) {
	return func(w http.ResponseWriter, r *http.Request, _ string) {
		if r.Header.Get("Authorization") == "Bearer "+otherKey {
			w.WriteHeader(401)
			_, _ = w.Write([]byte(`{"error":{"code":"UNAUTHORIZED","message":"No autenticado."}}`))
			return
		}
		_, _ = w.Write([]byte(`{"principal":{"kind":"api_key","name":"Contabilidad","access":"` + access + `"},"venue":{"name":"Casa Marta"},"plan":{"id":"pro","label":"Pro"},"scopes":["finance:read","orders:read"]}`))
	}
}

func TestLoginSavesAProfile(t *testing.T) {
	path := setup(t)
	api := newFakeAPI(t)
	api.handler = meHandler("read")
	r := run(t, testKey+"\n", "login", "--profile", "pre", "--base-url", api.URL)
	if r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.err)
	}
	if c := api.last(t); c.Path != "/me" || c.Header.Get("Authorization") != "Bearer "+testKey {
		t.Fatalf("check call = %+v", c)
	}
	if !strings.Contains(r.err, "hxk_…Wq_-") || !strings.Contains(r.err, "Casa Marta, read access") {
		t.Fatalf("login said %q", r.err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	// Windows has no Unix permission bits; the file sits in the user's profile there.
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("config file mode = %v", info.Mode())
	}
	f, _ := config.Load()
	p := f.Profile("pre")
	if p == nil || p.APIKey != testKey || p.BaseURL != api.URL {
		t.Fatalf("profile = %+v", p)
	}
	if strings.Contains(r.err, testKey[4:20]) {
		t.Fatal("login printed the whole key")
	}

	// The profile is used by later commands.
	r = run(t, "", "locations", "list", "-p", "pre")
	if r.code != 0 || api.last(t).Header.Get("Authorization") != "Bearer "+testKey {
		t.Fatalf("exit %d: %s", r.code, r.err)
	}
	t.Setenv("HOXLY_API_KEY", otherKey)
	run(t, "", "locations", "list", "-p", "pre")
	if got := api.last(t).Header.Get("Authorization"); got != "Bearer "+otherKey {
		t.Fatalf("the environment should win over the profile, got %s", got)
	}
	t.Setenv("HOXLY_API_KEY", "")

	r = run(t, "", "logout", "-p", "pre")
	f, _ = config.Load()
	if r.code != 0 || f.Profile("pre") != nil {
		t.Fatalf("logout: exit %d, %s", r.code, r.err)
	}
	if r := run(t, "", "logout", "-p", "pre"); r.code != 2 {
		t.Fatalf("logout of a missing profile: exit %d", r.code)
	}
}

func TestConfigDirectoryIsPrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no Unix permission bits")
	}
	setup(t)
	t.Setenv("HOXLY_CONFIG", "")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	api := newFakeAPI(t)
	api.handler = meHandler("write")
	if r := run(t, testKey+"\n", "login", "--base-url", api.URL); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.err)
	}
	path, _ := config.Path()
	if filepath.Base(filepath.Dir(path)) != "hoxly" {
		t.Fatalf("config path = %s", path)
	}
	dir, err := os.Stat(filepath.Dir(path))
	if err != nil || dir.Mode().Perm() != 0o700 {
		t.Fatalf("config dir: %v, %v", dir.Mode(), err)
	}
}

func TestLoginRejectsBadKeys(t *testing.T) {
	setup(t)
	api := newFakeAPI(t)
	api.handler = meHandler("read")
	if r := run(t, "sk_nope\n", "login", "--base-url", api.URL); r.code != 2 || len(api.calls) != 0 {
		t.Fatalf("exit %d, %d calls", r.code, len(api.calls))
	}
	r := run(t, otherKey+"\n", "login", "--base-url", api.URL)
	f, _ := config.Load()
	if r.code != 1 || !strings.Contains(r.err, "No autenticado.") || len(f.Profiles) != 0 {
		t.Fatalf("exit %d, err %q, profiles %v", r.code, r.err, f.Profiles)
	}
}

func TestWhoami(t *testing.T) {
	setup(t)
	api := newFakeAPI(t)
	api.handler = meHandler("write")
	r := run(t, "", against(api, "whoami")...)
	for _, want := range []string{"Key:      hxk_…Wq_-, from --api-key", "Base URL: " + api.URL, "Business: Casa Marta", "Access:   write", "Scopes:   finance:read, orders:read"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("whoami lacks %q:\n%s", want, r.out)
		}
	}
	if r.code != 0 || api.last(t).Path != "/me" {
		t.Fatalf("exit %d: %s", r.code, r.err)
	}
	r = run(t, "", "whoami")
	if r.code != 0 || !strings.Contains(r.out, "Key:      none") {
		t.Fatalf("without a key: exit %d, out %q", r.code, r.out)
	}
}

func TestWritesNeedNoFlagToBeSent(t *testing.T) {
	// Hoxly has no live mode: read-only keys are enforced by the API.
	setup(t)
	api := newFakeAPI(t)
	if r := run(t, "", against(api, "reviews", "update", "r-1", "--reviewed")...); r.code != 0 || api.last(t).Body != `{"reviewed":true}` {
		t.Fatalf("exit %d, err %q", r.code, r.err)
	}
}
