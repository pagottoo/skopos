# Skopos Backend Skeleton (Demo Mode) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A `skopos --demo` binary that serves the complete v1 HTTP API from built-in fixture data, with every security and extension seam from the spec in place.

**Architecture:** One Go binary using only the standard library. `internal/talos` defines the domain types and a `Reader` interface; `internal/talos/fake` implements it with fixtures. `internal/api` turns a `Reader` into an HTTP handler wrapped in three middlewares: Host check, identity, request log. Every API route declares the permission it requires.

**Tech Stack:** Go 1.26, standard library only (`net/http` pattern routing, `log/slog`, `embed`). No third-party dependencies in this plan.

**Spec:** `docs/superpowers/specs/2026-11-28-skopos-design.md`

**This is plan 1 of 4.** Each plan produces working software on its own.

| Plan | Delivers | Depends on |
|---|---|---|
| 1. Backend skeleton (this one) | Full API served from demo data | — |
| 2. Real Talos reader | `internal/talos` implementation against a real cluster, integration test | 1 |
| 3. Frontend | React UI for all v1 screens, browser auto-open | 1, design system |
| 4. Release and community | GoReleaser, CI, README, CONTRIBUTING, AGENTS.md | 1–3 |

Plans 2–4 are written when their turn comes. Plan 2 in particular must be
written against the actual `github.com/siderolabs/talos/pkg/machinery` API as
read from its source at that time, not from memory.

**Assumption to confirm before Task 1:** the Go module path is
`github.com/pagottoo/skopos`. If the GitHub account that will host the
repository is different, replace that string everywhere in this plan.

---

## File map

| File | Responsibility |
|---|---|
| `go.mod` | Module definition |
| `Makefile` | `dev`, `test`, `lint`, `build` |
| `.gitignore`, `LICENSE` | Repository basics |
| `internal/talos/talos.go` | `Reader` interface, `ErrNotFound` |
| `internal/talos/types.go` | Domain types returned by `Reader`, with JSON tags |
| `internal/talos/fake/fake.go` | Fixture-backed `Reader` for tests and demo mode |
| `internal/api/respond.go` | JSON and error-envelope responses, error mapping |
| `internal/api/auth.go` | `Permission`, `Identity`, `Resolver`, `identify`, `require` |
| `internal/api/hostcheck.go` | Host and Origin validation |
| `internal/api/logging.go` | Request log with identity |
| `internal/api/spa.go` | Serves the embedded UI with fallback to `index.html` |
| `internal/api/server.go` | `Config`, `New`, the route table |
| `internal/api/query.go` | Shared helper for JSON query handlers (timeout, error mapping) |
| `internal/api/session.go`, `contexts.go`, `cluster.go`, `etcd.go`, `node.go`, `services.go`, `network.go`, `disks.go` | One handler each |
| `internal/api/stream.go`, `logs.go`, `dmesg.go` | SSE helper and the two stream handlers |
| `web/embed.go`, `web/dist/index.html` | Embedded UI (placeholder page until plan 3) |
| `cmd/skopos/main.go` | Flags, wiring, graceful shutdown |

All commands run from the repository root, `/Users/pagottoo/github/skopos`.

---

### Task 1: Repository scaffold

**Files:**
- Create: `go.mod`, `.gitignore`, `LICENSE`, `Makefile`

- [ ] **Step 1: Create the module**

Run: `go mod init github.com/pagottoo/skopos`
Expected: `go: creating new go.mod: module github.com/pagottoo/skopos`

- [ ] **Step 2: Create `.gitignore`**

```gitignore
/bin/
node_modules/
.DS_Store
```

- [ ] **Step 3: Download the Apache-2.0 license text**

Run: `curl -fsSL -o LICENSE https://www.apache.org/licenses/LICENSE-2.0.txt && head -3 LICENSE`
Expected: output contains `Apache License` and `Version 2.0, January 2004`

- [ ] **Step 4: Create `Makefile`** (recipe lines are indented with a tab)

```makefile
.PHONY: dev test lint build

dev:
	go run ./cmd/skopos --demo

test:
	go test ./...

lint:
	go vet ./...
	@test -z "$$(gofmt -l .)" || (echo "gofmt needed on:"; gofmt -l .; exit 1)

build:
	go build -o bin/skopos ./cmd/skopos
```

- [ ] **Step 5: Commit**

```bash
git add go.mod .gitignore LICENSE Makefile
git commit -m "chore: scaffold module, license and Makefile"
```

---

### Task 2: Domain types, Reader interface and fake reader

**Files:**
- Create: `internal/talos/talos.go`, `internal/talos/types.go`, `internal/talos/fake/fake.go`
- Test: `internal/talos/fake/fake_test.go`

- [ ] **Step 1: Create `internal/talos/talos.go`**

```go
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
```

- [ ] **Step 2: Create `internal/talos/types.go`**

