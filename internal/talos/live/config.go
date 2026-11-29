// Package live implements talos.Reader against real Talos clusters, using the
// official Talos client and the user's talosconfig.
//
// It only reads: it never writes to disk and never changes a cluster.
package live

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	clientconfig "github.com/siderolabs/talos/pkg/machinery/client/config"
)

// ResolveConfigPath returns the talosconfig to use: the explicit path if one
// was given, otherwise the first existing default location, in the order
// talosctl uses ($TALOSCONFIG, ~/.talos/config, the in-cluster path).
func ResolveConfigPath(explicit string) (string, error) {
	if explicit != "" {
		return explicit, nil
	}
	paths, err := clientconfig.GetDefaultPaths()
	if err != nil {
		return "", fmt.Errorf("find talosconfig: %w", err)
	}
	tried := make([]string, 0, len(paths))
	for _, p := range paths {
		if _, err := os.Stat(p.Path); err == nil {
			return p.Path, nil
		}
		tried = append(tried, p.Path)
	}
	return "", fmt.Errorf("no talosconfig found (looked in %s); pass --talosconfig, or use --demo", strings.Join(tried, ", "))
}

// loadConfig reads a talosconfig. It does not use clientconfig.Open, which
// creates the file and its directory when they are missing.
func loadConfig(path string) (cfg *clientconfig.Config, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read talosconfig: %w", err)
	}
	// FromBytes dereferences every context, so a null one ("name: ~") makes
	// it panic. After it returns, no context is nil.
	defer func() {
		if p := recover(); p != nil {
			cfg, err = nil, fmt.Errorf("parse talosconfig %s: the parser failed, as it does for a context with no value (%v)", path, p)
		}
	}()
	cfg, err = clientconfig.FromBytes(data)
	// An empty file parses to an empty config with io.EOF.
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("parse talosconfig %s: %w", path, err)
	}
	if cfg == nil || len(cfg.Contexts) == 0 {
		return nil, fmt.Errorf("talosconfig %s has no contexts", path)
	}
	return cfg, nil
}
