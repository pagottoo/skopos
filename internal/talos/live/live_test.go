package live

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/pagottoo/skopos/internal/talos"
)

var _ talos.Reader = (*Reader)(nil)

func TestIsUnsupportedType(t *testing.T) {
	// The first message is what a Talos 1.9 node answers for a 1.14 type.
	cases := map[error]bool{
		status.Error(codes.PermissionDenied, `resource type "KubeletStatuses.kubernetes.talos.dev" is not supported`): true,
		status.Error(codes.PermissionDenied, "not authorized"):                                                        false,
		status.Error(codes.NotFound, "resource is not supported"):                                                     false,
		errors.New("is not supported"):                                                                                false,
	}
	for err, want := range cases {
		if got := isUnsupportedType(err); got != want {
			t.Errorf("%v: got %v, want %v", err, got, want)
		}
	}
}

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

// A context with SideroV1 (Omni) authentication makes the Talos client write
// key files and open a browser on its first call.
const omniConfig = `context: prod
contexts:
  omni:
    endpoints: ["https://omni.example.com:443"]
    auth:
      siderov1:
        identity: someone@example.com
    cluster: one
  prod:
    endpoints: ["10.1.0.1"]
`

func TestNewLeavesOutOmniContexts(t *testing.T) {
	r, err := New(writeConfig(t, omniConfig), "")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	if got := r.Contexts(); !slices.Equal(got.Names, []string{"prod"}) || got.Default != "prod" {
		t.Fatalf("contexts = %+v, want only prod", got)
	}
	if got := r.SkippedContexts(); !slices.Equal(got, []string{"omni"}) {
		t.Fatalf("skipped = %v, want [omni]", got)
	}
	if _, err := r.Cluster(context.Background(), "omni"); !errors.Is(err, talos.ErrNotFound) {
		t.Fatalf("got %v, want ErrNotFound", err)
	}
	if _, err := r.clientFor("omni"); !errors.Is(err, talos.ErrNotFound) {
		t.Fatalf("clientFor: got %v, want ErrNotFound", err)
	}
	if _, created := r.clients["omni"]; created {
		t.Fatal("a client was created for the Omni context")
	}
}

func TestNewSkipsNothingWithoutOmniContexts(t *testing.T) {
	r, err := New(writeConfig(t, validConfig), "")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if got := r.SkippedContexts(); got == nil || len(got) != 0 {
		t.Fatalf("skipped = %#v, want an empty, non-nil slice", got)
	}
}

func TestNewRejectsAnOmniContextAsTheRequestedOne(t *testing.T) {
	_, err := New(writeConfig(t, omniConfig), "omni")
	if err == nil || !strings.Contains(err.Error(), "Omni") || !strings.Contains(err.Error(), `"omni"`) {
		t.Fatalf("got %v, want an error naming the context and Omni", err)
	}
}

// The file's current context is unusable: the first usable one is the default.
func TestNewDoesNotDefaultToAnOmniContext(t *testing.T) {
	r, err := New(writeConfig(t, strings.Replace(omniConfig, "context: prod", "context: omni", 1)), "")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if got := r.Contexts().Default; got != "prod" {
		t.Fatalf("default = %q, want prod", got)
	}
}

func TestNewFailsWhenEveryContextIsOmni(t *testing.T) {
	path := writeConfig(t, "context: a\ncontexts:\n  a:\n    endpoints: [\"https://omni.example.com\"]\n    auth:\n      siderov1:\n        identity: x@example.com\n")
	_, err := New(path, "")
	if err == nil || !strings.Contains(err.Error(), "Omni") || !strings.Contains(err.Error(), path) {
		t.Fatalf("got %v, want an error naming the path and Omni", err)
	}
}

// Creating a client parses the endpoints and credentials without dialling,
// so what is wrong with the default context is known at startup.
func TestNewFailsAtStartupWhenTheDefaultContextCannotMakeAClient(t *testing.T) {
	for name, content := range map[string]string{
		"no endpoints":    "context: a\ncontexts:\n  a:\n    endpoints: []\n",
		"bad credentials": "context: a\ncontexts:\n  a:\n    endpoints: [\"10.0.0.1\"]\n    ca: \"not base64!\"\n    crt: \"not base64!\"\n    key: \"not base64!\"\n",
	} {
		_, err := New(writeConfig(t, content), "")
		if err == nil || !strings.Contains(err.Error(), `context "a"`) {
			t.Errorf("%s: got %v, want an error naming the context", name, err)
		}
	}
}
