package live

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const validConfig = `context: prod
contexts:
  staging:
    endpoints: ["10.0.0.1"]
  prod:
    endpoints: ["10.1.0.1", "10.1.0.2"]
    nodes: ["10.1.0.5"]
`

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadConfigReadsContexts(t *testing.T) {
	cfg, err := loadConfig(writeConfig(t, validConfig))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Context != "prod" || len(cfg.Contexts) != 2 {
		t.Fatalf("got current %q and %d contexts", cfg.Context, len(cfg.Contexts))
	}
	if got := cfg.Contexts["prod"].Endpoints; len(got) != 2 {
		t.Fatalf("prod endpoints = %v", got)
	}
}

// A read-only console must not create the user's talosconfig.
func TestLoadConfigDoesNotCreateAMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "config")
	_, err := loadConfig(path)
	if err == nil {
		t.Fatal("want an error for a missing file")
	}
	if !strings.Contains(err.Error(), path) {
		t.Errorf("error %q does not name the path", err)
	}
	if _, statErr := os.Stat(filepath.Dir(path)); !os.IsNotExist(statErr) {
		t.Fatal("loadConfig created the directory")
	}
}

func TestLoadConfigRejectsUnusableFiles(t *testing.T) {
	cases := map[string]string{
		"empty file":   "",
		"no contexts":  "context: \"\"\ncontexts: {}\n",
		"invalid yaml": "contexts: [this is: not valid",
		// The Talos parser dereferences the nil context and panics.
		"null context": "context: a\ncontexts:\n  a: ~\n",
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			path := writeConfig(t, content)
			_, err := loadConfig(path)
			if err == nil {
				t.Fatal("want an error")
			}
			if !strings.Contains(err.Error(), path) {
				t.Errorf("error %q does not name the path", err)
			}
		})
	}
}

func TestResolveConfigPathPrefersTheExplicitPath(t *testing.T) {
	got, err := ResolveConfigPath("/explicit/path")
	if err != nil || got != "/explicit/path" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestResolveConfigPathUsesTheEnvironment(t *testing.T) {
	path := writeConfig(t, validConfig)
	t.Setenv("TALOSCONFIG", path)
	got, err := ResolveConfigPath("")
	if err != nil || got != path {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestResolveConfigPathFailsWhenNothingExists(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TALOSCONFIG", filepath.Join(dir, "nope"))
	t.Setenv("TALOS_HOME", filepath.Join(dir, "also-nope"))
	_, err := ResolveConfigPath("")
	// The third default location only exists inside a Talos pod.
	if err == nil {
		t.Skip("a talosconfig exists at a system default path on this machine")
	}
	if !strings.Contains(err.Error(), "nope") {
		t.Errorf("error %q does not list the paths tried", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "nope")); !os.IsNotExist(statErr) {
		t.Fatal("ResolveConfigPath created a file")
	}
}