```go
package talos

const (
	RoleControlPlane = "controlplane"
	RoleWorker       = "worker"
)

type ContextList struct {
	Names   []string `json:"contexts"`
	Default string   `json:"default"`
}

type Cluster struct {
	Name  string `json:"name"`
	Nodes []Node `json:"nodes"`
}

// Node is one row of the fleet table. When the node could not be queried,
// Error is set and the fields that come from the node itself are empty.
type Node struct {
	Hostname       string   `json:"hostname"`
	Role           string   `json:"role"`
	Addresses      []string `json:"addresses"`
	TalosVersion   string   `json:"talosVersion,omitempty"`
	KubeletVersion string   `json:"kubeletVersion,omitempty"`
	Stage          string   `json:"stage,omitempty"`
	Ready          bool     `json:"ready"`
	CPUUsage       float64  `json:"cpuUsage"` // 0 to 1
	MemoryUsed     uint64   `json:"memoryUsedBytes"`
	MemoryTotal    uint64   `json:"memoryTotalBytes"`
	UptimeSeconds  int64    `json:"uptimeSeconds"`
	Error          string   `json:"error,omitempty"`
}

type NodeOverview struct {
	Node
	Hardware        Hardware    `json:"hardware"`
	UnmetConditions []Condition `json:"unmetConditions"`
}

type Hardware struct {
	Manufacturer string `json:"manufacturer"`
	ProductName  string `json:"productName"`
	CPUModel     string `json:"cpuModel"`
	CPUCores     int    `json:"cpuCores"`
}

type Condition struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

type Service struct {
	ID     string `json:"id"`
	State  string `json:"state"`
	Health string `json:"health"` // "healthy", "unhealthy" or "unknown"
}

type Network struct {
	Addresses []Address `json:"addresses"`
	Links     []Link    `json:"links"`
	Routes    []Route   `json:"routes"`
}

type Address struct {
	Interface string `json:"interface"`
	Address   string `json:"address"`
}

type Link struct {
	Name string `json:"name"`
	MAC  string `json:"mac"`
	MTU  int    `json:"mtu"`
	Up   bool   `json:"up"`
}

type Route struct {
	Destination string `json:"destination"`
	Gateway     string `json:"gateway"`
	Interface   string `json:"interface"`
	Metric      int    `json:"metric"`
}

type Disks struct {
	Disks  []Disk  `json:"disks"`
	Mounts []Mount `json:"mounts"`
}

type Disk struct {
	Device    string `json:"device"`
	Model     string `json:"model"`
	Type      string `json:"type"`
	SizeBytes uint64 `json:"sizeBytes"`
}

type Mount struct {
	Source         string `json:"source"`
	Target         string `json:"target"`
	Filesystem     string `json:"filesystem"`
	SizeBytes      uint64 `json:"sizeBytes"`
	AvailableBytes uint64 `json:"availableBytes"`
}

type Etcd struct {
	Members []EtcdMember `json:"members"`
	Alarms  []string     `json:"alarms"`
}

type EtcdMember struct {
	Hostname    string `json:"hostname"`
	ID          string `json:"id"`
	Leader      bool   `json:"leader"`
	Learner     bool   `json:"learner"`
	DBSizeBytes int64  `json:"dbSizeBytes"`
	Error       string `json:"error,omitempty"`
}
```

- [ ] **Step 3: Write the failing test, `internal/talos/fake/fake_test.go`**

```go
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
```

- [ ] **Step 4: Run the test to verify it fails**

Run: `go test ./internal/talos/...`
Expected: FAIL, build error `undefined: New`

- [ ] **Step 5: Create `internal/talos/fake/fake.go`**

```go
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
	{Hostname: "cp-1", Role: talos.RoleControlPlane, Addresses: []string{"10.5.0.2"}, TalosVersion: "v1.9.5", KubeletVersion: "v1.32.3", Stage: "running", Ready: true, CPUUsage: 0.21, MemoryUsed: 3 * gib, MemoryTotal: 8 * gib, UptimeSeconds: 1_209_600},
	{Hostname: "cp-2", Role: talos.RoleControlPlane, Addresses: []string{"10.5.0.3"}, TalosVersion: "v1.9.5", KubeletVersion: "v1.32.3", Stage: "running", Ready: true, CPUUsage: 0.18, MemoryUsed: 3 * gib, MemoryTotal: 8 * gib, UptimeSeconds: 1_209_540},
	{Hostname: "cp-3", Role: talos.RoleControlPlane, Addresses: []string{"10.5.0.4"}, TalosVersion: "v1.9.5", KubeletVersion: "v1.32.3", Stage: "running", Ready: true, CPUUsage: 0.25, MemoryUsed: 4 * gib, MemoryTotal: 8 * gib, UptimeSeconds: 1_209_480},
	{Hostname: "worker-1", Role: talos.RoleWorker, Addresses: []string{"10.5.0.5"}, TalosVersion: "v1.9.4", KubeletVersion: "v1.32.3", Stage: "running", Ready: true, CPUUsage: 0.62, MemoryUsed: 11 * gib, MemoryTotal: 16 * gib, UptimeSeconds: 2_592_000},
	{Hostname: "worker-2", Role: talos.RoleWorker, Addresses: []string{"10.5.0.6"}, Error: "rpc error: code = Unavailable desc = connection refused"},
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
	i := slices.IndexFunc(nodes, func(n talos.Node) bool { return n.Hostname == hostname })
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
			{Hostname: "cp-1", ID: "8e9e05c52164694d", Leader: true, DBSizeBytes: 24_576_000},
			{Hostname: "cp-2", ID: "91bc3c398fb3c146", DBSizeBytes: 24_571_904},
			{Hostname: "cp-3", ID: "fd422379fda50e48", DBSizeBytes: 24_580_096},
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
```

- [ ] **Step 6: Run the tests to verify they pass**

Run: `go test ./internal/talos/...`
Expected: `ok  	github.com/pagottoo/skopos/internal/talos/fake`

- [ ] **Step 7: Commit**

```bash
git add internal/talos
git commit -m "feat(talos): add Reader interface, domain types and fake reader"
```

---

### Task 3: JSON responses and error mapping

**Files:**
- Create: `internal/api/respond.go`
- Test: `internal/api/respond_test.go`

- [ ] **Step 1: Write the failing test, `internal/api/respond_test.go`**

```go
package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/pagottoo/skopos/internal/talos"
)

func TestWriteReaderErrorMapsErrorsToStatusAndCode(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"not found", fmt.Errorf("node %q: %w", "x", talos.ErrNotFound), http.StatusNotFound, "not_found"},
		{"timeout", fmt.Errorf("query: %w", context.DeadlineExceeded), http.StatusGatewayTimeout, "timeout"},
		{"anything else", errors.New("connection refused"), http.StatusBadGateway, "upstream_error"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			writeReaderError(rec, tc.err)

			if rec.Code != tc.status {
				t.Errorf("status = %d, want %d", rec.Code, tc.status)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}
			var body errorBody
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Error.Code != tc.code {
				t.Errorf("code = %q, want %q", body.Error.Code, tc.code)
			}
			if body.Error.Message != tc.err.Error() {
				t.Errorf("message = %q, want %q", body.Error.Message, tc.err.Error())
			}
		})
	}
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/api/...`
Expected: FAIL, build errors `undefined: writeReaderError` and `undefined: errorBody`

- [ ] **Step 3: Create `internal/api/respond.go`**

```go
// Package api serves the Skopos HTTP API and the embedded UI.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/pagottoo/skopos/internal/talos"
)

// errorBody is the single error envelope used by every API response.
type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("encode response", "err", err)
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorBody{Error: errorDetail{Code: code, Message: message}})
}

// writeReaderError maps an error from talos.Reader to an HTTP response.
func writeReaderError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, talos.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", err.Error())
	case errors.Is(err, context.DeadlineExceeded):
		writeError(w, http.StatusGatewayTimeout, "timeout", err.Error())
	default:
		writeError(w, http.StatusBadGateway, "upstream_error", err.Error())
	}
}
```

