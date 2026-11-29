// Package fake is an in-memory talos.Reader backed by fixture data. It is used
// by the API tests and by `skopos --demo`.
package fake

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/pagottoo/skopos/internal/talos"
)

const contextName = "demo"

const gib = 1 << 30

// One worker is on an older Talos version and one is unreachable, so the UI
// has version skew and a failure to render.
var nodes = []talos.Node{
	{ID: "cp-1", Hostname: "cp-1", Role: talos.RoleControlPlane, Addresses: []string{"10.5.0.2"}, TalosVersion: "v1.9.5", KubeletVersion: "v1.32.3", Stage: "running", Ready: true, CPUUsage: 0.21, MemoryUsed: 3 * gib, MemoryTotal: 8 * gib, UptimeSeconds: 1_209_600},
	{ID: "cp-2", Hostname: "cp-2", Role: talos.RoleControlPlane, Addresses: []string{"10.5.0.3"}, TalosVersion: "v1.9.5", KubeletVersion: "v1.32.3", Stage: "running", Ready: true, CPUUsage: 0.18, MemoryUsed: 3 * gib, MemoryTotal: 8 * gib, UptimeSeconds: 1_209_540},
	{ID: "cp-3", Hostname: "cp-3", Role: talos.RoleControlPlane, Addresses: []string{"10.5.0.4"}, TalosVersion: "v1.9.5", KubeletVersion: "v1.32.3", Stage: "running", Ready: true, CPUUsage: 0.25, MemoryUsed: 4 * gib, MemoryTotal: 8 * gib, UptimeSeconds: 1_209_480},
	{ID: "worker-1", Hostname: "worker-1", Role: talos.RoleWorker, Addresses: []string{"10.5.0.5"}, TalosVersion: "v1.9.4", KubeletVersion: "v1.32.3", Stage: "running", Ready: true, CPUUsage: 0.62, MemoryUsed: 11 * gib, MemoryTotal: 16 * gib, UptimeSeconds: 2_592_000},
	{ID: "worker-2", Hostname: "worker-2", Role: talos.RoleWorker, Addresses: []string{"10.5.0.6"}, Error: "rpc error: code = Unavailable desc = connection refused"},
}

var services = []talos.Service{
	{ID: "apid", State: "Running", Health: "healthy"},
	{ID: "containerd", State: "Running", Health: "healthy"},
	{ID: "cri", State: "Running", Health: "healthy"},
	{ID: "etcd", State: "Running", Health: "healthy"},
	{ID: "kubelet", State: "Running", Health: "healthy"},
	{ID: "machined", State: "Running", Health: "unknown"},
	{ID: "trustd", State: "Running", Health: "healthy"},
	{ID: "udevd", State: "Running", Health: "healthy"},
}

type Reader struct{}

func New() Reader { return Reader{} }

func checkContext(name string) error {
	if name != contextName {
		return fmt.Errorf("context %q: %w", name, talos.ErrNotFound)
	}
	return nil
}

// reachableNode returns the node, ErrNotFound if it does not exist, or the
// node's connection error if it is the unreachable one.
func reachableNode(ctxName, hostname string) (talos.Node, error) {
	if err := checkContext(ctxName); err != nil {
		return talos.Node{}, err
	}
	i := slices.IndexFunc(nodes, func(n talos.Node) bool { return n.ID == hostname })
	if i < 0 {
		return talos.Node{}, fmt.Errorf("node %q: %w", hostname, talos.ErrNotFound)
	}
	if nodes[i].Error != "" {
		return talos.Node{}, errors.New(nodes[i].Error)
	}
	return nodes[i], nil
}

func (Reader) Contexts() talos.ContextList {
	return talos.ContextList{Names: []string{contextName}, Default: contextName}
}

func (Reader) Cluster(_ context.Context, ctxName string) (talos.Cluster, error) {
	if err := checkContext(ctxName); err != nil {
		return talos.Cluster{}, err
	}
	return talos.Cluster{Name: "demo-cluster", Nodes: slices.Clone(nodes)}, nil
}

func (Reader) Etcd(_ context.Context, ctxName string) (talos.Etcd, error) {
	if err := checkContext(ctxName); err != nil {
		return talos.Etcd{}, err
	}
	return talos.Etcd{
		Members: []talos.EtcdMember{
			{Hostname: "cp-1", NodeID: "cp-1", ID: "8e9e05c52164694d", Leader: true, DBSizeBytes: 24_576_000},
			{Hostname: "cp-2", NodeID: "cp-2", ID: "91bc3c398fb3c146", DBSizeBytes: 24_571_904},
			{Hostname: "cp-3", NodeID: "cp-3", ID: "fd422379fda50e48", DBSizeBytes: 24_580_096},
		},
		Alarms: []string{},
	}, nil
}

