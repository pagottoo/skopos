package fake

import (
	"bufio"
	"context"
	"errors"
	"testing"

	"github.com/pagottoo/skopos/internal/talos"
)

// The fake must satisfy the interface the API depends on.
var _ talos.Reader = New()

func TestClusterHasOneUnreachableNode(t *testing.T) {
	c, err := New().Cluster(context.Background(), "demo")
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Nodes) != 5 {
		t.Fatalf("got %d nodes, want 5", len(c.Nodes))
	}
	unreachable := 0
	for _, n := range c.Nodes {
		if n.Error != "" {
			unreachable++
		}
	}
	if unreachable != 1 {
		t.Fatalf("got %d unreachable nodes, want 1", unreachable)
	}
}

func TestUnknownNamesAreNotFound(t *testing.T) {
	r := New()
	ctx := context.Background()
	if _, err := r.Cluster(ctx, "nope"); !errors.Is(err, talos.ErrNotFound) {
		t.Errorf("unknown context: got %v, want ErrNotFound", err)
	}
	if _, err := r.Node(ctx, "demo", "nope"); !errors.Is(err, talos.ErrNotFound) {
		t.Errorf("unknown node: got %v, want ErrNotFound", err)
	}
	if _, err := r.Logs(ctx, "demo", "cp-1", "nope"); !errors.Is(err, talos.ErrNotFound) {
		t.Errorf("unknown service: got %v, want ErrNotFound", err)
	}
}

func TestUnreachableNodeReturnsError(t *testing.T) {
	_, err := New().Node(context.Background(), "demo", "worker-2")
	if err == nil || errors.Is(err, talos.ErrNotFound) {
		t.Fatalf("got %v, want an error that is not ErrNotFound", err)
	}
}

func TestWorkersDoNotRunEtcd(t *testing.T) {
	svcs, err := New().Services(context.Background(), "demo", "worker-1")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range svcs {
		if s.ID == "etcd" {
			t.Fatal("worker lists etcd service")
		}
	}
}

func TestLogsStreamStopsWhenContextIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	rc, err := New().Logs(ctx, "demo", "cp-1", "kubelet")
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()

	sc := bufio.NewScanner(rc)
	for i := 0; i < 3; i++ {
		if !sc.Scan() {
			t.Fatalf("stream ended after %d lines, want at least 3", i)
		}
	}
	cancel()
	for sc.Scan() {
		// Drain; the stream must end soon after cancellation.
	}
}
