package live

import (
	"cmp"
	"context"
	"slices"

	"github.com/cosi-project/runtime/pkg/safe"
	"github.com/siderolabs/talos/pkg/machinery/client"
	"github.com/siderolabs/talos/pkg/machinery/nethelpers"
	"github.com/siderolabs/talos/pkg/machinery/resources/block"
	"github.com/siderolabs/talos/pkg/machinery/resources/network"
	"github.com/siderolabs/talos/pkg/machinery/resources/runtime"

	"github.com/pagottoo/skopos/internal/talos"
)

// onNode resolves a context and a node ID, and returns the client with a
// context that targets that node under nodeTimeout.
func (r *Reader) onNode(ctx context.Context, contextName, id string) (*client.Client, context.Context, context.CancelFunc, error) {
	c, err := r.clientFor(contextName)
	if err != nil {
		return nil, nil, nil, err
	}
	ref, err := r.node(ctx, c, contextName, id)
	if err != nil {
		return nil, nil, nil, err
	}
	ctx, cancel := context.WithTimeout(client.WithNode(ctx, ref.ID), nodeTimeout)
	return c, ctx, cancel, nil
}

func (r *Reader) Services(ctx context.Context, contextName, node string) ([]talos.Service, error) {
	c, ctx, cancel, err := r.onNode(ctx, contextName, node)
	if err != nil {
		return nil, err
	}
	defer cancel()
	return services(ctx, c)
}

// services lists the services of the node ctx targets, sorted by ID.
func services(ctx context.Context, c *client.Client) ([]talos.Service, error) {
	resp, err := c.ServiceList(ctx)
	if err != nil {
		return nil, rpcErr(ctx, err)
	}
	m, err := first(resp.GetMessages())
	if err != nil {
		return nil, err
	}
	out := make([]talos.Service, 0, len(m.GetServices()))
	for _, s := range m.GetServices() {
		h := s.GetHealth()
		out = append(out, talos.Service{
			ID:     s.GetId(),
			State:  s.GetState(),
			Health: serviceHealth(h != nil, h.GetUnknown(), h.GetHealthy()),
		})
	}
	slices.SortFunc(out, func(a, b talos.Service) int { return cmp.Compare(a.ID, b.ID) })
	return out, nil
}

func (r *Reader) Network(ctx context.Context, contextName, node string) (talos.Network, error) {
	c, ctx, cancel, err := r.onNode(ctx, contextName, node)
	if err != nil {
		return talos.Network{}, err
	}
	defer cancel()

	out := talos.Network{Addresses: []talos.Address{}, Links: []talos.Link{}, Routes: []talos.Route{}}

	addresses, err := safe.StateListAll[*network.AddressStatus](ctx, c.COSI)
	if err != nil {
		return talos.Network{}, rpcErr(ctx, err)
	}
	for a := range addresses.All() {
		out.Addresses = append(out.Addresses, talos.Address{
			Interface: a.TypedSpec().LinkName,
			Address:   a.TypedSpec().Address.String(),
		})
	}
	slices.SortFunc(out.Addresses, func(a, b talos.Address) int {
		return cmp.Or(cmp.Compare(a.Interface, b.Interface), cmp.Compare(a.Address, b.Address))
	})

	links, err := safe.StateListAll[*network.LinkStatus](ctx, c.COSI)
	if err != nil {
		return talos.Network{}, rpcErr(ctx, err)
	}
	for l := range links.All() {
		spec := l.TypedSpec()
		out.Links = append(out.Links, talos.Link{
			Name: l.Metadata().ID(),
			MAC:  spec.HardwareAddr.String(),
			MTU:  int(spec.MTU),
			Up: linkUp(spec.OperationalState == nethelpers.OperStateUp,
				spec.OperationalState == nethelpers.OperStateUnknown, spec.LinkState),
		})
	}
	slices.SortFunc(out.Links, func(a, b talos.Link) int { return cmp.Compare(a.Name, b.Name) })

	routes, err := safe.StateListAll[*network.RouteStatus](ctx, c.COSI)
	if err != nil {
		return talos.Network{}, rpcErr(ctx, err)
	}
	for rt := range routes.All() {
		spec := rt.TypedSpec()
		// The zero values would print as "invalid Prefix" and "invalid IP":
		// no destination is a default route, no gateway an on-link one.
		route := talos.Route{Destination: "default", Interface: spec.OutLinkName, Metric: int(spec.Priority)}
		if spec.Destination.IsValid() {
			route.Destination = spec.Destination.String()
		}
		if spec.Gateway.IsValid() {
			route.Gateway = spec.Gateway.String()
		}
		out.Routes = append(out.Routes, route)
	}
	slices.SortFunc(out.Routes, func(a, b talos.Route) int {
		return cmp.Or(
			cmp.Compare(a.Destination, b.Destination),
			cmp.Compare(a.Interface, b.Interface),
			cmp.Compare(a.Gateway, b.Gateway),
			cmp.Compare(a.Metric, b.Metric),
		)
	})

	return out, nil
}

