package live

import (
	"cmp"
	"context"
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

// nodes returns the nodes of a cluster, sorted by hostname.
func (r *Reader) nodes(ctx context.Context, c *client.Client, contextName string) ([]nodeRef, error) {
	r.mu.Lock()
	cached, ok := r.discovered[contextName]
	r.mu.Unlock()
	if ok && time.Since(cached.at) < discoveryTTL {
		return cached.nodes, nil
	}

	ctx, cancel := context.WithTimeout(ctx, nodeTimeout)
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
	case code == codes.PermissionDenied || code == codes.Unimplemented:
		// The endpoint does not serve the member list (an old or restricted
		// API): use the talosconfig below.
	default:
		return nil, fmt.Errorf("discover nodes: %w", rpcErr(ctx, err))
	}

	// With cluster discovery disabled there are no members. What is left is
	// what talosctl would use: the nodes of the talosconfig context, or its
	// endpoints. Their hostname and role are asked of each node later.
	if len(refs) == 0 {
		cfgCtx := c.GetConfigContext()
		names := cfgCtx.Nodes
		if len(names) == 0 {
			names = cfgCtx.Endpoints
		}
		for _, name := range names {
			refs = append(refs, nodeRef{ID: name, Hostname: name, Addresses: []string{name}})
		}
	}

	slices.SortFunc(refs, func(a, b nodeRef) int {
		return cmp.Or(cmp.Compare(a.Hostname, b.Hostname), cmp.Compare(a.ID, b.ID))
	})
	// The ID is the key of a node; a talosconfig can list an address twice.
	refs = slices.CompactFunc(refs, func(a, b nodeRef) bool { return a.ID == b.ID })

	r.mu.Lock()
	r.discovered[contextName] = discovery{at: time.Now(), nodes: refs}
	r.mu.Unlock()
	return refs, nil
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
	ctx, cancel := context.WithTimeout(ctx, nodeTimeout)
	defer cancel()

	info, err := safe.StateGetByID[*cluster.Info](ctx, c.COSI, cluster.InfoID)
	if err != nil || info.TypedSpec().ClusterName == "" {
		return contextName
	}
	return info.TypedSpec().ClusterName
}
