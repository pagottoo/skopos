package api

import (
	"net/http"
	"slices"
	"testing"

	"github.com/pagottoo/skopos/internal/talos"
	"github.com/pagottoo/skopos/internal/talos/fake"
)

func TestNodeOverview(t *testing.T) {
	rec := get(t, newTestHandler(fake.New()), "/api/v1/contexts/demo/nodes/cp-1")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	n := decode[talos.NodeOverview](t, rec)
	if n.Hostname != "cp-1" || n.Role != talos.RoleControlPlane || n.Hardware.CPUCores == 0 {
		t.Fatalf("got %+v", n)
	}
}

func TestNodeErrors(t *testing.T) {
	h := newTestHandler(fake.New())
	cases := []struct {
		name   string
		path   string
		status int
		code   string
	}{
		{"unknown node", "/api/v1/contexts/demo/nodes/nope", http.StatusNotFound, "not_found"},
		{"unknown context", "/api/v1/contexts/nope/nodes/cp-1", http.StatusNotFound, "not_found"},
		{"unreachable node", "/api/v1/contexts/demo/nodes/worker-2", http.StatusBadGateway, "upstream_error"},
		{"unknown node services", "/api/v1/contexts/demo/nodes/nope/services", http.StatusNotFound, "not_found"},
		{"unknown node network", "/api/v1/contexts/demo/nodes/nope/network", http.StatusNotFound, "not_found"},
		{"unknown node disks", "/api/v1/contexts/demo/nodes/nope/disks", http.StatusNotFound, "not_found"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wantError(t, get(t, h, tc.path), tc.status, tc.code)
		})
	}
}

func TestNodeServices(t *testing.T) {
	rec := get(t, newTestHandler(fake.New()), "/api/v1/contexts/demo/nodes/cp-1/services")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	svcs := decode[[]talos.Service](t, rec)
	if !slices.ContainsFunc(svcs, func(s talos.Service) bool { return s.ID == "kubelet" }) {
		t.Fatalf("kubelet not in %+v", svcs)
	}
}

func TestNodeNetwork(t *testing.T) {
	rec := get(t, newTestHandler(fake.New()), "/api/v1/contexts/demo/nodes/cp-1/network")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	n := decode[talos.Network](t, rec)
	if len(n.Addresses) == 0 || len(n.Links) == 0 || len(n.Routes) == 0 {
		t.Fatalf("got %+v", n)
	}
}

func TestNodeDisks(t *testing.T) {
	rec := get(t, newTestHandler(fake.New()), "/api/v1/contexts/demo/nodes/cp-1/disks")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	d := decode[talos.Disks](t, rec)
	if len(d.Disks) == 0 || len(d.Mounts) == 0 {
		t.Fatalf("got %+v", d)
	}
}
