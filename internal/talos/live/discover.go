package live

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/cosi-project/runtime/pkg/safe"
	"github.com/siderolabs/talos/pkg/machinery/client"
	"github.com/siderolabs/talos/pkg/machinery/resources/cluster"
	"google.golang.org/grpc/codes"

	"github.com/pagottoo/skopos/internal/talos"
)

// nodeRef is what is known about a node before asking the node itself.
type nodeRef struct {
	ID        string // the address used to reach the node
	Hostname  string
	Role      string // empty when discovery did not provide it
	Addresses []string

	TalosVersion string
}

// discovery is a cached node list. Its slice is shared and must not be modified.
type discovery struct {
	at    time.Time
	nodes []nodeRef
}

// discoveryCall is a node list being fetched. Callers that arrive meanwhile
// wait for done instead of asking the cluster again; nodes and err are set
// before done is closed.
type discoveryCall struct {
	done  chan struct{}
	nodes []nodeRef
	err   error
}

// nodes returns the nodes of a cluster, sorted by hostname.
func (r *Reader) nodes(ctx context.Context, c *client.Client, contextName string) ([]nodeRef, error) {
	return r.cachedNodes(ctx, contextName, func(ctx context.Context) ([]nodeRef, error) {
		return discover(ctx, c)
	})
}

// cachedNodes returns the cached node list of a context, or calls fetch when
// there is none or it has expired. Concurrent callers share one fetch: the
// first runs it, under its own context, and the others wait for its result.
// A failure is not cached.
func (r *Reader) cachedNodes(ctx context.Context, contextName string, fetch func(context.Context) ([]nodeRef, error)) ([]nodeRef, error) {
	for {
		r.mu.Lock()
		if cached, ok := r.discovered[contextName]; ok && time.Since(cached.at) < discoveryTTL {
			r.mu.Unlock()
			return cached.nodes, nil
		}
		call, running := r.discovering[contextName]
		if !running {
			call = &discoveryCall{done: make(chan struct{})}
			r.discovering[contextName] = call
		}
		r.mu.Unlock() // not held while fetching or waiting

		if !running {
			call.nodes, call.err = fetch(ctx)
			r.mu.Lock()
			if call.err == nil {
				r.discovered[contextName] = discovery{at: time.Now(), nodes: call.nodes}
			}
			delete(r.discovering, contextName)
			r.mu.Unlock()
			close(call.done)
			return call.nodes, call.err
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-call.done:
		}
		// The fetch ran under another request's context. If that request
		// was cancelled, its failure is not this caller's: try again.
		if errors.Is(call.err, context.Canceled) && ctx.Err() == nil {
			continue
		}
		return call.nodes, call.err
	}
}

// discover asks the cluster for its nodes.
func discover(ctx context.Context, c *client.Client) ([]nodeRef, error) {
	ctx, cancel := context.WithTimeout(ctx, discoveryTimeout)
	defer cancel()

	refs := []nodeRef{}
	members, err := safe.StateListAll[*cluster.Member](ctx, c.COSI)
	switch code := client.StatusCode(err); {
	case err == nil:
		for m := range members.All() {
			spec := m.TypedSpec()
			if len(spec.Addresses) == 0 {
				continue // nothing to reach it by
			}
			ref := nodeRef{
				ID:           spec.Addresses[0].String(),
				Hostname:     spec.Hostname,
				Role:         roleFromMachineType(spec.MachineType.String()),
				Addresses:    make([]string, 0, len(spec.Addresses)),
				TalosVersion: talosVersionFromOS(spec.OperatingSystem),
			}
			if ref.Hostname == "" {
				ref.Hostname = ref.ID
			}
			for _, a := range spec.Addresses {
				ref.Addresses = append(ref.Addresses, a.String())
			}
			refs = append(refs, ref)
		}
	case code == codes.Unimplemented || isUnsupportedType(err):
		// The endpoint does not serve the member list: use the talosconfig
		// below. Any other refusal is the user's role and is reported.
	default:
		return nil, fmt.Errorf("discover nodes: %w", rpcErr(ctx, err))
	}

	// With cluster discovery disabled there are no members. What is left is
	// what talosctl would use: the nodes of the talosconfig context, or its
	// endpoints. Their hostname and role are asked of each node later.
	if len(refs) == 0 {
		cfgCtx := c.GetConfigContext()
		for _, name := range configNodes(cfgCtx.Nodes, cfgCtx.Endpoints) {
			refs = append(refs, nodeRef{ID: name, Hostname: name, Addresses: []string{name}})
		}
	}

	slices.SortFunc(refs, func(a, b nodeRef) int {
		return cmp.Or(cmp.Compare(a.Hostname, b.Hostname), cmp.Compare(a.ID, b.ID))
	})
	return dedupeByID(refs), nil
}

// node looks a node up by ID.
func (r *Reader) node(ctx context.Context, c *client.Client, contextName, id string) (nodeRef, error) {
	refs, err := r.nodes(ctx, c, contextName)
	if err != nil {
		return nodeRef{}, err
	}
	for _, ref := range refs {
		if ref.ID == id {
			return ref, nil
		}
	}
	return nodeRef{}, fmt.Errorf("node %q: %w", id, talos.ErrNotFound)
}

// clusterName returns the cluster's own name, or the context name when the
// cluster does not report one (the resource is optional on old versions).
func (r *Reader) clusterName(ctx context.Context, c *client.Client, contextName string) string {
	ctx, cancel := context.WithTimeout(ctx, discoveryTimeout)
	defer cancel()

	info, err := safe.StateGetByID[*cluster.Info](ctx, c.COSI, cluster.InfoID)
	if err != nil || info.TypedSpec().ClusterName == "" {
		return contextName
	}
	return info.TypedSpec().ClusterName
}
