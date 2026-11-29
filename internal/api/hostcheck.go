package api

import (
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
)

// AllowedHosts returns the Host header values the server accepts when
// listening on the given address, plus any extra ones.
//
// A loopback address allows every loopback name on that port. A wildcard
// address (":8080", "0.0.0.0:8080") allows nothing by itself, because the
// public name cannot be inferred: it must be passed in extra. Note that
// browsers omit the port from Host for ports 80 and 443, so a server on those
// ports needs the bare hostname in extra.
func AllowedHosts(listen string, extra []string) (map[string]bool, error) {
	host, port, err := net.SplitHostPort(listen)
	if err != nil {
		return nil, fmt.Errorf("listen address %q: %w", listen, err)
	}
	allowed := map[string]bool{}
	for _, h := range extra {
		if h = strings.ToLower(strings.TrimSpace(h)); h != "" {
			allowed[h] = true
		}
	}
	switch host {
	case "127.0.0.1", "::1", "localhost":
		for _, name := range []string{"127.0.0.1", "localhost", "[::1]"} {
			allowed[name+":"+port] = true
		}
	case "", "0.0.0.0", "::":
		// Wildcard: only the explicit hosts are allowed.
	default:
		allowed[strings.ToLower(net.JoinHostPort(host, port))] = true
	}
	return allowed, nil
}

// IsLoopback reports whether a listen address is reachable only from this
// machine. A hostname other than "localhost" is not trusted to be loopback.
func IsLoopback(listen string) bool {
	host, _, err := net.SplitHostPort(listen)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// hostCheck rejects requests whose Host header, or Origin header when present,
// is not one of the allowed hosts.
func hostCheck(allowed map[string]bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := strings.ToLower(r.Host)
		ok := allowed[host]
		if origin := r.Header.Get("Origin"); ok && origin != "" {
			u, err := url.Parse(origin)
			ok = err == nil && allowed[strings.ToLower(u.Host)]
		}
		if !ok {
			slog.Warn("rejected request", "host", r.Host, "origin", r.Header.Get("Origin"), "path", r.URL.Path)
			writeError(w, http.StatusForbidden, "forbidden_host",
				"request host or origin is not allowed; see the --allowed-hosts flag")
			return
		}
		next.ServeHTTP(w, r)
	})
}
