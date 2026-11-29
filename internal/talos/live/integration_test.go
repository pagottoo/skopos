//go:build integration

package live

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/pagottoo/skopos/internal/talos"
)

// These tests run against the cluster hack/integration.sh creates: one
// control plane and one worker.

func integrationReader(t *testing.T) (*Reader, string) {
	t.Helper()
	path := os.Getenv("SKOPOS_IT_TALOSCONFIG")
	if path == "" {
		t.Fatal("SKOPOS_IT_TALOSCONFIG is not set; run hack/integration.sh")
	}
	r, err := New(path, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close() })
	return r, r.Contexts().Default
}

func ctxWithTimeout(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	return ctx
}

// noNulls fails when a value encodes any JSON null: the frontend expects
// empty lists as [].
func noNulls(t *testing.T, name string, v any) {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "null") {
		t.Errorf("%s encodes a null: %s", name, data)
	}
}

func controlPlane(t *testing.T, nodes []talos.Node) talos.Node {
	t.Helper()
	for _, n := range nodes {
		if n.Role == talos.RoleControlPlane {
			return n
		}
	}
	t.Fatalf("no control plane node in %+v", nodes)
	return talos.Node{}
}

func TestIntegrationCluster(t *testing.T) {
	r, name := integrationReader(t)
	c, err := r.Cluster(ctxWithTimeout(t), name)
	if err != nil {
		t.Fatal(err)
	}
	noNulls(t, "cluster", c)
	if c.Name == "" {
		t.Error("cluster name is empty")
	}
	if len(c.Nodes) != 2 {
		t.Fatalf("got %d nodes, want 2: %+v", len(c.Nodes), c.Nodes)
	}
	roles := map[string]int{}
	ids := map[string]bool{}
	for _, n := range c.Nodes {
		t.Logf("node: %+v", n)
		roles[n.Role]++
		ids[n.ID] = true
		if n.Error != "" {
			t.Errorf("%s: unexpected error %q", n.Hostname, n.Error)
			continue
		}
		if n.ID == "" || n.Hostname == "" || len(n.Addresses) == 0 {
			t.Errorf("identity incomplete: %+v", n)
		}
		if !strings.HasPrefix(n.TalosVersion, "v") {
			t.Errorf("%s: Talos version %q", n.Hostname, n.TalosVersion)
		}
		if !strings.HasPrefix(n.KubeletVersion, "v") {
			t.Errorf("%s: kubelet version %q", n.Hostname, n.KubeletVersion)
		}
		if n.Stage != "running" || !n.Ready {
			t.Errorf("%s: stage %q ready %v", n.Hostname, n.Stage, n.Ready)
		}
		if n.CPUUsage < 0 || n.CPUUsage > 1 {
			t.Errorf("%s: CPU usage %v", n.Hostname, n.CPUUsage)
		}
		if n.MemoryTotal == 0 || n.MemoryUsed == 0 || n.MemoryUsed > n.MemoryTotal {
			t.Errorf("%s: memory %d of %d", n.Hostname, n.MemoryUsed, n.MemoryTotal)
		}
		if n.UptimeSeconds <= 0 || n.UptimeSeconds > 24*3600 {
			t.Errorf("%s: uptime %d s", n.Hostname, n.UptimeSeconds)
		}
	}
	if roles[talos.RoleControlPlane] != 1 || roles[talos.RoleWorker] != 1 {
		t.Errorf("roles: %v", roles)
	}
	if len(ids) != 2 {
		t.Errorf("node IDs are not unique: %v", ids)
	}
}