- [ ] **Step 4: Run the test to verify it passes**

Run: `go test ./internal/api/...`
Expected: `ok  	github.com/pagottoo/skopos/internal/api`

- [ ] **Step 5: Commit**

```bash
git add internal/api
git commit -m "feat(api): add JSON responses and reader error mapping"
```

---

### Task 4: Identity and permissions

**Files:**
- Create: `internal/api/auth.go`
- Test: `internal/api/auth_test.go`

- [ ] **Step 1: Write the failing test, `internal/api/auth_test.go`**

```go
package api

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func okHandler(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }

func serveWith(resolve Resolver, required Permission) *httptest.ResponseRecorder {
	h := identify(resolve, require(required, okHandler))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	return rec
}

func TestLocalIdentityCanRead(t *testing.T) {
	if rec := serveWith(LocalResolver, PermRead); rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestRouteRequiringMoreThanTheCallerHasIsForbidden(t *testing.T) {
	if rec := serveWith(LocalResolver, PermOperate); rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
}

func TestHigherLevelIncludesLowerOnes(t *testing.T) {
	admin := func(*http.Request) (Identity, error) { return Identity{Name: "root", Level: PermAdmin}, nil }
	if rec := serveWith(admin, PermOperate); rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestResolverErrorIsUnauthorized(t *testing.T) {
	failing := func(*http.Request) (Identity, error) { return Identity{}, errors.New("no credentials") }
	if rec := serveWith(failing, PermRead); rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestMissingIdentityIsForbidden(t *testing.T) {
	rec := httptest.NewRecorder()
	require(PermRead, okHandler)(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
}

func TestPermissionsListsEveryLevelHeld(t *testing.T) {
	got := Identity{Level: PermOperate}.Permissions()
	if want := []string{"read", "operate"}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/api/...`
Expected: FAIL, build errors including `undefined: identify` and `undefined: Resolver`

- [ ] **Step 3: Create `internal/api/auth.go`**

```go
package api

import (
	"context"
	"fmt"
	"net/http"
)

// Permission is an ordered access level. The levels mirror Talos roles:
// read = os:reader, operate = os:operator, admin = os:admin. A higher level
// includes the lower ones.
type Permission int

const (
	PermRead Permission = iota + 1
	PermOperate
	PermAdmin
)

func (p Permission) String() string {
	switch p {
	case PermRead:
		return "read"
	case PermOperate:
		return "operate"
	case PermAdmin:
		return "admin"
	}
	return "none"
}

// Identity is who is making a request and what they may do.
type Identity struct {
	Name  string
	Level Permission
}

// Permissions returns the name of every level the identity holds.
func (id Identity) Permissions() []string {
	out := []string{}
	for p := PermRead; p <= id.Level; p++ {
		out = append(out, p.String())
	}
	return out
}

// Resolver determines the identity behind a request. Login is added by
// providing another Resolver; handlers do not change.
type Resolver func(r *http.Request) (Identity, error)

// LocalResolver is used when Skopos runs on the user's own machine: whoever
// can reach the server already holds the talosconfig. It grants read only.
func LocalResolver(*http.Request) (Identity, error) {
	return Identity{Name: "local", Level: PermRead}, nil
}

type identityKey struct{}

// identify resolves the caller and stores the identity in the request context.
func identify(resolve Resolver, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, err := resolve(r)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "unauthenticated", err.Error())
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), identityKey{}, id)))
	})
}

// identityFrom returns the identity stored by identify, or the zero Identity,
// which holds no permission.
func identityFrom(ctx context.Context) Identity {
	id, _ := ctx.Value(identityKey{}).(Identity)
	return id
}

// require rejects callers whose level is below p.
func require(p Permission, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if identityFrom(r.Context()).Level < p {
			writeError(w, http.StatusForbidden, "forbidden",
				fmt.Sprintf("this action requires the %q permission", p))
			return
		}
		h(w, r)
	}
}
```

- [ ] **Step 4: Run the tests to verify they pass**

Run: `go test ./internal/api/...`
Expected: `ok  	github.com/pagottoo/skopos/internal/api`

- [ ] **Step 5: Commit**

```bash
git add internal/api
git commit -m "feat(api): add identity resolver and per-route permission check"
```

---

### Task 5: Host and Origin check

Blocks DNS rebinding: a malicious web page pointing its own domain at
`127.0.0.1` so the browser lets it read a local server. Such requests carry
the attacker's domain in `Host`, so rejecting unknown hosts stops them.

**Files:**
- Create: `internal/api/hostcheck.go`
- Test: `internal/api/hostcheck_test.go`

- [ ] **Step 1: Write the failing test, `internal/api/hostcheck_test.go`**

```go
package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAllowedHostsForLoopbackCoversAllLoopbackNames(t *testing.T) {
	got, err := AllowedHosts("127.0.0.1:8080", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range []string{"127.0.0.1:8080", "localhost:8080", "[::1]:8080"} {
		if !got[h] {
			t.Errorf("%q not allowed", h)
		}
	}
	if got["127.0.0.1:9090"] {
		t.Error("other port allowed")
	}
}

func TestAllowedHostsForWildcardOnlyAllowsExplicitHosts(t *testing.T) {
	got, err := AllowedHosts("0.0.0.0:8080", []string{"Skopos.Example.com", ""})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !got["skopos.example.com"] {
		t.Fatalf("got %v, want only skopos.example.com", got)
	}
}

func TestAllowedHostsForSpecificAddress(t *testing.T) {
	got, err := AllowedHosts("192.168.1.10:8080", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !got["192.168.1.10:8080"] {
		t.Fatalf("got %v, want only 192.168.1.10:8080", got)
	}
}

func TestAllowedHostsRejectsInvalidListenAddress(t *testing.T) {
	if _, err := AllowedHosts("no-port", nil); err == nil {
		t.Fatal("want error for address without port")
	}
}

func TestHostCheck(t *testing.T) {
	allowed := map[string]bool{"localhost:8080": true}
	cases := []struct {
		name   string
		host   string
		origin string
		status int
	}{
		{"allowed host", "localhost:8080", "", http.StatusOK},
		{"host is case-insensitive", "LOCALHOST:8080", "", http.StatusOK},
		{"allowed host and origin", "localhost:8080", "http://localhost:8080", http.StatusOK},
		{"rebinding host", "evil.example:8080", "", http.StatusForbidden},
		{"cross-site origin", "localhost:8080", "https://evil.example", http.StatusForbidden},
		{"unparseable origin", "localhost:8080", "://", http.StatusForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Host = tc.host
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			rec := httptest.NewRecorder()
			hostCheck(allowed, http.HandlerFunc(okHandler)).ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Errorf("status = %d, want %d", rec.Code, tc.status)
			}
		})
	}
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/api/...`
Expected: FAIL, build errors `undefined: AllowedHosts` and `undefined: hostCheck`

