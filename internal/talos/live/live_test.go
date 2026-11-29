package live

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/pagottoo/skopos/internal/talos"
)

var _ talos.Reader = (*Reader)(nil)

func TestNewReportsContextsSortedWithTheCurrentOneAsDefault(t *testing.T) {
	r, err := New(writeConfig(t, validConfig), "")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	got := r.Contexts()
	if !slices.Equal(got.Names, []string{"prod", "staging"}) || got.Default != "prod" {
		t.Fatalf("got %+v", got)
	}
}

func TestNewAcceptsADefaultContextOverride(t *testing.T) {
	r, err := New(writeConfig(t, validConfig), "staging")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if got := r.Contexts().Default; got != "staging" {
		t.Fatalf("default = %q", got)
	}
}

func TestNewRejectsAnUnknownDefaultContext(t *testing.T) {
	_, err := New(writeConfig(t, validConfig), "nope")
	if err == nil || !strings.Contains(err.Error(), "nope") {
		t.Fatalf("got %v", err)
	}
}

// When the file's current context is empty or stale, the first name is used,
// so the UI always has somewhere to go.
func TestNewFallsBackToTheFirstContext(t *testing.T) {
	r, err := New(writeConfig(t, "context: gone\ncontexts:\n  b:\n    endpoints: [\"10.0.0.1\"]\n  a:\n    endpoints: [\"10.0.0.2\"]\n"), "")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if got := r.Contexts().Default; got != "a" {
		t.Fatalf("default = %q", got)
	}
}

func TestUnknownContextIsNotFoundWithoutContactingAnything(t *testing.T) {
	r, err := New(writeConfig(t, validConfig), "")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if _, err := r.Cluster(context.Background(), "nope"); !errors.Is(err, talos.ErrNotFound) {
		t.Fatalf("got %v, want ErrNotFound", err)
	}
}

func TestCloseIsSafeToCallTwice(t *testing.T) {
	r, err := New(writeConfig(t, validConfig), "")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
}