func TestIntegrationNodeDetail(t *testing.T) {
	r, name := integrationReader(t)
	ctx := ctxWithTimeout(t)
	c, err := r.Cluster(ctx, name)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range c.Nodes {
		t.Run(n.Hostname, func(t *testing.T) {
			o, err := r.Node(ctx, name, n.ID)
			if err != nil {
				t.Fatal(err)
			}
			noNulls(t, "node", o)
			t.Logf("hardware: %+v, unmet: %+v", o.Hardware, o.UnmetConditions)
			if o.ID != n.ID || o.Hostname != n.Hostname {
				t.Errorf("identity changed: %+v", o.Node)
			}
			if o.Hardware.CPUCores <= 0 {
				t.Errorf("CPU cores = %d", o.Hardware.CPUCores)
			}

			svcs, err := r.Services(ctx, name, n.ID)
			if err != nil {
				t.Fatal(err)
			}
			noNulls(t, "services", svcs)
			byID := map[string]talos.Service{}
			for _, s := range svcs {
				byID[s.ID] = s
			}
			for _, want := range []string{"apid", "containerd", "kubelet", "machined"} {
				if s, ok := byID[want]; !ok {
					t.Errorf("service %s missing from %v", want, svcs)
				} else if s.State != "Running" {
					t.Errorf("service %s is %q", want, s.State)
				}
			}
			if _, hasEtcd := byID["etcd"]; hasEtcd != (n.Role == talos.RoleControlPlane) {
				t.Errorf("etcd service present = %v on a %s", hasEtcd, n.Role)
			}

			net, err := r.Network(ctx, name, n.ID)
			if err != nil {
				t.Fatal(err)
			}
			noNulls(t, "network", net)
			if len(net.Addresses) == 0 || len(net.Links) == 0 || len(net.Routes) == 0 {
				t.Errorf("network incomplete: %+v", net)
			}
			up := map[string]bool{}
			for _, l := range net.Links {
				up[l.Name] = l.Up
			}
			// The kernel reports lo's state as "unknown", not "up".
			if !up["eth0"] || !up["lo"] {
				t.Errorf("eth0 and lo should be up: %+v", net.Links)
			}
			defaultRoute := false
			for _, rt := range net.Routes {
				defaultRoute = defaultRoute || (rt.Destination == "default" && rt.Gateway != "")
			}
			if !defaultRoute {
				t.Errorf("no default route with a gateway: %+v", net.Routes)
			}

			d, err := r.Disks(ctx, name, n.ID)
			if err != nil {
				t.Fatal(err)
			}
			noNulls(t, "disks", d)
			t.Logf("disks: %+v", d)
			// Nothing is asserted about d.Disks or a mount's filesystem type:
			// a Docker node has no block devices and no mount status
			// resources, so both are legitimately empty here.
			if len(d.Mounts) == 0 {
				t.Error("no mounts")
			}
			for _, m := range d.Mounts {
				if !strings.HasPrefix(m.Source, "/dev/") {
					t.Errorf("pseudo-filesystem not filtered: %+v", m)
				}
				if m.AvailableBytes > m.SizeBytes {
					t.Errorf("available exceeds size: %+v", m)
				}
			}
		})
	}
}

// With discovery disabled the reader knows a node only by an address from
// the talosconfig. The test cluster has discovery, so this asks for a summary
// the way that fallback would: by the endpoint, which here carries a port.
func TestIntegrationSummaryByConfigAddress(t *testing.T) {
	r, name := integrationReader(t)
	c, err := r.clientFor(name)
	if err != nil {
		t.Fatal(err)
	}
	addrs := configNodes(nil, c.GetConfigContext().Endpoints)
	if len(addrs) != 1 {
		t.Fatalf("endpoints: %v", addrs)
	}
	s, err := r.summary(ctxWithTimeout(t), c, name, nodeRef{ID: addrs[0], Hostname: addrs[0], Addresses: addrs})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("node: %+v", s.node)
	if s.node.Hostname == addrs[0] || s.node.Hostname == "" {
		t.Errorf("hostname was not read from the node: %q", s.node.Hostname)
	}
	if s.node.Role != talos.RoleControlPlane {
		t.Errorf("role %q; the endpoint is the control plane node", s.node.Role)
	}
}

