package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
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

func TestServerRejectsUnknownHost(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/session", nil)
	req.Host = "evil.example"
	rec := httptest.NewRecorder()
	newTestHandler(fake.New()).ServeHTTP(rec, req)
	wantError(t, rec, http.StatusForbidden, "forbidden_host")
}
