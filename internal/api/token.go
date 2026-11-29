package api

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"net/url"
	"strings"
)

// NewToken returns a random access token for one launch of the server.
func NewToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// tokenGate lets a request through only if it proves it knows the launch
// token.
//
// Listening on a loopback address keeps other machines out, but not other
// users or programs on the same machine: anyone who can connect to the port
// would read the cluster with the credentials of whoever started Skopos. The
// token is printed in that person's terminal, so only they can open the UI.
//
// The first visit carries the token in the URL (?token=...). The server
// answers with a session cookie and a redirect to the same URL without the
// token, so it does not stay in the address bar. Later requests, including
// the API calls and log streams the UI makes, carry the cookie.
func tokenGate(token string, next http.Handler) http.Handler {
	// The cookie name is derived from the token, so two Skopos servers on
	// different ports of the same host do not overwrite each other's cookie
	// (cookies are not separated by port).
	sum := sha256.Sum256([]byte(token))
	cookieName := "skopos_" + hex.EncodeToString(sum[:4])

	matches := func(candidate string) bool {
		return subtle.ConstantTimeCompare([]byte(candidate), []byte(token)) == 1
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if given := query.Get("token"); given != "" {
			if !matches(given) {
				denyToken(w, r)
				return
			}
			http.SetCookie(w, &http.Cookie{
				Name:     cookieName,
				Value:    token,
				Path:     "/",
				HttpOnly: true,
				// Lax, not Strict: the first visit is opened from the
				// terminal, and the cookie must survive the redirect that
				// follows. Lax still keeps it out of cross-site subrequests.
				SameSite: http.SameSiteLaxMode,
			})
			query.Del("token")
			http.Redirect(w, r, localTarget(r.URL, query.Encode()), http.StatusSeeOther)
			return
		}

		if c, err := r.Cookie(cookieName); err != nil || !matches(c.Value) {
			denyToken(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// localTarget builds a redirect target, from the request's URL, that cannot
// point at another site. A path starting with "//" or "/\" would be read by
// the browser as a host name. The path is sent back escaped, as it came:
// decoded, an escaped "?" or "#" in it would start a query or a fragment.
func localTarget(u *url.URL, query string) string {
	path := u.EscapedPath()
	// Both forms are checked: the escaped one is what is sent, and the
	// decoded one is what a lenient client could make of it.
	for _, p := range []string{path, u.Path} {
		if !strings.HasPrefix(p, "/") || (len(p) > 1 && (p[1] == '/' || p[1] == '\\')) {
			path = "/"
		}
	}
	if query != "" {
		return path + "?" + query
	}
	return path
}

func denyToken(w http.ResponseWriter, r *http.Request) {
	const message = "open Skopos with the URL printed in the terminal where it was started"
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeError(w, http.StatusUnauthorized, "unauthenticated", message)
		return
	}
	http.Error(w, "Skopos: "+message+".", http.StatusUnauthorized)
}