- [ ] **Step 3: Create `internal/api/hostcheck.go`**

```go
package api

import (
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
)

// AllowedHosts returns the Host header values the server accepts when
// listening on the given address, plus any extra ones.
//
// A loopback address allows every loopback name on that port. A wildcard
// address (":8080", "0.0.0.0:8080") allows nothing by itself, because the
// public name cannot be inferred: it must be passed in extra. Note that
// browsers omit the port from Host for ports 80 and 443, so a server on those
// ports needs the bare hostname in extra.
func AllowedHosts(listen string, extra []string) (map[string]bool, error) {
	host, port, err := net.SplitHostPort(listen)
	if err != nil {
		return nil, fmt.Errorf("listen address %q: %w", listen, err)
	}
	allowed := map[string]bool{}
	for _, h := range extra {
		if h = strings.ToLower(strings.TrimSpace(h)); h != "" {
			allowed[h] = true
		}
	}
	switch host {
	case "127.0.0.1", "::1", "localhost":
		for _, name := range []string{"127.0.0.1", "localhost", "[::1]"} {
			allowed[name+":"+port] = true
		}
	case "", "0.0.0.0", "::":
		// Wildcard: only the explicit hosts are allowed.
	default:
		allowed[strings.ToLower(net.JoinHostPort(host, port))] = true
	}
	return allowed, nil
}

// hostCheck rejects requests whose Host header, or Origin header when present,
// is not one of the allowed hosts.
func hostCheck(allowed map[string]bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := strings.ToLower(r.Host)
		ok := allowed[host]
		if origin := r.Header.Get("Origin"); ok && origin != "" {
			u, err := url.Parse(origin)
			ok = err == nil && allowed[strings.ToLower(u.Host)]
		}
		if !ok {
			slog.Warn("rejected request", "host", r.Host, "origin", r.Header.Get("Origin"), "path", r.URL.Path)
			writeError(w, http.StatusForbidden, "forbidden_host",
				"request host or origin is not allowed; see the --allowed-hosts flag")
			return
		}
		next.ServeHTTP(w, r)
	})
}
```

- [ ] **Step 4: Run the tests to verify they pass**

Run: `go test ./internal/api/...`
Expected: `ok  	github.com/pagottoo/skopos/internal/api`

- [ ] **Step 5: Commit**

```bash
git add internal/api
git commit -m "feat(api): reject requests with unexpected Host or Origin"
```

---

### Task 6: Request log

**Files:**
- Create: `internal/api/logging.go`
- Test: `internal/api/logging_test.go`

- [ ] **Step 1: Write the failing test, `internal/api/logging_test.go`**

```go
package api

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestLogIncludesStatusPathAndIdentity(t *testing.T) {
	var buf bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	defer slog.SetDefault(previous)

	notFound := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	h := identify(LocalResolver, logRequests(notFound))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/v1/nope", nil))

	line := buf.String()
	for _, want := range []string{"method=GET", "path=/api/v1/nope", "status=404", "identity=local"} {
		if !strings.Contains(line, want) {
			t.Errorf("log line %q does not contain %q", line, want)
		}
	}
}

func TestStatusRecorderUnwrapsForFlushing(t *testing.T) {
	inner := httptest.NewRecorder()
	rec := &statusRecorder{ResponseWriter: inner, status: http.StatusOK}
	if err := http.NewResponseController(rec).Flush(); err != nil {
		t.Fatalf("flush through recorder: %v", err)
	}
	if !inner.Flushed {
		t.Fatal("underlying writer was not flushed")
	}
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/api/...`
Expected: FAIL, build errors `undefined: logRequests` and `undefined: statusRecorder`

- [ ] **Step 3: Create `internal/api/logging.go`**

```go
package api

import (
	"log/slog"
	"net/http"
	"time"
)

// statusRecorder remembers the response status for the request log.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// Unwrap lets http.ResponseController reach the underlying writer, which the
// SSE handlers need in order to flush.
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// logRequests logs every request with the caller's identity. It must run
// inside identify. When write actions exist, this log is the audit trail.
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		slog.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration", time.Since(start),
			"identity", identityFrom(r.Context()).Name,
		)
	})
}
```

- [ ] **Step 4: Run the tests to verify they pass**

Run: `go test ./internal/api/...`
Expected: `ok  	github.com/pagottoo/skopos/internal/api`

- [ ] **Step 5: Commit**

```bash
git add internal/api
git commit -m "feat(api): log requests with identity"
```

---

### Task 7: Embedded UI with index.html fallback

The React app (plan 3) uses client-side routing, so a URL such as
`/nodes/cp-1` has no file behind it and must return `index.html`.

**Files:**
- Create: `internal/api/spa.go`, `web/embed.go`, `web/dist/index.html`
- Test: `internal/api/spa_test.go`

- [ ] **Step 1: Write the failing test, `internal/api/spa_test.go`**

```go
package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestSPA(t *testing.T) {
	ui := fstest.MapFS{
		"index.html":    {Data: []byte("<html>app</html>")},
		"assets/app.js": {Data: []byte("console.log('app')")},
	}
	cases := []struct {
		name string
		path string
		want string
	}{
		{"root serves index", "/", "<html>app</html>"},
		{"existing file is served", "/assets/app.js", "console.log('app')"},
		{"client-side route falls back to index", "/nodes/cp-1", "<html>app</html>"},
		{"directory falls back to index", "/assets", "<html>app</html>"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			spa(ui).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			if got := strings.TrimSpace(rec.Body.String()); got != tc.want {
				t.Errorf("body = %q, want %q", got, tc.want)
			}
		})
	}
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/api/...`
Expected: FAIL, build error `undefined: spa`

- [ ] **Step 3: Create `internal/api/spa.go`**

