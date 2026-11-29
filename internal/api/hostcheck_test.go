package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAllowedHostsForLoopbackCoversAllLoopbackNames(t *testing.T) {
	got, err := AllowedHosts("127.0.0.1:8080", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range []string{"127.0.0.1:8080", "localhost:8080", "[::1]:8080"} {
		if !got[h] {
			t.Errorf("%q not allowed", h)
		}
	}
	if got["127.0.0.1:9090"] {
		t.Error("other port allowed")
	}
}

func TestAllowedHostsForWildcardOnlyAllowsExplicitHosts(t *testing.T) {
	got, err := AllowedHosts("0.0.0.0:8080", []string{"Skopos.Example.com", ""})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !got["skopos.example.com"] {
		t.Fatalf("got %v, want only skopos.example.com", got)
	}
}

func TestAllowedHostsForSpecificAddress(t *testing.T) {
	got, err := AllowedHosts("192.168.1.10:8080", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !got["192.168.1.10:8080"] {
		t.Fatalf("got %v, want only 192.168.1.10:8080", got)
	}
}

func TestAllowedHostsRejectsInvalidListenAddress(t *testing.T) {
	if _, err := AllowedHosts("no-port", nil); err == nil {
		t.Fatal("want error for address without port")
	}
}

func TestHostCheck(t *testing.T) {
	allowed := map[string]bool{"localhost:8080": true}
	cases := []struct {
		name   string
		host   string
		origin string
		status int
	}{
		{"allowed host", "localhost:8080", "", http.StatusOK},
		{"host is case-insensitive", "LOCALHOST:8080", "", http.StatusOK},
		{"allowed host and origin", "localhost:8080", "http://localhost:8080", http.StatusOK},
		{"rebinding host", "evil.example:8080", "", http.StatusForbidden},
		{"cross-site origin", "localhost:8080", "https://evil.example", http.StatusForbidden},
		{"unparseable origin", "localhost:8080", "://", http.StatusForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Host = tc.host
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			rec := httptest.NewRecorder()
			hostCheck(allowed, http.HandlerFunc(okHandler)).ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Errorf("status = %d, want %d", rec.Code, tc.status)
			}
		})
	}
}

func TestIsLoopback(t *testing.T) {
	cases := map[string]bool{
		"127.0.0.1:8080":    true,
		"127.0.0.53:8080":   true,
		"[::1]:8080":        true,
		"localhost:8080":    true,
		":8080":             false,
		"0.0.0.0:8080":      false,
		"[::]:8080":         false,
		"192.168.1.10:8080": false,
		"example.com:8080":  false,
		"no-port":           false,
	}
	for listen, want := range cases {
		if got := IsLoopback(listen); got != want {
			t.Errorf("%q: got %v, want %v", listen, got, want)
		}
	}
}
