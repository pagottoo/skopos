// Package talos defines the read-only view of a Talos cluster that Skopos
// shows, and the Reader interface that provides it.
//
// Reader is deliberately narrow: one method per thing the UI displays. There
// is no generic "read any resource" method, so sensitive resources such as the
// machine config cannot be reached through it. Write operations do not belong
// here; they go in a separate Operator interface when they are added.
package talos

import (
	"context"
	"errors"
	"io"
)

// ErrNotFound is returned (wrapped) when a context, node or service does not
// exist. Implementations must validate these names before calling Talos.
var ErrNotFound = errors.New("not found")

// Reader provides read-only access to the clusters in a talosconfig.
//
// The node parameter of every method is a Node.ID, as returned by Cluster.
//
// Slices in returned values must be non-nil so they encode as [] in JSON.
type Reader interface {
	Contexts() ContextList
	Cluster(ctx context.Context, contextName string) (Cluster, error)
	Etcd(ctx context.Context, contextName string) (Etcd, error)
	Node(ctx context.Context, contextName, node string) (NodeOverview, error)
	Services(ctx context.Context, contextName, node string) ([]Service, error)
	Network(ctx context.Context, contextName, node string) (Network, error)
	Disks(ctx context.Context, contextName, node string) (Disks, error)

	// Logs and Dmesg return a stream of newline-terminated text lines that
	// stays open, following new output, until ctx is cancelled or the caller
	// closes it.
	Logs(ctx context.Context, contextName, node, service string) (io.ReadCloser, error)
	Dmesg(ctx context.Context, contextName, node string) (io.ReadCloser, error)
}