```go
package api

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// spa serves the embedded UI. Any path that is not an existing file returns
// index.html, so client-side routes survive a page reload.
func spa(ui fs.FS) http.Handler {
	files := http.FileServerFS(ui)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name != "" {
			if info, err := fs.Stat(ui, name); err != nil || info.IsDir() {
				r = r.Clone(r.Context())
				r.URL.Path = "/"
			}
		}
		files.ServeHTTP(w, r)
	})
}
```

- [ ] **Step 4: Run the tests to verify they pass**

Run: `go test ./internal/api/...`
Expected: `ok  	github.com/pagottoo/skopos/internal/api`

- [ ] **Step 5: Create `web/dist/index.html`** (placeholder until plan 3 replaces it with the Vite build)

```html
<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>Skopos</title>
  </head>
  <body>
    <h1>Skopos</h1>
    <p>The web UI is not built yet. The API is available under <a href="/api/v1/session">/api/v1</a>.</p>
  </body>
</html>
```

- [ ] **Step 6: Create `web/embed.go`**

```go
// Package web embeds the built frontend.
package web

import "embed"

// Dist holds the frontend build output under the "dist" directory.
//
//go:embed all:dist
var Dist embed.FS
```

- [ ] **Step 7: Verify the package builds**

Run: `go build ./web/`
Expected: no output

- [ ] **Step 8: Commit**

```bash
git add internal/api web
git commit -m "feat(api): serve embedded UI with index.html fallback"
```

---

### Task 8: Server, route table, session and contexts endpoints

**Files:**
- Create: `internal/api/server.go`, `internal/api/session.go`, `internal/api/contexts.go`
- Test: `internal/api/server_test.go`

- [ ] **Step 1: Write the failing test, `internal/api/server_test.go`**

The helpers at the top are used by the tests in later tasks too.
`httptest.NewRequest` sets `Host` to `example.com`, so that is the allowed host.

```go
package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"testing/fstest"
	"time"

	"github.com/pagottoo/skopos/internal/talos"
	"github.com/pagottoo/skopos/internal/talos/fake"
)

func newTestHandler(r talos.Reader) http.Handler {
	return New(Config{
		Reader:       r,
		Resolver:     LocalResolver,
		AllowedHosts: map[string]bool{"example.com": true},
		UI:           fstest.MapFS{"index.html": {Data: []byte("<html>app</html>")}},
		Timeout:      time.Second,
	})
}

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
	return v
}

func wantError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d (body %q)", rec.Code, status, rec.Body.String())
	}
	if got := decode[errorBody](t, rec).Error.Code; got != code {
		t.Fatalf("error code = %q, want %q", got, code)
	}
}

// Guards the rule that no route is registered without a permission.
func TestEveryRouteDeclaresAPermission(t *testing.T) {
	routes := (&Server{}).routes()
	if len(routes) == 0 {
		t.Fatal("no routes registered")
	}
	for _, rt := range routes {
		if rt.perm < PermRead {
			t.Errorf("route %q declares no permission", rt.pattern)
		}
	}
}

func TestSession(t *testing.T) {
	rec := get(t, newTestHandler(fake.New()), "/api/v1/session")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	got := decode[sessionResponse](t, rec)
	if got.Name != "local" || !slices.Equal(got.Permissions, []string{"read"}) {
		t.Fatalf("got %+v, want local with [read]", got)
	}
}

func TestContexts(t *testing.T) {
	rec := get(t, newTestHandler(fake.New()), "/api/v1/contexts")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	got := decode[talos.ContextList](t, rec)
	if got.Default != "demo" || !slices.Equal(got.Names, []string{"demo"}) {
		t.Fatalf("got %+v", got)
	}
}

func TestUnknownAPIRouteIsJSON404NotTheUI(t *testing.T) {
	wantError(t, get(t, newTestHandler(fake.New()), "/api/v1/nope"), http.StatusNotFound, "not_found")
}

func TestNonAPIPathServesTheUI(t *testing.T) {
	rec := get(t, newTestHandler(fake.New()), "/nodes/cp-1")
	if rec.Code != http.StatusOK || rec.Body.String() != "<html>app</html>" {
		t.Fatalf("status = %d body = %q, want the UI", rec.Code, rec.Body.String())
	}
}

func TestServerRejectsUnknownHost(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/session", nil)
	req.Host = "evil.example"
	rec := httptest.NewRecorder()
	newTestHandler(fake.New()).ServeHTTP(rec, req)
	wantError(t, rec, http.StatusForbidden, "forbidden_host")
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/api/...`
Expected: FAIL, build errors including `undefined: New`, `undefined: Config`, `undefined: Server`

- [ ] **Step 3: Create `internal/api/session.go`**

```go
package api

import "net/http"

type sessionResponse struct {
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
}

// session tells the UI who the caller is and what they may do, so it can hide
// what is not permitted. The backend check in require is the real enforcement.
func (s *Server) session(w http.ResponseWriter, r *http.Request) {
	id := identityFrom(r.Context())
	writeJSON(w, http.StatusOK, sessionResponse{Name: id.Name, Permissions: id.Permissions()})
}
```

- [ ] **Step 4: Create `internal/api/contexts.go`**

```go
package api

import "net/http"

func (s *Server) contexts(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.reader.Contexts())
}
```

- [ ] **Step 5: Create `internal/api/server.go`**

```go
package api

import (
	"io/fs"
	"net/http"
	"time"

	"github.com/pagottoo/skopos/internal/talos"
)

type Config struct {
	Reader       talos.Reader
	Resolver     Resolver
	AllowedHosts map[string]bool
	UI           fs.FS         // built frontend; nil serves no UI
	Timeout      time.Duration // limit for each non-streaming query
}

type Server struct {
	reader  talos.Reader
	timeout time.Duration
}

type route struct {
	pattern string
	perm    Permission
	handler http.HandlerFunc
}

// routes is the complete API. Every route must declare the permission it
// requires; TestEveryRouteDeclaresAPermission enforces this.
func (s *Server) routes() []route {
	return []route{
		{"GET /api/v1/session", PermRead, s.session},
		{"GET /api/v1/contexts", PermRead, s.contexts},
	}
}

// New returns the HTTP handler for the API and the UI.
//
// Middleware order, outermost first: host check, identity, request log.
func New(cfg Config) http.Handler {
	s := &Server{reader: cfg.Reader, timeout: cfg.Timeout}

	mux := http.NewServeMux()
	for _, rt := range s.routes() {
		mux.HandleFunc(rt.pattern, require(rt.perm, rt.handler))
	}
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "no such API route")
	})
	if cfg.UI != nil {
		mux.Handle("/", spa(cfg.UI))
	}

	return hostCheck(cfg.AllowedHosts, identify(cfg.Resolver, logRequests(mux)))
}
```

