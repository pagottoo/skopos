package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/pagottoo/skopos/internal/talos"
	"github.com/pagottoo/skopos/internal/talos/fake"
)

func newTestHandler(r talos.Reader) http.Handler {
	return New(Config{
		Reader:       r,
		Resolver:     LocalResolver,
		AllowedHosts: map[string]bool{"example.com": true},
		UI:           fstest.MapFS{"index.html": {Data: []byte("<html>app</html>")}},
		Timeout:      time.Second,
		Demo:         true,
		Version:      "test",
	})
}

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
	return v
}

func wantError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d (body %q)", rec.Code, status, rec.Body.String())
	}
	if got := decode[errorBody](t, rec).Error.Code; got != code {
		t.Fatalf("error code = %q, want %q", got, code)
	}
}

// Guards the rule that no route is registered without a permission.
func TestEveryRouteDeclaresAPermission(t *testing.T) {
	routes := (&Server{}).routes()
	if len(routes) == 0 {
		t.Fatal("no routes registered")
	}
	for _, rt := range routes {
		if rt.perm < PermRead {
			t.Errorf("route %q declares no permission", rt.pattern)
		}
	}
}

func TestSession(t *testing.T) {
	rec := get(t, newTestHandler(fake.New()), "/api/v1/session")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	got := decode[sessionResponse](t, rec)
	if got.Name != "local" || !slices.Equal(got.Permissions, []string{"read"}) {
		t.Fatalf("got %+v, want local with [read]", got)
	}
	if !got.Demo || got.Version != "test" {
		t.Fatalf("got demo=%v version=%q, want true and test", got.Demo, got.Version)
	}
}

func TestContexts(t *testing.T) {
	rec := get(t, newTestHandler(fake.New()), "/api/v1/contexts")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	got := decode[talos.ContextList](t, rec)
	if got.Default != "demo" || !slices.Equal(got.Names, []string{"demo"}) {
		t.Fatalf("got %+v", got)
	}
}

func TestUnknownAPIRouteIsJSON404NotTheUI(t *testing.T) {
	wantError(t, get(t, newTestHandler(fake.New()), "/api/v1/nope"), http.StatusNotFound, "not_found")
}

func TestNonAPIPathServesTheUI(t *testing.T) {
	rec := get(t, newTestHandler(fake.New()), "/nodes/cp-1")
	if rec.Code != http.StatusOK || rec.Body.String() != "<html>app</html>" {
		t.Fatalf("status = %d body = %q, want the UI", rec.Code, rec.Body.String())
	}
}

// Every API path, reached through the real handler, must be denied to a caller
// that holds no permission.
func TestEveryAPIPathIsDeniedWithoutPermission(t *testing.T) {
	h := New(Config{
		Reader:       fake.New(),
		Resolver:     func(*http.Request) (Identity, error) { return Identity{Name: "nobody"}, nil },
		AllowedHosts: map[string]bool{"example.com": true},
		Timeout:      time.Second,
	})
	paths := []string{
		"/api/v1/session",
		"/api/v1/contexts",
		"/api/v1/contexts/demo/cluster",
		"/api/v1/contexts/demo/etcd",
		"/api/v1/contexts/demo/nodes/cp-1",
		"/api/v1/contexts/demo/nodes/cp-1/services",
		"/api/v1/contexts/demo/nodes/cp-1/network",
		"/api/v1/contexts/demo/nodes/cp-1/disks",
		"/api/v1/contexts/demo/nodes/cp-1/logs/kubelet",
		"/api/v1/contexts/demo/nodes/cp-1/dmesg",
	}
	if len(paths) != len((&Server{}).routes()) {
		t.Fatalf("this test lists %d paths but there are %d routes; add the new route here",
			len(paths), len((&Server{}).routes()))
	}
	for _, p := range paths {
		wantError(t, get(t, h, p), http.StatusForbidden, "forbidden")
	}
}

// The frontend depends on these key names and on empty lists being [] and not
// null. Decoding into the Go structs would not notice a renamed JSON tag.
func TestJSONShape(t *testing.T) {
	h := newTestHandler(fake.New())
	cases := map[string][]string{
		"/api/v1/contexts/demo/etcd":       {`"members":[`, `"nodeId":"cp-1"`, `"dbSizeBytes":`, `"alarms":[]`},
		"/api/v1/contexts/demo/nodes/cp-1": {`"id":"cp-1"`, `"hostname":"cp-1"`, `"talosVersion":`, `"memoryTotalBytes":`, `"unmetConditions":[]`},
	}
	for path, wants := range cases {
		rec := get(t, h, path)
		if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("%s: X-Content-Type-Options = %q, want nosniff", path, got)
		}
		for _, want := range wants {
			if !strings.Contains(rec.Body.String(), want) {
				t.Errorf("%s: body does not contain %s: %s", path, want, rec.Body.String())
			}
		}
	}
}

func TestServerRejectsUnknownHost(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/session", nil)
	req.Host = "evil.example"
	rec := httptest.NewRecorder()
	newTestHandler(fake.New()).ServeHTTP(rec, req)
	wantError(t, rec, http.StatusForbidden, "forbidden_host")
}
