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

// The server passes the address it bound, so "--listen 127.0.0.1:0" arrives
// here with the port the kernel chose.
func TestAllowedHostsForABoundLoopbackAddress(t *testing.T) {
	cases := map[string][]string{
		"127.0.0.1:54321":          {"127.0.0.1:54321", "localhost:54321", "[::1]:54321"},
		"[::1]:54321":              {"127.0.0.1:54321", "localhost:54321", "[::1]:54321"},
		"localhost:8080":           {"127.0.0.1:8080", "localhost:8080", "[::1]:8080"},
		"127.0.0.2:8080":           {"127.0.0.2:8080", "127.0.0.1:8080", "localhost:8080", "[::1]:8080"},
		"[::ffff:127.0.0.1]:18091": {"127.0.0.1:18091", "localhost:18091", "[::1]:18091", "[::ffff:127.0.0.1]:18091"},
	}
	for listen, want := range cases {
		got, err := AllowedHosts(listen, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, h := range want {
			if !got[h] {
				t.Errorf("%s: %q not allowed (got %v)", listen, h, got)
			}
		}
	}
}

func TestAllowedHostsForIPv6Wildcard(t *testing.T) {
	for _, listen := range []string{"[::]:8080", ":8080"} {
		got, err := AllowedHosts(listen, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 0 {
			t.Errorf("%s: got %v, want nothing", listen, got)
		}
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