- [ ] **Step 6: Run the tests to verify they pass**

Run: `go test ./internal/api/...`
Expected: `ok  	github.com/pagottoo/skopos/internal/api`

- [ ] **Step 7: Commit**

```bash
git add internal/api
git commit -m "feat(api): add server, route table, session and contexts endpoints"
```

---

### Task 9: Cluster and etcd endpoints

**Files:**
- Create: `internal/api/query.go`, `internal/api/cluster.go`, `internal/api/etcd.go`
- Modify: `internal/api/server.go` (the `routes` method)
- Test: `internal/api/cluster_test.go`

- [ ] **Step 1: Write the failing test, `internal/api/cluster_test.go`**

```go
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
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/api/...`
Expected: FAIL. `TestClusterReturnsPartialResultsWithPerNodeError` reports `status = 404, want 200` (the routes do not exist yet)

- [ ] **Step 3: Create `internal/api/query.go`**

```go
package api

import (
	"context"
	"net/http"
)

// query runs a non-streaming Reader call under the server timeout and writes
// either its result as JSON or the mapped error.
func query[T any](s *Server, w http.ResponseWriter, r *http.Request, run func(ctx context.Context) (T, error)) {
	ctx, cancel := context.WithTimeout(r.Context(), s.timeout)
	defer cancel()

	v, err := run(ctx)
	if err != nil {
		writeReaderError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}
```

- [ ] **Step 4: Create `internal/api/cluster.go`**

```go
package api

import (
	"context"
	"net/http"

	"github.com/pagottoo/skopos/internal/talos"
)

func (s *Server) cluster(w http.ResponseWriter, r *http.Request) {
	query(s, w, r, func(ctx context.Context) (talos.Cluster, error) {
		return s.reader.Cluster(ctx, r.PathValue("ctx"))
	})
}
```

- [ ] **Step 5: Create `internal/api/etcd.go`**

```go
package api

import (
	"context"
	"net/http"

	"github.com/pagottoo/skopos/internal/talos"
)

func (s *Server) etcd(w http.ResponseWriter, r *http.Request) {
	query(s, w, r, func(ctx context.Context) (talos.Etcd, error) {
		return s.reader.Etcd(ctx, r.PathValue("ctx"))
	})
}
```

- [ ] **Step 6: Register the routes.** In `internal/api/server.go`, replace the `routes` method with:

```go
func (s *Server) routes() []route {
	return []route{
		{"GET /api/v1/session", PermRead, s.session},
		{"GET /api/v1/contexts", PermRead, s.contexts},
		{"GET /api/v1/contexts/{ctx}/cluster", PermRead, s.cluster},
		{"GET /api/v1/contexts/{ctx}/etcd", PermRead, s.etcd},
	}
}
```

- [ ] **Step 7: Run the tests to verify they pass**

Run: `go test ./internal/api/...`
Expected: `ok  	github.com/pagottoo/skopos/internal/api`

- [ ] **Step 8: Commit**

```bash
git add internal/api
git commit -m "feat(api): add cluster and etcd endpoints"
```

---

### Task 10: Node endpoints

**Files:**
- Create: `internal/api/node.go`, `internal/api/services.go`, `internal/api/network.go`, `internal/api/disks.go`
- Modify: `internal/api/server.go` (the `routes` method)
- Test: `internal/api/node_test.go`

- [ ] **Step 1: Write the failing test, `internal/api/node_test.go`**

```go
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
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/api/...`
Expected: FAIL. `TestNodeOverview` reports `status = 404, want 200`

- [ ] **Step 3: Create `internal/api/node.go`**

```go
package api

import (
	"context"
	"net/http"

	"github.com/pagottoo/skopos/internal/talos"
)

func (s *Server) node(w http.ResponseWriter, r *http.Request) {
	query(s, w, r, func(ctx context.Context) (talos.NodeOverview, error) {
		return s.reader.Node(ctx, r.PathValue("ctx"), r.PathValue("node"))
	})
}
```

- [ ] **Step 4: Create `internal/api/services.go`**

```go
package api

import (
	"context"
	"net/http"

	"github.com/pagottoo/skopos/internal/talos"
)

func (s *Server) services(w http.ResponseWriter, r *http.Request) {
	query(s, w, r, func(ctx context.Context) ([]talos.Service, error) {
		return s.reader.Services(ctx, r.PathValue("ctx"), r.PathValue("node"))
	})
}
```

- [ ] **Step 5: Create `internal/api/network.go`**

```go
package api

import (
	"context"
	"net/http"

	"github.com/pagottoo/skopos/internal/talos"
)

func (s *Server) network(w http.ResponseWriter, r *http.Request) {
	query(s, w, r, func(ctx context.Context) (talos.Network, error) {
		return s.reader.Network(ctx, r.PathValue("ctx"), r.PathValue("node"))
	})
}
```

- [ ] **Step 6: Create `internal/api/disks.go`**

```go
package api

import (
	"context"
	"net/http"

	"github.com/pagottoo/skopos/internal/talos"
)

func (s *Server) disks(w http.ResponseWriter, r *http.Request) {
	query(s, w, r, func(ctx context.Context) (talos.Disks, error) {
		return s.reader.Disks(ctx, r.PathValue("ctx"), r.PathValue("node"))
	})
}
```

- [ ] **Step 7: Register the routes.** In `internal/api/server.go`, replace the `routes` method with:

```go
func (s *Server) routes() []route {
	return []route{
		{"GET /api/v1/session", PermRead, s.session},
		{"GET /api/v1/contexts", PermRead, s.contexts},
		{"GET /api/v1/contexts/{ctx}/cluster", PermRead, s.cluster},
		{"GET /api/v1/contexts/{ctx}/etcd", PermRead, s.etcd},
		{"GET /api/v1/contexts/{ctx}/nodes/{node}", PermRead, s.node},
		{"GET /api/v1/contexts/{ctx}/nodes/{node}/services", PermRead, s.services},
		{"GET /api/v1/contexts/{ctx}/nodes/{node}/network", PermRead, s.network},
		{"GET /api/v1/contexts/{ctx}/nodes/{node}/disks", PermRead, s.disks},
	}
}
```