func (Reader) Node(_ context.Context, ctxName, node string) (talos.NodeOverview, error) {
	n, err := reachableNode(ctxName, node)
	if err != nil {
		return talos.NodeOverview{}, err
	}
	return talos.NodeOverview{
		Node: n,
		Hardware: talos.Hardware{
			Manufacturer: "QEMU",
			ProductName:  "Standard PC (Q35 + ICH9, 2009)",
			CPUModel:     "AMD EPYC 7543 32-Core Processor",
			CPUCores:     4,
		},
		UnmetConditions: []talos.Condition{},
	}, nil
}

func (Reader) Services(_ context.Context, ctxName, node string) ([]talos.Service, error) {
	n, err := reachableNode(ctxName, node)
	if err != nil {
		return nil, err
	}
	out := slices.Clone(services)
	if n.Role != talos.RoleControlPlane {
		out = slices.DeleteFunc(out, func(s talos.Service) bool { return s.ID == "etcd" })
	}
	return out, nil
}

func (Reader) Network(_ context.Context, ctxName, node string) (talos.Network, error) {
	n, err := reachableNode(ctxName, node)
	if err != nil {
		return talos.Network{}, err
	}
	return talos.Network{
		Addresses: []talos.Address{
			{Interface: "lo", Address: "127.0.0.1/8"},
			{Interface: "eth0", Address: n.Addresses[0] + "/24"},
		},
		Links: []talos.Link{
			{Name: "lo", MAC: "00:00:00:00:00:00", MTU: 65536, Up: true},
			{Name: "eth0", MAC: "52:54:00:12:34:56", MTU: 1500, Up: true},
		},
		Routes: []talos.Route{
			{Destination: "0.0.0.0/0", Gateway: "10.5.0.1", Interface: "eth0", Metric: 1024},
			{Destination: "10.5.0.0/24", Gateway: "", Interface: "eth0", Metric: 1024},
		},
	}, nil
}

func (Reader) Disks(_ context.Context, ctxName, node string) (talos.Disks, error) {
	if _, err := reachableNode(ctxName, node); err != nil {
		return talos.Disks{}, err
	}
	return talos.Disks{
		Disks: []talos.Disk{
			{Device: "/dev/vda", Model: "QEMU HARDDISK", Type: "HDD", SizeBytes: 100 * gib},
		},
		Mounts: []talos.Mount{
			{Source: "/dev/vda4", Target: "/var", Filesystem: "xfs", SizeBytes: 98 * gib, AvailableBytes: 81 * gib},
			{Source: "/dev/vda3", Target: "/system/state", Filesystem: "xfs", SizeBytes: 100 << 20, AvailableBytes: 88 << 20},
		},
	}, nil
}

func (r Reader) Logs(ctx context.Context, ctxName, node, service string) (io.ReadCloser, error) {
	svcs, err := r.Services(ctx, ctxName, node)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(svcs, func(s talos.Service) bool { return s.ID == service }) {
		return nil, fmt.Errorf("service %q: %w", service, talos.ErrNotFound)
	}
	initial := []string{
		fmt.Sprintf("%s: service starting", service),
		fmt.Sprintf("%s: service started", service),
		fmt.Sprintf("%s: health check successful", service),
	}
	return stream(ctx, initial, func(i int) string {
		return fmt.Sprintf("%s: periodic status ok (%d)", service, i)
	}), nil
}

func (Reader) Dmesg(ctx context.Context, ctxName, node string) (io.ReadCloser, error) {
	if _, err := reachableNode(ctxName, node); err != nil {
		return nil, err
	}
	initial := []string{
		"[    0.000000] Linux version 6.12.18-talos",
		"[    0.412345] smpboot: Allowing 4 CPUs, 0 hotplug CPUs",
		"[    1.873210] EXT4-fs (vda3): mounted filesystem",
	}
	return stream(ctx, initial, func(i int) string {
		return fmt.Sprintf("[%5d.000000] demo: kernel message %d", 100+i, i)
	}), nil
}

// stream writes the initial lines, then one more line per second until ctx is
// cancelled or the reader is closed.
func stream(ctx context.Context, initial []string, next func(i int) string) io.ReadCloser {
	pr, pw := io.Pipe()
	go func() {
		defer pw.Close()
		for _, line := range initial {
			if _, err := fmt.Fprintln(pw, line); err != nil {
				return
			}
		}
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for i := 0; ; i++ {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				if _, err := fmt.Fprintln(pw, next(i)); err != nil {
					return
				}
			}
		}
	}()
	return pr
}