func TestIntegrationEtcd(t *testing.T) {
	r, name := integrationReader(t)
	e, err := r.Etcd(ctxWithTimeout(t), name)
	if err != nil {
		t.Fatal(err)
	}
	noNulls(t, "etcd", e)
	t.Logf("etcd: %+v", e)
	if len(e.Members) != 1 {
		t.Fatalf("got %d members, want 1", len(e.Members))
	}
	m := e.Members[0]
	if m.Error != "" || !m.Leader || m.Learner || m.DBSizeBytes <= 0 || m.ID == "" || m.Hostname == "" {
		t.Errorf("member: %+v", m)
	}
	c, err := r.Cluster(ctxWithTimeout(t), name)
	if err != nil {
		t.Fatal(err)
	}
	if cp := controlPlane(t, c.Nodes); m.NodeID != cp.ID {
		t.Errorf("member node ID %q does not match the control plane's ID %q", m.NodeID, cp.ID)
	}
	if len(e.Alarms) != 0 {
		t.Errorf("unexpected alarms: %v", e.Alarms)
	}
}

// readLines returns the first n lines of a stream, failing if they do not
// arrive in time.
func readLines(t *testing.T, open func(context.Context) (interface {
	Read([]byte) (int, error)
	Close() error
}, error), n int) []string {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rc, err := open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	lines := make(chan string, n)
	go func() {
		defer close(lines)
		sc := bufio.NewScanner(rc)
		sc.Buffer(make([]byte, 64<<10), 1<<20)
		for i := 0; i < n && sc.Scan(); i++ {
			lines <- sc.Text()
		}
	}()
	var got []string
	timeout := time.After(20 * time.Second)
	for len(got) < n {
		select {
		case line, ok := <-lines:
			if !ok {
				t.Fatalf("stream ended after %d lines, want %d", len(got), n)
			}
			got = append(got, line)
		case <-timeout:
			t.Fatalf("got %d lines in 20s, want %d", len(got), n)
		}
	}
	// Close must return promptly even though the stream is in follow mode.
	closed := make(chan error, 1)
	go func() { closed <- rc.Close() }()
	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		t.Fatal("Close did not return within 5s")
	}
	return got
}

func TestIntegrationStreams(t *testing.T) {
	r, name := integrationReader(t)
	c, err := r.Cluster(ctxWithTimeout(t), name)
	if err != nil {
		t.Fatal(err)
	}
	cp := controlPlane(t, c.Nodes)

	logs := readLines(t, func(ctx context.Context) (interface {
		Read([]byte) (int, error)
		Close() error
	}, error) {
		return r.Logs(ctx, name, cp.ID, "kubelet")
	}, 3)
	t.Logf("kubelet log sample: %q", logs)

	// Each dmesg record must arrive as its own line. If records run together
	// here, the reader has to add a newline after each record.
	dmesg := readLines(t, func(ctx context.Context) (interface {
		Read([]byte) (int, error)
		Close() error
	}, error) {
		return r.Dmesg(ctx, name, cp.ID)
	}, 5)
	t.Logf("dmesg sample: %q", dmesg)
	for _, line := range dmesg {
		if len(line) > 2000 {
			t.Errorf("dmesg line is %d bytes long; records are probably not newline-terminated", len(line))
		}
	}
}

func TestIntegrationUnknownNames(t *testing.T) {
	r, name := integrationReader(t)
	ctx := ctxWithTimeout(t)
	c, err := r.Cluster(ctx, name)
	if err != nil {
		t.Fatal(err)
	}
	id := c.Nodes[0].ID

	cases := map[string]func() error{
		"context":          func() error { _, err := r.Cluster(ctx, "nope"); return err },
		"node":             func() error { _, err := r.Node(ctx, name, "203.0.113.99"); return err },
		"node by hostname": func() error { _, err := r.Node(ctx, name, c.Nodes[0].Hostname); return err },
		"node services":    func() error { _, err := r.Services(ctx, name, "203.0.113.99"); return err },
		"service":          func() error { _, err := r.Logs(ctx, name, id, "nope"); return err },
		"service path":     func() error { _, err := r.Logs(ctx, name, id, "../../etc/passwd"); return err },
		"dmesg node":       func() error { _, err := r.Dmesg(ctx, name, "203.0.113.99"); return err },
	}
	for what, call := range cases {
		if err := call(); !errors.Is(err, talos.ErrNotFound) {
			t.Errorf("unknown %s: got %v, want ErrNotFound", what, err)
		}
	}
}