- [ ] **Step 8: Run the tests to verify they pass**

Run: `go test ./internal/api/...`
Expected: `ok  	github.com/pagottoo/skopos/internal/api`

- [ ] **Step 9: Commit**

```bash
git add internal/api
git commit -m "feat(api): add node overview, services, network and disks endpoints"
```

---

### Task 11: Log and dmesg streams (SSE)

Server-Sent Events: the response stays open and each line is sent as
`data: <line>\n\n`. The browser's `EventSource` reconnects by itself when the
connection drops, which satisfies the spec's reconnection requirement.

**Files:**
- Create: `internal/api/stream.go`, `internal/api/logs.go`, `internal/api/dmesg.go`
- Modify: `internal/api/server.go` (the `routes` method)
- Test: `internal/api/stream_test.go`

- [ ] **Step 1: Write the failing test, `internal/api/stream_test.go`**

The fake emits three lines immediately and then one per second. The request
context is cancelled after 200 ms, which must end the handler.

```go
package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pagottoo/skopos/internal/talos/fake"
)

func getStream(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	rec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		req := httptest.NewRequest(http.MethodGet, path, nil).WithContext(ctx)
		newTestHandler(fake.New()).ServeHTTP(rec, req)
	}()

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("stream handler did not return after the request was cancelled")
	}
	return rec
}

func TestLogsStream(t *testing.T) {
	rec := getStream(t, "/api/v1/contexts/demo/nodes/cp-1/logs/kubelet")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/event-stream" {
		t.Errorf("Content-Type = %q, want text/event-stream", ct)
	}
	body := rec.Body.String()
	if got := strings.Count(body, "data: "); got != 3 {
		t.Errorf("got %d events, want 3; body %q", got, body)
	}
	if !strings.HasPrefix(body, "data: kubelet: service starting\n\n") {
		t.Errorf("unexpected first event; body %q", body)
	}
	if !rec.Flushed {
		t.Error("events were not flushed")
	}
}

func TestDmesgStream(t *testing.T) {
	rec := getStream(t, "/api/v1/contexts/demo/nodes/cp-1/dmesg")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := strings.Count(rec.Body.String(), "data: "); got != 3 {
		t.Errorf("got %d events, want 3", got)
	}
}

func TestStreamErrorsBeforeOpeningAreJSON(t *testing.T) {
	h := newTestHandler(fake.New())
	wantError(t, get(t, h, "/api/v1/contexts/demo/nodes/cp-1/logs/nope"), http.StatusNotFound, "not_found")
	wantError(t, get(t, h, "/api/v1/contexts/demo/nodes/nope/dmesg"), http.StatusNotFound, "not_found")
	wantError(t, get(t, h, "/api/v1/contexts/demo/nodes/worker-2/dmesg"), http.StatusBadGateway, "upstream_error")
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/api/...`
Expected: FAIL. `TestLogsStream` reports `status = 404, want 200`

- [ ] **Step 3: Create `internal/api/stream.go`**

```go
package api

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
)

// streamLines sends each line read from the source as one Server-Sent Event,
// until the source ends or the client disconnects.
//
// open must use the request context, so that a client disconnect closes the
// source. If open fails, nothing has been sent yet and the error is returned
// as normal JSON. After that, a read error is reported as an "error" event,
// because the status code has already gone out.
func streamLines(w http.ResponseWriter, open func() (io.ReadCloser, error)) {
	src, err := open()
	if err != nil {
		writeReaderError(w, err)
		return
	}
	defer src.Close()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	flusher := http.NewResponseController(w)
	_ = flusher.Flush()

	lines := bufio.NewScanner(src)
	lines.Buffer(make([]byte, 64<<10), 1<<20) // allow log lines up to 1 MiB
	for lines.Scan() {
		if _, err := fmt.Fprintf(w, "data: %s\n\n", lines.Text()); err != nil {
			return
		}
		if err := flusher.Flush(); err != nil {
			return
		}
	}
	if err := lines.Err(); err != nil {
		fmt.Fprintf(w, "event: error\ndata: %s\n\n", err)
		_ = flusher.Flush()
	}
}
```

- [ ] **Step 4: Create `internal/api/logs.go`**

```go
package api

import (
	"io"
	"net/http"
)

func (s *Server) logs(w http.ResponseWriter, r *http.Request) {
	streamLines(w, func() (io.ReadCloser, error) {
		return s.reader.Logs(r.Context(), r.PathValue("ctx"), r.PathValue("node"), r.PathValue("service"))
	})
}
```

- [ ] **Step 5: Create `internal/api/dmesg.go`**

```go
package api

import (
	"io"
	"net/http"
)

func (s *Server) dmesg(w http.ResponseWriter, r *http.Request) {
	streamLines(w, func() (io.ReadCloser, error) {
		return s.reader.Dmesg(r.Context(), r.PathValue("ctx"), r.PathValue("node"))
	})
}
```

- [ ] **Step 6: Register the routes.** In `internal/api/server.go`, replace the `routes` method with:

```go
func (s *Server) routes() []route {
	return []route{
		{"GET /api/v1/session", PermRead, s.session},
		{"GET /api/v1/contexts", PermRead, s.contexts},
		{"GET /api/v1/contexts/{ctx}/cluster", PermRead, s.cluster},
		{"GET /api/v1/contexts/{ctx}/etcd", PermRead, s.etcd},
		{"GET /api/v1/contexts/{ctx}/nodes/{node}", PermRead, s.node},
		{"GET /api/v1/contexts/{ctx}/nodes/{node}/services", PermRead, s.services},
		{"GET /api/v1/contexts/{ctx}/nodes/{node}/network", PermRead, s.network},
		{"GET /api/v1/contexts/{ctx}/nodes/{node}/disks", PermRead, s.disks},
		{"GET /api/v1/contexts/{ctx}/nodes/{node}/logs/{service}", PermRead, s.logs},
		{"GET /api/v1/contexts/{ctx}/nodes/{node}/dmesg", PermRead, s.dmesg},
	}
}
```

- [ ] **Step 7: Run the tests to verify they pass, with the race detector**

Run: `go test -race ./...`
Expected: `ok` for `internal/api` and `internal/talos/fake`, no `DATA RACE` report

- [ ] **Step 8: Commit**

```bash
git add internal/api
git commit -m "feat(api): stream service logs and dmesg over SSE"
```

---

### Task 12: The `skopos` command