func (r *Reader) Disks(ctx context.Context, contextName, node string) (talos.Disks, error) {
	c, ctx, cancel, err := r.onNode(ctx, contextName, node)
	if err != nil {
		return talos.Disks{}, err
	}
	defer cancel()

	out := talos.Disks{Disks: []talos.Disk{}, Mounts: []talos.Mount{}}

	// ponytail: the Disks RPC is the one call that returns the disk type on
	// every Talos version. Its talosctl command is already gone; when the RPC
	// goes too, derive the type from the block.Disk resource (transport,
	// rotational, cdrom) as the Talos server does.
	disks, err := c.Disks(ctx)
	if err != nil {
		return talos.Disks{}, rpcErr(ctx, err)
	}
	for _, m := range disks.GetMessages() {
		for _, d := range m.GetDisks() {
			out.Disks = append(out.Disks, talos.Disk{
				Device:    d.GetDeviceName(),
				Model:     d.GetModel(),
				Type:      d.GetType().String(),
				SizeBytes: d.GetSize(),
			})
		}
	}
	slices.SortFunc(out.Disks, func(a, b talos.Disk) int { return cmp.Compare(a.Device, b.Device) })

	mounts, err := c.Mounts(ctx)
	if err != nil {
		return talos.Disks{}, rpcErr(ctx, err)
	}
	types := mountTypes(ctx, c)
	for _, m := range mounts.GetMessages() {
		for _, s := range m.GetStats() {
			// Despite its name, Filesystem is the source device.
			if !isRealMount(s.GetFilesystem()) {
				continue
			}
			out.Mounts = append(out.Mounts, talos.Mount{
				Source:         s.GetFilesystem(),
				Target:         s.GetMountedOn(),
				Filesystem:     types[s.GetMountedOn()],
				SizeBytes:      s.GetSize(),
				AvailableBytes: s.GetAvailable(),
			})
		}
	}
	slices.SortFunc(out.Mounts, func(a, b talos.Mount) int {
		return cmp.Or(cmp.Compare(a.Target, b.Target), cmp.Compare(a.Source, b.Source))
	})

	return out, nil
}

// mountTypes maps a mount target to its filesystem type, which the Mounts
// call does not report. It is optional: a mount without a match, or a node
// that serves neither resource, just shows no type.
func mountTypes(ctx context.Context, c *client.Client) map[string]string {
	types := map[string]string{}

	// block.MountStatus exists from Talos 1.10; an older node answers that
	// the type is not supported.
	if list, err := safe.StateListAll[*block.MountStatus](ctx, c.COSI); err == nil {
		for m := range list.All() {
			types[m.TypedSpec().Target] = m.TypedSpec().Filesystem.String()
		}
	}
	if len(types) > 0 {
		return types
	}
	// Its predecessor, on every version.
	if list, err := safe.StateListAll[*runtime.MountStatus](ctx, c.COSI); err == nil {
		for m := range list.All() {
			types[m.TypedSpec().Target] = m.TypedSpec().FilesystemType
		}
	}
	return types
}
