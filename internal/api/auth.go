package api

import (
	"context"
	"fmt"
	"net/http"
)

// Permission is an ordered access level. The levels mirror Talos roles:
// read = os:reader, operate = os:operator, admin = os:admin. A higher level
// includes the lower ones.
type Permission int

const (
	PermRead Permission = iota + 1
	PermOperate
	PermAdmin
)

func (p Permission) String() string {
	switch p {
	case PermRead:
		return "read"
	case PermOperate:
		return "operate"
	case PermAdmin:
		return "admin"
	}
	return "none"
}

// Identity is who is making a request and what they may do.
type Identity struct {
	Name  string
	Level Permission
}

// Permissions returns the name of every level the identity holds.
func (id Identity) Permissions() []string {
	out := []string{}
	for p := PermRead; p <= id.Level; p++ {
		out = append(out, p.String())
	}
	return out
}

// Resolver determines the identity behind a request. Login is added by
// providing another Resolver; handlers do not change.
type Resolver func(r *http.Request) (Identity, error)

// LocalResolver is used when Skopos runs on the user's own machine: whoever
// can reach the server already holds the talosconfig. It grants read only.
func LocalResolver(*http.Request) (Identity, error) {
	return Identity{Name: "local", Level: PermRead}, nil
}

type identityKey struct{}

// identify resolves the caller and stores the identity in the request context.
func identify(resolve Resolver, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, err := resolve(r)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "unauthenticated", err.Error())
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), identityKey{}, id)))
	})
}

// identityFrom returns the identity stored by identify, or the zero Identity,
// which holds no permission.
func identityFrom(ctx context.Context) Identity {
	id, _ := ctx.Value(identityKey{}).(Identity)
	return id
}

// require rejects callers whose level is below p. A route registered without
// a permission (p == 0) is rejected for everyone, so a mistake fails closed.
func require(p Permission, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if p < PermRead || identityFrom(r.Context()).Level < p {
			writeError(w, http.StatusForbidden, "forbidden",
				fmt.Sprintf("this action requires the %q permission", p))
			return
		}
		h(w, r)
	}
}