**Files:**
- Create: `cmd/skopos/main.go`

- [ ] **Step 1: Create `cmd/skopos/main.go`**

```go
// Command skopos is a web console for Talos Linux.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/pagottoo/skopos/internal/api"
	"github.com/pagottoo/skopos/internal/talos/fake"
	"github.com/pagottoo/skopos/web"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "skopos:", err)
		os.Exit(1)
	}
}

func run() error {
	listen := flag.String("listen", "127.0.0.1:8080", "address to listen on")
	allowedHosts := flag.String("allowed-hosts", "",
		"comma-separated Host values to accept in addition to the listen address, e.g. skopos.example.com")
	demo := flag.Bool("demo", false, "serve built-in demo data instead of a real cluster")
	flag.Parse()

	if !*demo {
		return errors.New("connecting to a real cluster is not available in this build yet; run with --demo")
	}

	hosts, err := api.AllowedHosts(*listen, strings.Split(*allowedHosts, ","))
	if err != nil {
		return err
	}
	ui, err := fs.Sub(web.Dist, "dist")
	if err != nil {
		return err
	}

	handler := api.New(api.Config{
		Reader:       fake.New(),
		Resolver:     api.LocalResolver,
		AllowedHosts: hosts,
		UI:           ui,
		Timeout:      10 * time.Second,
	})

	// Cancelling ctx ends open log streams, so shutdown is not held up by them.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := &http.Server{
		Addr:              *listen,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	slog.Info("skopos listening", "url", "http://"+*listen, "demo", *demo)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
```

- [ ] **Step 2: Format, vet and test everything**

Run: `gofmt -w . && make lint && go test -race ./...`
Expected: no output from `make lint`; `ok` for `internal/api` and `internal/talos/fake`

- [ ] **Step 3: Build**

Run: `make build && ls bin/skopos`
Expected: `bin/skopos`

- [ ] **Step 4: Verify the binary refuses to run without `--demo`**

Run: `./bin/skopos; echo "exit=$?"`
Expected: `skopos: connecting to a real cluster is not available in this build yet; run with --demo` then `exit=1`

- [ ] **Step 5: Smoke-test the running server**

Run:

```bash
./bin/skopos --demo --listen 127.0.0.1:18080 &
sleep 1
curl -s http://127.0.0.1:18080/api/v1/session; echo
curl -s http://127.0.0.1:18080/api/v1/contexts/demo/cluster | head -c 200; echo
curl -s -o /dev/null -w "ui=%{http_code}\n" http://127.0.0.1:18080/
curl -s -o /dev/null -w "rebinding=%{http_code}\n" -H "Host: evil.example" http://127.0.0.1:18080/api/v1/session
curl -sN --max-time 2 http://127.0.0.1:18080/api/v1/contexts/demo/nodes/cp-1/logs/kubelet
kill %1
```

Expected, in order:
- `{"name":"local","permissions":["read"]}`
- JSON starting with `{"name":"demo-cluster","nodes":[{"hostname":"cp-1"`
- `ui=200`
- `rebinding=403`
- at least three lines starting with `data: kubelet:`, then curl exits after 2 seconds

- [ ] **Step 6: Commit**

```bash
git add cmd
git commit -m "feat: add skopos command with demo mode"
```

---

## Done when

- `make lint`, `go test -race ./...` and `make build` all succeed.
- `./bin/skopos --demo` passes the smoke test in Task 12, Step 5.
- `go.mod` has no `require` lines.

## Spec items intentionally left to later plans

| Spec item | Plan |
|---|---|
| Reading `talosconfig`, node discovery, real Talos queries, per-node timeouts, `--talosconfig` and `--context` flags | 2 |
| Integration test against `talosctl cluster create` | 2 |
| React UI, screens, context switcher, opening the browser on start, `make dev` with hot reload | 3 |
| GoReleaser, Homebrew, Docker image, CI, README, CONTRIBUTING.md, AGENTS.md, SECURITY.md, templates | 4 |

## Changes made after the code review

The branch was reviewed after Task 12. These fixes were applied on top of the
task code above, so the files differ from the listings in this plan:

- `internal/api/stream.go`: every SSE event's data is a JSON string (a raw
  carriage return in a log line could forge events); an overlong line is sent
  in pieces of at most 64 KiB instead of ending the stream; read errors are
  sent as `stream-error`, not `error`.
- `internal/api/auth.go`: `require` rejects everyone when a route declares no
  permission. `TestEveryAPIPathIsDeniedWithoutPermission` checks every path
  through the real handler.
- `internal/api/respond.go`: JSON responses carry
  `X-Content-Type-Options: nosniff`.
- `cmd/skopos/main.go`: binds before logging, waits for `Shutdown` to finish,
  sets `IdleTimeout`.
- `Makefile`: `make test` runs with `-race`.

## Carry-over for plan 2 (real Talos reader)

Open points from the review that must be settled when plan 2 is written:

- **Stable node identifier.** `{node}` is the hostname today, but a node that
  cannot be queried may have no hostname (discovery disabled, nodes known only
  by address). Add a field that is always set and use it in the path.
- **Timeout when opening a stream.** JSON queries run under `Config.Timeout`;
  `Logs` and `Dmesg` get the bare request context. The real reader must bound
  the validate-and-dial phase itself, or a hung node hangs the request.
- **Log replay on reconnect.** `Logs` has no tail or since parameter, so every
  `EventSource` reconnect replays from the start.
- **Reader lifecycle.** `Contexts()` has no error return and there is no
  `Close` for gRPC connections.
- **Timeout ordering.** The per-node timeout must stay below the handler
  timeout (10 s), or `Cluster` returns 504 instead of partial results.
- **Path values arrive decoded.** `cp-1%2Fservices` reaches the reader as node
  `cp-1/services`; the real reader must validate names before use.
- **`context.Canceled` maps to 502** `upstream_error`; client disconnects will
  look like upstream failures in the log.
- **Non-loopback listen with `LocalResolver`.** Anyone who can reach the port
  gets the local identity. Harmless with demo data; with a real cluster, warn
  or refuse until login exists.
- **Request log placement.** The log runs inside `identify`, so a 401 and a
  host rejection are not logged in the common format. Fix before the log is
  relied on as an audit trail.
- Smaller: `/services` returns a bare JSON array while other endpoints return
  objects; `spa` returns `index.html` for a missing asset and would list the
  directory if `index.html` were absent; `api.New` does not validate `Config`.
