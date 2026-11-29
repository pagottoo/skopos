package api

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func okHandler(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }

func serveWith(resolve Resolver, required Permission) *httptest.ResponseRecorder {
	h := identify(resolve, require(required, okHandler))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	return rec
}

func TestLocalIdentityCanRead(t *testing.T) {
	if rec := serveWith(LocalResolver, PermRead); rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestRouteRequiringMoreThanTheCallerHasIsForbidden(t *testing.T) {
	if rec := serveWith(LocalResolver, PermOperate); rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
}

func TestHigherLevelIncludesLowerOnes(t *testing.T) {
	admin := func(*http.Request) (Identity, error) { return Identity{Name: "root", Level: PermAdmin}, nil }
	if rec := serveWith(admin, PermOperate); rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestResolverErrorIsUnauthorized(t *testing.T) {
	failing := func(*http.Request) (Identity, error) { return Identity{}, errors.New("no credentials") }
	if rec := serveWith(failing, PermRead); rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestMissingIdentityIsForbidden(t *testing.T) {
	rec := httptest.NewRecorder()
	require(PermRead, okHandler)(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
}

// A route registered without a permission must fail closed, even for an admin.
func TestRouteWithoutDeclaredPermissionIsForbidden(t *testing.T) {
	admin := func(*http.Request) (Identity, error) { return Identity{Name: "root", Level: PermAdmin}, nil }
	if rec := serveWith(admin, 0); rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
}

func TestPermissionsListsEveryLevelHeld(t *testing.T) {
	got := Identity{Level: PermOperate}.Permissions()
	if want := []string{"read", "operate"}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
