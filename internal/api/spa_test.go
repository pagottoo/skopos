package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestSPA(t *testing.T) {
	ui := fstest.MapFS{
		"index.html":    {Data: []byte("<html>app</html>")},
		"assets/app.js": {Data: []byte("console.log('app')")},
	}
	cases := []struct {
		name string
		path string
		want string
	}{
		{"root serves index", "/", "<html>app</html>"},
		{"existing file is served", "/assets/app.js", "console.log('app')"},
		{"client-side route falls back to index", "/nodes/cp-1", "<html>app</html>"},
		{"directory falls back to index", "/assets", "<html>app</html>"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			spa(ui).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			if got := strings.TrimSpace(rec.Body.String()); got != tc.want {
				t.Errorf("body = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSPAWithoutABuiltUIExplainsInsteadOfListingFiles(t *testing.T) {
	ui := fstest.MapFS{".gitkeep": {Data: []byte{}}}
	for _, path := range []string{"/", "/nodes/cp-1"} {
		rec := httptest.NewRecorder()
		spa(ui).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusServiceUnavailable {
			t.Errorf("%s: status = %d, want 503", path, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "make build") {
			t.Errorf("%s: body %q does not say how to build the UI", path, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), ".gitkeep") {
			t.Errorf("%s: body lists files: %q", path, rec.Body.String())
		}
	}
}
