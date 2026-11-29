package api

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/pagottoo/skopos/internal/talos"
	"github.com/pagottoo/skopos/internal/talos/fake"
)

// slowReader never answers Cluster until the request is cancelled.
type slowReader struct{ talos.Reader }

func (slowReader) Cluster(ctx context.Context, _ string) (talos.Cluster, error) {
	<-ctx.Done()
	return talos.Cluster{}, ctx.Err()
}

func TestClusterReturnsPartialResultsWithPerNodeError(t *testing.T) {
	rec := get(t, newTestHandler(fake.New()), "/api/v1/contexts/demo/cluster")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	c := decode[talos.Cluster](t, rec)
	if len(c.Nodes) != 5 {
		t.Fatalf("got %d nodes, want 5", len(c.Nodes))
	}
	failed := 0
	for _, n := range c.Nodes {
		if n.Error != "" {
			failed++
		}
	}
	if failed != 1 {
		t.Fatalf("got %d nodes with an error, want 1", failed)
	}
}

func TestClusterUnknownContextIs404(t *testing.T) {
	wantError(t, get(t, newTestHandler(fake.New()), "/api/v1/contexts/nope/cluster"),
		http.StatusNotFound, "not_found")
}

func TestClusterTimeoutIs504(t *testing.T) {
	h := New(Config{
		Reader:       slowReader{fake.New()},
		Resolver:     LocalResolver,
		AllowedHosts: map[string]bool{"example.com": true},
		Timeout:      10 * time.Millisecond,
	})
	wantError(t, get(t, h, "/api/v1/contexts/demo/cluster"), http.StatusGatewayTimeout, "timeout")
}

func TestEtcd(t *testing.T) {
	rec := get(t, newTestHandler(fake.New()), "/api/v1/contexts/demo/etcd")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	e := decode[talos.Etcd](t, rec)
	leaders := 0
	for _, m := range e.Members {
		if m.Leader {
			leaders++
		}
	}
	if len(e.Members) != 3 || leaders != 1 {
		t.Fatalf("got %d members and %d leaders, want 3 and 1", len(e.Members), leaders)
	}
}
