package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pagottoo/skopos/internal/talos/fake"
)

const testToken = "0123456789abcdef0123456789abcdef"

func gatedHandler() http.Handler {
	return New(Config{
		Reader:       fake.New(),
		Resolver:     LocalResolver,
		AllowedHosts: map[string]bool{"example.com": true},
		Timeout:      time.Second,
		Token:        testToken,
	})
}

func do(h http.Handler, target string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, target, nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// sessionCookie performs the first visit with the token and returns the
// cookie the server sets.
func sessionCookie(t *testing.T, h http.Handler) *http.Cookie {
	t.Helper()
	rec := do(h, "/?token="+testToken)
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}
	return cookies[0]
}

func TestNewTokenIsLongAndDifferentEachTime(t *testing.T) {
	a, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := NewToken()
	if len(a) != 64 || a == b {
		t.Fatalf("tokens %q and %q", a, b)
	}
}

func TestTokenGateRejectsRequestsWithoutTheToken(t *testing.T) {
	h := gatedHandler()

	api := do(h, "/api/v1/session")
	wantError(t, api, http.StatusUnauthorized, "unauthenticated")

	page := do(h, "/")
	if page.Code != http.StatusUnauthorized {
		t.Fatalf("page status = %d, want 401", page.Code)
	}
	if !strings.Contains(page.Body.String(), "terminal") {
		t.Errorf("page body %q does not say where the URL is", page.Body.String())
	}
	if strings.Contains(page.Body.String(), testToken) {
		t.Error("the rejection reveals the token")
	}
}

func TestTokenGateFirstVisitSetsACookieAndCleansTheURL(t *testing.T) {
	rec := do(gatedHandler(), "/c/demo?sort=cpu&token="+testToken)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", rec.Code)
	}
	if got := rec.Header().Get("Location"); got != "/c/demo?sort=cpu" {
		t.Errorf("Location = %q, want the same URL without the token", got)
	}
	c := rec.Result().Cookies()[0]
	if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" {
		t.Errorf("cookie attributes: %+v", c)
	}
	if c.MaxAge != 0 || !c.Expires.IsZero() {
		t.Errorf("cookie should last only for the browser session: %+v", c)
	}
}

func TestTokenGateAcceptsTheCookieAfterwards(t *testing.T) {
	h := gatedHandler()
	c := sessionCookie(t, h)
	if rec := do(h, "/api/v1/session", c); rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestTokenGateRejectsWrongTokens(t *testing.T) {
	h := gatedHandler()
	if rec := do(h, "/?token=wrong"); rec.Code != http.StatusUnauthorized {
		t.Errorf("wrong query token: status = %d, want 401", rec.Code)
	}
	if rec := do(h, "/?token="+testToken+"x"); rec.Code != http.StatusUnauthorized {
		t.Errorf("token with a suffix: status = %d, want 401", rec.Code)
	}
	c := sessionCookie(t, h)
	forged := &http.Cookie{Name: c.Name, Value: "wrong"}
	if rec := do(h, "/api/v1/session", forged); rec.Code != http.StatusUnauthorized {
		t.Errorf("wrong cookie: status = %d, want 401", rec.Code)
	}
}

// A cookie from one launch must not work for another: a restart is a new token.
func TestTokenGateCookieIsBoundToItsLaunch(t *testing.T) {
	old := sessionCookie(t, gatedHandler())
	other := New(Config{
		Reader:       fake.New(),
		Resolver:     LocalResolver,
		AllowedHosts: map[string]bool{"example.com": true},
		Timeout:      time.Second,
		Token:        "ffffffffffffffffffffffffffffffff",
	})
	if rec := do(other, "/api/v1/session", old); rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

// The redirect after the first visit must stay on this server.
func TestTokenGateRedirectCannotLeaveTheSite(t *testing.T) {
	rec := do(gatedHandler(), "//evil.example/path?token="+testToken)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", rec.Code)
	}
	if got := rec.Header().Get("Location"); got != "/" {
		t.Errorf("Location = %q, want /", got)
	}
}

// Browsers read "/\" at the start of a Location like "//": a host name.
func TestTokenGateRedirectCannotLeaveTheSiteWithABackslash(t *testing.T) {
	for _, target := range []string{`/\evil.example/`, "/%5Cevil.example/", "/%2Fevil.example/"} {
		req := httptest.NewRequest(http.MethodGet, "/?token="+testToken, nil)
		req.URL.Path, req.URL.RawPath = "", ""
		u, err := req.URL.Parse(target + "?token=" + testToken)
		if err != nil {
			t.Fatal(err)
		}
		req.URL = u
		rec := httptest.NewRecorder()
		gatedHandler().ServeHTTP(rec, req)
		if rec.Code != http.StatusSeeOther {
			t.Fatalf("%s: status = %d, want 303", target, rec.Code)
		}
		if got := rec.Header().Get("Location"); got != "/" {
			t.Errorf("%s: Location = %q, want /", target, got)
		}
	}
}

// The path goes back as it came: decoding it would turn an escaped "?" or
// "#" into the start of a query or fragment.
func TestTokenGateRedirectKeepsThePathEscaped(t *testing.T) {
	rec := do(gatedHandler(), "/a%3Fb%23c?sort=cpu&token="+testToken)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", rec.Code)
	}
	if got := rec.Header().Get("Location"); got != "/a%3Fb%23c?sort=cpu" {
		t.Errorf("Location = %q, want the path still escaped", got)
	}
}

func TestTokenGateStillChecksTheHostFirst(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/?token="+testToken, nil)
	req.Host = "evil.example"
	rec := httptest.NewRecorder()
	gatedHandler().ServeHTTP(rec, req)
	wantError(t, rec, http.StatusForbidden, "forbidden_host")
	if len(rec.Result().Cookies()) != 0 {
		t.Error("a cookie was set for a rejected host")
	}
}

func TestNoTokenMeansNoGate(t *testing.T) {
	if rec := get(t, newTestHandler(fake.New()), "/api/v1/session"); rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}
