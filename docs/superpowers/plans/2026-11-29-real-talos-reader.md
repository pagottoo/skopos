# Skopos Real Talos Reader Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `skopos` (without `--demo`) reads a real cluster through the user's `talosconfig`, and every screen built so far works against it.

**Architecture:** A new package, `internal/talos/live`, implements the existing `talos.Reader` interface with the official Talos Go client. One gRPC client per talosconfig context, created on first use and shared; the node is chosen per call. Fleet-wide queries fan out to nodes in parallel, each under its own timeout, so one dead node costs one error and not the whole response. Everything that turns API data into Skopos types is a pure function with unit tests; the API glue is verified by an integration test against a real Docker-based Talos cluster.

**Tech Stack:** Go 1.26.5 (required by the client module), `github.com/siderolabs/talos/pkg/machinery` v1.14.7, `github.com/cosi-project/runtime`, gRPC.

**Spec:** `docs/superpowers/specs/2026-11-28-skopos-design.md`

**API reference for this plan (read before Tasks 4 to 8):**

- `docs/superpowers/research/2026-11-29-talos-client-api.md`: every API call, resource type and field this plan uses, each marked with how it was verified.
- `docs/superpowers/research/talos-client-probe.go.txt`: a program that compiles against the module and uses each of those APIs. Its functions (`s2OpenReadOnly`, `s4Members`, `s5Versions`, …) are the pattern to follow. It was never run.

Where this plan and the reference disagree about a name or signature, the reference wins: it was compiled. Where the reference marks something UNVERIFIED, the integration test in Task 9 is what settles it.

**Conventions for every task**

- Commands run from the repository root. Work on a branch named `real-talos-reader`.
- Commit messages are exactly as given. Do not add co-author trailers or any tool attribution.
- Never read or return the machine config, and never use a resource the reference lists as sensitive (`config.MachineConfig`, `k8s.KubeletSpec`, `secrets.*`, …). Skopos must work with an `os:reader` credential.
- `internal/talos/live` must never write to disk. In particular it must not call `clientconfig.Open`, `client.WithConfigFromFile` or `client.WithDefaultConfig`, which create a missing talosconfig.
- Slices in returned values are never nil (they must encode as `[]`).
- Do not use the deprecated `client.WithNodes` or `client.FilterMessages`; target one node per call with `client.WithNode`.

---

## Design decisions

These settle the points earlier reviews left open for this plan.

| Point | Decision |
|---|---|
| Stable node identifier | `Node` gains an `ID`. For a real cluster it is the address Skopos uses to reach the node (the first address of the cluster member, or the string from the talosconfig when discovery is off). The `{node}` path parameter is this ID. The hostname is display only. |
| Unknown names | Context, node ID and service are checked against the talosconfig, the discovered node list and the node's service list before any other call. Unknown ones return `talos.ErrNotFound`. |
| Timeouts | Each node is queried under a 5-second timeout, below the HTTP handler's 10 seconds, so `Cluster` returns partial results instead of a 504. |
| CPU usage | The API gives cumulative counters. The reader remembers the previous sample per node and reports the ratio between the two. With no previous sample it takes a second one 250 ms later. |
| Kubelet version | From `k8s.KubeletStatus` (Talos 1.14 and newer). On older clusters, from the image of the `kubelet` container. If neither answers, the field is empty; it is not an error. |
| Opening a stream | Validation (a service list or version call under the node timeout) proves the node answers before the stream is opened. The returned reader's `Close` cancels the RPC. |
| Log replay | Service logs start from the last 500 lines and then follow, so a reconnect does not replay the whole history. Dmesg has no such option in the API and replays its buffer. |
| Reader lifecycle | The talosconfig is read once at start. A missing, unreadable, invalid or empty file is a startup error with the path in the message. The reader has `Close`, called on shutdown. |
| Client cancellation | A request cancelled by the client maps to status 499, not 502, so disconnects do not look like upstream failures. |
| Remote access | With a real cluster, Skopos refuses to listen on a non-loopback address: there is no login yet, so anyone reaching the port could read the cluster. Demo mode is unaffected. |

---

## File map

| File | Responsibility |
|---|---|
| `internal/talos/types.go`, `talos.go` | `Node.ID`, `EtcdMember.NodeID`; the `node` parameter is documented as an ID |
| `internal/talos/fake/fake.go` | Fixtures carry IDs |
| `internal/api/respond.go`, `hostcheck.go` | 499 for cancelled requests; `IsLoopback` |
| `web/src/api/types.ts`, `features/fleet/*`, `features/etcd/EtcdPage.tsx` | Link and key by node ID |
| `internal/talos/live/config.go` (+ test) | Resolve and load the talosconfig without writing |
| `internal/talos/live/convert.go` (+ test) | Pure conversions from API values to Skopos values |
| `internal/talos/live/live.go` | `Reader`, `New`, `Close`, `Contexts`, per-context client cache |
| `internal/talos/live/discover.go` | Node discovery with a short cache; node lookup by ID |
| `internal/talos/live/node.go` | `Cluster`, `Node`: per-node summary, fan-out |
| `internal/talos/live/detail.go` | `Services`, `Network`, `Disks` |
| `internal/talos/live/etcd.go` | `Etcd` |
| `internal/talos/live/stream.go` | `Logs`, `Dmesg` |
| `internal/talos/live/integration_test.go` | Tests against a real cluster (build tag `integration`) |
| `hack/integration.sh`, `Makefile` | Create a Docker cluster, run the integration tests, destroy it |
| `cmd/skopos/main.go`, `README.md` | `--talosconfig`, `--context`; real cluster by default |

---

### Task 1: Node IDs and cancelled requests

**Files:**
- Modify: `internal/talos/types.go`, `internal/talos/talos.go`, `internal/talos/fake/fake.go`, `internal/api/respond.go`, `internal/api/respond_test.go`, `internal/api/server_test.go`, `web/src/api/types.ts`, `web/src/features/fleet/NodeTable.tsx`, `web/src/features/fleet/FleetPage.tsx`, `web/src/features/fleet/fleet.test.ts`, `web/src/features/etcd/EtcdPage.tsx`, `web/src/features/etcd/etcd.test.ts`

- [ ] **Step 1: Create the branch**

Run: `git switch -c real-talos-reader`

- [ ] **Step 2: Write the failing Go tests.**

In `internal/api/respond_test.go`, add a case to the table in `TestWriteReaderErrorMapsErrorsToStatusAndCode`:

```go
		{"client went away", fmt.Errorf("query: %w", context.Canceled), 499, "canceled"},
```

In `internal/api/server_test.go`, in `TestJSONShape`, add `` `"id":"cp-1"` `` to the list of strings expected for `"/api/v1/contexts/demo/nodes/cp-1"`, and `` `"nodeId":"cp-1"` `` to the list for `"/api/v1/contexts/demo/etcd"`.

- [ ] **Step 3: Run the tests to verify they fail**

Run: `go test ./internal/api/`
Expected: FAIL: status 502 instead of 499, and the two missing JSON keys

- [ ] **Step 4: Add the fields.** In `internal/talos/types.go`:

Replace the comment and first field of `Node` so the struct begins:

```go
// Node is one row of the fleet table. When the node could not be queried,
// Error is set and the fields that come from the node itself are empty.
type Node struct {
	// ID identifies the node in API paths. It is stable while the node is in
	// the cluster and is always set, even for a node that cannot be reached.
	// For a real cluster it is the address Skopos uses to reach the node.
	ID       string   `json:"id"`
	Hostname string   `json:"hostname"`
```

In `EtcdMember`, add after `Hostname`:

```go
	// NodeID is the Node.ID of the member's node, for linking to it.
	NodeID string `json:"nodeId"`
```

Run `gofmt -w internal/talos/types.go` so the field alignment is correct.

In `internal/talos/talos.go`, add this paragraph to the doc comment of `Reader`, before the line about slices:

```go
// The node parameter of every method is a Node.ID, as returned by Cluster.
```

- [ ] **Step 5: Give the fixtures IDs.** In `internal/talos/fake/fake.go`:

- in the `nodes` slice, add `ID: "<hostname>", ` as the first field of each of the five entries (for example `{ID: "cp-1", Hostname: "cp-1", ...}`);
- in `reachableNode`, change the lookup from `n.Hostname == hostname` to `n.ID == hostname`;
- in `Etcd`, add `NodeID: "<hostname>", ` after `Hostname` in each of the three members.

- [ ] **Step 6: Map cancellation.** In `internal/api/respond.go`, in `writeReaderError`, add this case before the `DeadlineExceeded` case:

```go
	case errors.Is(err, context.Canceled):
		// The client went away. 499 is the conventional "client closed
		// request" status; nobody reads the body, but the log shows it was
		// not an upstream failure.
		writeError(w, 499, "canceled", err.Error())
```

- [ ] **Step 7: Run the Go tests to verify they pass**

Run: `gofmt -l . ; go test -race ./...`
Expected: no gofmt output; `ok` for `internal/api` and `internal/talos/fake`

- [ ] **Step 8: Use the ID in the frontend.**

In `web/src/api/types.ts`: add `id: string;` as the first field of `Node`, with the comment `/** Identifies the node in API and UI paths. Always set, even when the node is unreachable. */`; add `nodeId: string;` to `EtcdMember` after `hostname`, with the comment `/** The id of the member's node. */`.

In `web/src/features/fleet/NodeTable.tsx`: change `rowKey={(n) => n.hostname}` to `rowKey={(n) => n.id}`, and both `nodePath(ctx, n.hostname)` to `nodePath(ctx, n.id)`.

In `web/src/features/fleet/FleetPage.tsx`: in the unreachable-nodes alert, change `key={n.hostname}` to `key={n.id}`.

In `web/src/features/etcd/EtcdPage.tsx`: change `nodePath(ctx, m.hostname)` to `nodePath(ctx, m.nodeId)`.

Then run `npm --prefix web run typecheck` and fix the test fixtures it reports: in `web/src/features/fleet/fleet.test.ts` add `id: "n",` to the object the `node` helper returns and `id: "worker-2",` to the `down` literal; in `web/src/features/etcd/etcd.test.ts` add `nodeId: "cp",` to the object the `member` helper returns.

- [ ] **Step 9: Run every check**

Run: `make lint && make test && make build`
Expected: no errors; all Go and Vitest tests pass

- [ ] **Step 10: Commit**

```bash
git add internal web/src
git commit -m "feat: identify nodes by a stable ID and map cancelled requests to 499"
```

---

### Task 2: Add the Talos client module; load the talosconfig

**Files:**
- Modify: `go.mod`, `go.sum`
- Create: `internal/talos/live/config.go`
- Test: `internal/talos/live/config_test.go`

- [ ] **Step 1: Add the dependency**

Run: `go get github.com/siderolabs/talos/pkg/machinery@v1.14.7`
Expected: `go.mod` now says `go 1.26.5` and lists the module. (The Go command downloads the 1.26.5 toolchain if it is not installed.)

- [ ] **Step 2: Write the failing test, `internal/talos/live/config_test.go`**

```go
package live

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const validConfig = `context: prod
contexts:
  staging:
    endpoints: ["10.0.0.1"]
  prod:
    endpoints: ["10.1.0.1", "10.1.0.2"]
    nodes: ["10.1.0.5"]
`

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadConfigReadsContexts(t *testing.T) {
	cfg, err := loadConfig(writeConfig(t, validConfig))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Context != "prod" || len(cfg.Contexts) != 2 {
		t.Fatalf("got current %q and %d contexts", cfg.Context, len(cfg.Contexts))
	}
	if got := cfg.Contexts["prod"].Endpoints; len(got) != 2 {
		t.Fatalf("prod endpoints = %v", got)
	}
}

// A read-only console must not create the user's talosconfig.
func TestLoadConfigDoesNotCreateAMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "config")
	_, err := loadConfig(path)
	if err == nil {
		t.Fatal("want an error for a missing file")
	}
	if !strings.Contains(err.Error(), path) {
		t.Errorf("error %q does not name the path", err)
	}
	if _, statErr := os.Stat(filepath.Dir(path)); !os.IsNotExist(statErr) {
		t.Fatal("loadConfig created the directory")
	}
}

func TestLoadConfigRejectsUnusableFiles(t *testing.T) {
	cases := map[string]string{
		"empty file":   "",
		"no contexts":  "context: \"\"\ncontexts: {}\n",
		"invalid yaml": "contexts: [this is: not valid",
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			path := writeConfig(t, content)
			_, err := loadConfig(path)
			if err == nil {
				t.Fatal("want an error")
			}
			if !strings.Contains(err.Error(), path) {
				t.Errorf("error %q does not name the path", err)
			}
		})
	}
}

func TestResolveConfigPathPrefersTheExplicitPath(t *testing.T) {
	got, err := ResolveConfigPath("/explicit/path")
	if err != nil || got != "/explicit/path" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestResolveConfigPathUsesTheEnvironment(t *testing.T) {
	path := writeConfig(t, validConfig)
	t.Setenv("TALOSCONFIG", path)
	got, err := ResolveConfigPath("")
	if err != nil || got != path {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestResolveConfigPathFailsWhenNothingExists(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TALOSCONFIG", filepath.Join(dir, "nope"))
	t.Setenv("TALOS_HOME", filepath.Join(dir, "also-nope"))
	_, err := ResolveConfigPath("")
	// The third default location only exists inside a Talos pod.
	if err == nil {
		t.Skip("a talosconfig exists at a system default path on this machine")
	}
	if !strings.Contains(err.Error(), "nope") {
		t.Errorf("error %q does not list the paths tried", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "nope")); !os.IsNotExist(statErr) {
		t.Fatal("ResolveConfigPath created a file")
	}
}
```

- [ ] **Step 3: Run the test to verify it fails**

Run: `go test ./internal/talos/live/`
Expected: FAIL, build errors `undefined: loadConfig` and `undefined: ResolveConfigPath`

- [ ] **Step 4: Create `internal/talos/live/config.go`**

```go
// Package live implements talos.Reader against real Talos clusters, using the
// official Talos client and the user's talosconfig.
//
// It only reads: it never writes to disk and never changes a cluster.
package live

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	clientconfig "github.com/siderolabs/talos/pkg/machinery/client/config"
)

// ResolveConfigPath returns the talosconfig to use: the explicit path if one
// was given, otherwise the first existing default location, in the order
// talosctl uses ($TALOSCONFIG, ~/.talos/config, the in-cluster path).
func ResolveConfigPath(explicit string) (string, error) {
	if explicit != "" {
		return explicit, nil
	}
	paths, err := clientconfig.GetDefaultPaths()
	if err != nil {
		return "", fmt.Errorf("find talosconfig: %w", err)
	}
	tried := make([]string, 0, len(paths))
	for _, p := range paths {
		if _, err := os.Stat(p.Path); err == nil {
			return p.Path, nil
		}
		tried = append(tried, p.Path)
	}
	return "", fmt.Errorf("no talosconfig found (looked in %s); pass --talosconfig, or use --demo", strings.Join(tried, ", "))
}

// loadConfig reads a talosconfig. It does not use clientconfig.Open, which
// creates the file and its directory when they are missing.
func loadConfig(path string) (*clientconfig.Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read talosconfig: %w", err)
	}
	cfg, err := clientconfig.FromBytes(data)
	// An empty file parses to an empty config with io.EOF.
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("parse talosconfig %s: %w", path, err)
	}
	if cfg == nil || len(cfg.Contexts) == 0 {
		return nil, fmt.Errorf("talosconfig %s has no contexts", path)
	}
	return cfg, nil
}
```

`os.ReadFile` errors already contain the path, which satisfies the tests.

- [ ] **Step 5: Run the tests to verify they pass**

Run: `go mod tidy && gofmt -l . ; go test ./internal/talos/live/ && go vet ./...`
Expected: no gofmt output; `ok`

- [ ] **Step 6: Commit**

```bash
git add go.mod go.sum internal/talos/live
git commit -m "feat(live): add the Talos client module and load the talosconfig read-only"
```

---

### Task 3: Pure conversions

Everything here is arithmetic or string handling with no API call, so it is
tested exhaustively. The glue in later tasks only moves values in and out.

**Files:**
- Create: `internal/talos/live/convert.go`
- Test: `internal/talos/live/convert_test.go`

- [ ] **Step 1: Write the failing test, `internal/talos/live/convert_test.go`**

```go
package live

import (
	"errors"
	"testing"

	"github.com/pagottoo/skopos/internal/talos"
)

func TestCPURatio(t *testing.T) {
	cases := []struct {
		name      string
		prev, cur cpuSample
		want      float64
		ok        bool
	}{
		{"half busy", cpuSample{total: 100, idle: 80}, cpuSample{total: 200, idle: 130}, 0.5, true},
		{"fully idle", cpuSample{total: 100, idle: 80}, cpuSample{total: 200, idle: 180}, 0, true},
		{"fully busy", cpuSample{total: 100, idle: 80}, cpuSample{total: 200, idle: 80}, 1, true},
		{"no time passed", cpuSample{total: 100, idle: 80}, cpuSample{total: 100, idle: 80}, 0, false},
		{"counters went backwards (reboot)", cpuSample{total: 500, idle: 400}, cpuSample{total: 10, idle: 5}, 0, false},
		{"idle grew more than total (rounding)", cpuSample{total: 100, idle: 80}, cpuSample{total: 110, idle: 95}, 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := cpuRatio(tc.prev, tc.cur)
			if ok != tc.ok || got != tc.want {
				t.Fatalf("got %v, %v; want %v, %v", got, ok, tc.want, tc.ok)
			}
		})
	}
}

func TestMemoryUsedBytes(t *testing.T) {
	// MemInfo is in kB; used is total minus free, cached and buffers.
	if got := memoryUsedBytes(8000, 1000, 2000, 500); got != 4500*1024 {
		t.Fatalf("got %d", got)
	}
	if got := memoryUsedBytes(100, 80, 30, 10); got != 0 {
		t.Fatalf("inconsistent counters: got %d, want 0", got)
	}
}

func TestRoleFromMachineType(t *testing.T) {
	cases := map[string]string{
		"controlplane": talos.RoleControlPlane,
		"init":         talos.RoleControlPlane,
		"worker":       talos.RoleWorker,
		"unknown":      talos.RoleWorker,
		"":             talos.RoleWorker,
	}
	for in, want := range cases {
		if got := roleFromMachineType(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestVersionFromImage(t *testing.T) {
	cases := map[string]string{
		"ghcr.io/siderolabs/kubelet:v1.32.3":                  "v1.32.3",
		"ghcr.io/siderolabs/kubelet:v1.32.3@sha256:abcdef":    "v1.32.3",
		"registry.local:5000/siderolabs/kubelet:v1.31.0":      "v1.31.0",
		"registry.local:5000/siderolabs/kubelet":              "",
		"ghcr.io/siderolabs/kubelet@sha256:abcdef":            "",
		"":                                                    "",
	}
	for in, want := range cases {
		if got := versionFromImage(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestTalosVersionFromOS(t *testing.T) {
	cases := map[string]string{
		"Talos (v1.9.5)": "v1.9.5",
		"Talos":          "",
		"":               "",
		"Talos (v1.9.5":  "",
	}
	for in, want := range cases {
		if got := talosVersionFromOS(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestServiceHealth(t *testing.T) {
	if got := serviceHealth(false, false, false); got != "unknown" {
		t.Errorf("no health reported: got %q", got)
	}
	if got := serviceHealth(true, true, true); got != "unknown" {
		t.Errorf("unknown flag wins: got %q", got)
	}
	if got := serviceHealth(true, false, true); got != "healthy" {
		t.Errorf("got %q", got)
	}
	if got := serviceHealth(true, false, false); got != "unhealthy" {
		t.Errorf("got %q", got)
	}
}

func TestIsRealMount(t *testing.T) {
	for source, want := range map[string]bool{
		"/dev/vda4":   true,
		"/dev/nvme0n1p3": true,
		"tmpfs":       false,
		"proc":        false,
		"overlay":     false,
		"":            false,
	} {
		if got := isRealMount(source); got != want {
			t.Errorf("%q: got %v, want %v", source, got, want)
		}
	}
}

func TestBuildEtcdJoinsMembersWithTheirStatus(t *testing.T) {
	members := []etcdMemberInfo{
		{id: 1, hostname: "cp-1", nodeID: "10.0.0.1"},
		{id: 2, hostname: "cp-2", nodeID: "10.0.0.2", learner: true},
		{id: 3, hostname: "cp-3", nodeID: "10.0.0.3"},
	}
	statuses := map[uint64]etcdStatusInfo{
		1: {leader: 1, dbSize: 300},
		2: {leader: 1, dbSize: 200},
		3: {err: errors.New("connection refused")},
	}
	got := buildEtcd(members, statuses, []string{"NOSPACE"}, func(id uint64) string { return "id-" + string(rune('0'+id)) })

	if len(got.Members) != 3 {
		t.Fatalf("got %d members", len(got.Members))
	}
	m1, m2, m3 := got.Members[0], got.Members[1], got.Members[2]
	if m1.ID != "id-1" || m1.Hostname != "cp-1" || m1.NodeID != "10.0.0.1" || !m1.Leader || m1.DBSizeBytes != 300 || m1.Error != "" {
		t.Errorf("leader: %+v", m1)
	}
	if m2.Leader || !m2.Learner || m2.DBSizeBytes != 200 {
		t.Errorf("learner: %+v", m2)
	}
	if m3.Error != "connection refused" || m3.Leader || m3.DBSizeBytes != 0 {
		t.Errorf("unreachable: %+v", m3)
	}
	if len(got.Alarms) != 1 || got.Alarms[0] != "NOSPACE" {
		t.Errorf("alarms: %v", got.Alarms)
	}
}

func TestBuildEtcdNeverReturnsNilSlices(t *testing.T) {
	got := buildEtcd(nil, nil, nil, func(uint64) string { return "" })
	if got.Members == nil || got.Alarms == nil {
		t.Fatalf("got %+v", got)
	}
}

// A member with no status entry was never asked (for example, it has no node
// that Skopos could match). It is reported as such, not as healthy.
func TestBuildEtcdMarksMembersWithoutStatus(t *testing.T) {
	got := buildEtcd([]etcdMemberInfo{{id: 9, hostname: "cp-9"}}, map[uint64]etcdStatusInfo{}, nil,
		func(uint64) string { return "x" })
	if got.Members[0].Error == "" {
		t.Fatal("member without status has no error")
	}
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/talos/live/`
Expected: FAIL, build errors such as `undefined: cpuSample`

- [ ] **Step 3: Create `internal/talos/live/convert.go`**

```go
package live

import (
	"strings"

	"github.com/pagottoo/skopos/internal/talos"
)

// cpuSample is a reading of a node's cumulative CPU time counters.
type cpuSample struct {
	total float64 // all states
	idle  float64 // idle plus waiting for I/O
}

// cpuRatio returns the busy fraction (0 to 1) between two samples. It reports
// false when the samples cannot be compared: no time passed, or the counters
// went backwards because the node rebooted.
func cpuRatio(prev, cur cpuSample) (float64, bool) {
	total := cur.total - prev.total
	if total <= 0 {
		return 0, false
	}
	busy := 1 - (cur.idle-prev.idle)/total
	return min(max(busy, 0), 1), true
}

// memoryUsedBytes computes used memory the way the Talos dashboard does. The
// inputs are the kernel's MemInfo values, in kB.
func memoryUsedBytes(totalKB, freeKB, cachedKB, buffersKB uint64) uint64 {
	notUsed := freeKB + cachedKB + buffersKB
	if notUsed >= totalKB {
		return 0
	}
	return (totalKB - notUsed) * 1024
}

// roleFromMachineType maps a Talos machine type to a Skopos role. "init" is
// the first control plane node of a cluster.
func roleFromMachineType(machineType string) string {
	switch machineType {
	case "controlplane", "init":
		return talos.RoleControlPlane
	}
	return talos.RoleWorker
}

// versionFromImage returns the tag of a container image reference, or "" when
// it has none. A registry port ("host:5000/name") is not a tag.
func versionFromImage(image string) string {
	image, _, _ = strings.Cut(image, "@")
	name := image[strings.LastIndex(image, "/")+1:]
	_, tag, found := strings.Cut(name, ":")
	if !found {
		return ""
	}
	return tag
}

// talosVersionFromOS extracts the version from a cluster member's operating
// system string, which looks like "Talos (v1.9.5)".
func talosVersionFromOS(os string) string {
	_, rest, found := strings.Cut(os, "(")
	if !found || !strings.HasSuffix(rest, ")") {
		return ""
	}
	return strings.TrimSuffix(rest, ")")
}

// serviceHealth maps a service's health report to the API's three words.
// reported is false when the service sent no health information at all.
func serviceHealth(reported, unknown, healthy bool) string {
	switch {
	case !reported || unknown:
		return "unknown"
	case healthy:
		return "healthy"
	}
	return "unhealthy"
}

// isRealMount reports whether a mount is backed by a device. The Talos mounts
// call lists every line of /proc/mounts, including pseudo-filesystems.
func isRealMount(source string) bool {
	return strings.HasPrefix(source, "/dev/")
}

// etcdMemberInfo is one entry of the etcd member list, with the node it runs on.
type etcdMemberInfo struct {
	id       uint64
	hostname string
	nodeID   string
	learner  bool
}

// etcdStatusInfo is one member's own status report, or the error from asking it.
type etcdStatusInfo struct {
	leader uint64 // the member ID this member believes is the leader
	dbSize int64
	err    error
}

// buildEtcd joins the member list with the status each member reported about
// itself. formatID renders a member ID the way etcd tools print it.
func buildEtcd(members []etcdMemberInfo, statuses map[uint64]etcdStatusInfo, alarms []string, formatID func(uint64) string) talos.Etcd {
	out := talos.Etcd{Members: make([]talos.EtcdMember, 0, len(members)), Alarms: append([]string{}, alarms...)}
	for _, m := range members {
		member := talos.EtcdMember{Hostname: m.hostname, NodeID: m.nodeID, ID: formatID(m.id), Learner: m.learner}
		status, asked := statuses[m.id]
		switch {
		case !asked:
			member.Error = "status not available: no node matched this member"
		case status.err != nil:
			member.Error = status.err.Error()
		default:
			member.Leader = status.leader == m.id
			member.DBSizeBytes = status.dbSize
		}
		out.Members = append(out.Members, member)
	}
	return out
}
```

- [ ] **Step 4: Run the tests to verify they pass**

Run: `gofmt -w internal/talos/live && go test ./internal/talos/live/ && go vet ./internal/talos/live/`
Expected: `ok`

- [ ] **Step 5: Commit**

```bash
git add internal/talos/live
git commit -m "feat(live): add pure conversions from Talos API values"
```

---

## Tasks 4 to 7: API glue

These tasks call the Talos API. They cannot be unit-tested without a cluster,
so each one is done when it **compiles, passes `go vet`, and keeps the
existing tests green**; Task 9 then runs all of it against a real cluster.

For every API call, copy the pattern from the probe function named in the
task and check the names against the reference document. Do not write a
signature from memory.

Shared rules for all four tasks:

- Every method starts by resolving its names: `clientFor(contextName)` and,
  where it takes a node, `r.node(ctx, c, contextName, id)`. Both return an
  error wrapping `talos.ErrNotFound` for an unknown name.
- Every call to a node uses `client.WithNode(ctx, node.ID)` and runs under
  `context.WithTimeout(ctx, nodeTimeout)`.
- A COSI "not found" (`state.IsNotFoundError`) for a resource this plan calls
  optional means "leave the field empty", not an error.
- gRPC `PermissionDenied` containing "no request forwarding" is rewritten to
  an error that says the endpoint cannot forward requests to other nodes and
  that the talosconfig should point at a control plane node.
- Results are sorted so repeated calls return the same order: nodes by
  hostname, services by ID, addresses by interface then address, links by
  name, routes by destination then interface, disks by device, mounts by
  target, etcd members by hostname.

### Task 4: Reader, client cache and discovery

**Files:**
- Create: `internal/talos/live/live.go`, `internal/talos/live/discover.go`
- Test: `internal/talos/live/live_test.go`

**Probe functions:** `s2ClientForContext`, `s7Lifecycle`, `s4Members`, `s4ClusterName`, `s4NoDiscovery`. Reference sections 2, 4 and 7.

- [ ] **Step 1: Write the failing test, `internal/talos/live/live_test.go`** (no cluster needed: creating a client does not dial)

```go
package live

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/pagottoo/skopos/internal/talos"
)

var _ talos.Reader = (*Reader)(nil)

func TestNewReportsContextsSortedWithTheCurrentOneAsDefault(t *testing.T) {
	r, err := New(writeConfig(t, validConfig), "")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	got := r.Contexts()
	if !slices.Equal(got.Names, []string{"prod", "staging"}) || got.Default != "prod" {
		t.Fatalf("got %+v", got)
	}
}

func TestNewAcceptsADefaultContextOverride(t *testing.T) {
	r, err := New(writeConfig(t, validConfig), "staging")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if got := r.Contexts().Default; got != "staging" {
		t.Fatalf("default = %q", got)
	}
}

func TestNewRejectsAnUnknownDefaultContext(t *testing.T) {
	_, err := New(writeConfig(t, validConfig), "nope")
	if err == nil || !strings.Contains(err.Error(), "nope") {
		t.Fatalf("got %v", err)
	}
}

// When the file's current context is empty or stale, the first name is used,
// so the UI always has somewhere to go.
func TestNewFallsBackToTheFirstContext(t *testing.T) {
	r, err := New(writeConfig(t, "context: gone\ncontexts:\n  b:\n    endpoints: [\"10.0.0.1\"]\n  a:\n    endpoints: [\"10.0.0.2\"]\n"), "")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if got := r.Contexts().Default; got != "a" {
		t.Fatalf("default = %q", got)
	}
}

func TestUnknownContextIsNotFoundWithoutContactingAnything(t *testing.T) {
	r, err := New(writeConfig(t, validConfig), "")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if _, err := r.Cluster(context.Background(), "nope"); !errors.Is(err, talos.ErrNotFound) {
		t.Fatalf("got %v, want ErrNotFound", err)
	}
}

func TestCloseIsSafeToCallTwice(t *testing.T) {
	r, err := New(writeConfig(t, validConfig), "")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/talos/live/`
Expected: FAIL, build errors `undefined: Reader`, `undefined: New`

- [ ] **Step 3: Create `internal/talos/live/live.go`** with:

- `const nodeTimeout = 5 * time.Second` and `const discoveryTTL = 10 * time.Second`, each with a comment giving the reason from "Design decisions".
- `type Reader struct` holding: the loaded `*clientconfig.Config`; the default context name; a mutex; `clients map[string]*client.Client`; the discovery cache; and the per-node previous CPU sample (keyed by context and node ID).
- `func New(path, defaultContext string) (*Reader, error)`: `loadConfig`; if `defaultContext` is non-empty it must be a key of `cfg.Contexts`, else an error naming it and listing the available names; otherwise the default is `cfg.Context` if it is a key of `cfg.Contexts`, else the first name in sorted order.
- `func (r *Reader) Close() error`: closes every cached client, empties the map, returns the joined errors (`errors.Join`). Safe to call twice.
- `func (r *Reader) Contexts() talos.ContextList`: sorted names, the default.
- `func (r *Reader) clientFor(contextName string) (*client.Client, error)`: unknown name returns `fmt.Errorf("context %q: %w", contextName, talos.ErrNotFound)`; otherwise returns the cached client or creates one with `client.New(ctx, client.WithConfig(cfg), client.WithContextName(contextName))` (see `s2ClientForContext`) and caches it. Creating a client does not dial.
- A stub for each remaining `talos.Reader` method that resolves the context with `clientFor` and then returns `errors.New("not implemented")`, so the type satisfies the interface and `TestUnknownContextIsNotFoundWithoutContactingAnything` passes. Later tasks replace the stubs.

- [ ] **Step 4: Create `internal/talos/live/discover.go`** with:

- `type nodeRef struct { ID, Hostname, Role string; Addresses []string; TalosVersion string }`.
- `func (r *Reader) nodes(ctx context.Context, c *client.Client, contextName string) ([]nodeRef, error)`:
  1. return the cached list if it is younger than `discoveryTTL`;
  2. list `cluster.Member` resources from the endpoint (no `WithNode`), under `nodeTimeout` (`s4Members`). For each: `ID` = first address as a string (skip a member with no address); `Hostname` = spec hostname, or the ID if empty; `Role` = `roleFromMachineType(spec.MachineType.String())`; `Addresses` = all addresses as strings; `TalosVersion` = `talosVersionFromOS(spec.OperatingSystem)`;
  3. if the list is empty (discovery disabled) or the call fails with `PermissionDenied` or `Unimplemented`, fall back to the talosconfig context: its `Nodes` if any, else its `Endpoints`. Each becomes a `nodeRef` whose `ID`, `Hostname` and single address are that string and whose `Role` is empty (`s4NoDiscovery`). Any other error from step 2 is returned;
  4. sort by hostname, cache, return.
- `func (r *Reader) node(ctx context.Context, c *client.Client, contextName, id string) (nodeRef, error)`: looks the ID up in `nodes`; unknown returns `fmt.Errorf("node %q: %w", id, talos.ErrNotFound)`.
- `func (r *Reader) clusterName(ctx context.Context, c *client.Client, contextName string) string`: the `cluster.Info` resource's `ClusterName` (`s4ClusterName`) under `nodeTimeout`; on any error or an empty name, the context name.

- [ ] **Step 5: Run the tests to verify they pass**

Run: `gofmt -l . ; go vet ./... && go test -race ./...`
Expected: no gofmt output; all packages `ok`

- [ ] **Step 6: Commit**

```bash
git add internal/talos/live
git commit -m "feat(live): add reader, per-context client cache and node discovery"
```

### Task 5: Cluster and node overview

**Files:**
- Create: `internal/talos/live/node.go`
- Modify: `internal/talos/live/live.go` (remove the `Cluster` and `Node` stubs)

**Probe functions:** `s3OneNode`, `s5Versions`, `s5MachineStatus`, `s5CPUMemUptime`, `s5Hardware`. Reference sections 3 and 5.

- [ ] **Step 1: Implement `summary`.** `func (r *Reader) summary(ctx context.Context, c *client.Client, contextName string, ref nodeRef) (talos.Node, error)` queries one node under `nodeTimeout` and returns the fleet row:

| Field | Source | If it fails |
|---|---|---|
| `ID`, `Addresses` | `ref` | — |
| `TalosVersion` | `c.Version`, `Messages[0].Version.Tag` | the whole summary fails (this is the reachability check) |
| `Hostname` | `ref.Hostname`; when it equals the ID (no discovery), the `network.HostnameStatus` resource | keep `ref.Hostname` |
| `Role` | `ref.Role`; when empty, the `config.MachineType` resource through `roleFromMachineType` | `talos.RoleWorker` |
| `Stage`, `Ready` | `runtime.MachineStatus`: `Stage.String()`, `Status.Ready` | the whole summary fails |
| `MemoryTotal`, `MemoryUsed` | `c.Memory`: `Memtotal * 1024`, `memoryUsedBytes(...)` | the whole summary fails |
| `UptimeSeconds` | `SystemStat.BootTime` (unix seconds) against now | the whole summary fails |
| `CPUUsage` | `SystemStat.CpuTotal` as a `cpuSample` (`total` = sum of all ten fields except `Guest` and `GuestNice`; `idle` = `Idle + Iowait`), compared with the previous sample for this node through `cpuRatio`. With no previous sample, or when `cpuRatio` reports false, wait 250 ms, sample again and compare the two. Store the latest sample. | 0 |
| `KubeletVersion` | `k8s.KubeletStatus` image through `versionFromImage`; if that resource is not found or not supported, the `Image` of the container with `Id == "kubelet"` from `c.Containers` in the `system` namespace | empty |

`Guest` time is already included in `User` by the kernel, which is why the two guest fields are left out of the total.

- [ ] **Step 2: Implement `Cluster`.** Resolve the client; `nodes`; run `summary` for every node concurrently (one goroutine each, results written by index, `sync.WaitGroup`). A node whose summary fails becomes `talos.Node{ID, Hostname, Role (or worker if empty), Addresses, TalosVersion: ref.TalosVersion, Error: err.Error()}`. Return `talos.Cluster{Name: r.clusterName(...), Nodes: ...}`. `Cluster` itself fails only when the context is unknown or discovery fails.

- [ ] **Step 3: Implement `Node`.** Resolve client and node; `summary` (its error is returned as is, so an unreachable node is an upstream error, not `ErrNotFound`); then add:

- `UnmetConditions` from the same `MachineStatus` resource (`Status.UnmetConditions`, name and reason), never nil;
- `Hardware.Manufacturer`, `ProductName` from `hardware.SystemInformation` (optional: empty when the resource is not found, as in containers);
- `Hardware.CPUModel`, `CPUCores` from `c.MachineClient.CPUInfo`: the model name of the first entry and the number of entries (logical CPUs). Optional: empty and 0 on error.

To avoid reading `MachineStatus` twice, have `summary` return it alongside the node (for example through a small unexported struct).

- [ ] **Step 4: Verify**

Run: `gofmt -l . ; go vet ./... && go test -race ./...`
Expected: no gofmt output; all packages `ok`

- [ ] **Step 5: Commit**

```bash
git add internal/talos/live
git commit -m "feat(live): read cluster and node overview"
```

### Task 6: Services, network, disks and etcd

**Files:**
- Create: `internal/talos/live/detail.go`, `internal/talos/live/etcd.go`
- Modify: `internal/talos/live/live.go` (remove the four stubs)

**Probe functions:** `s5Services`, `s5Network`, `s5Disks`, `s5Mounts`, `s5Etcd`. Reference section 5.

- [ ] **Step 1: `Services`.** `c.ServiceList`; for each service: `ID`, `State` as reported, `Health` = `serviceHealth(s.Health != nil, s.Health.GetUnknown(), s.Health.GetHealthy())`. Sorted by ID, never nil. Keep a small unexported helper that returns just the IDs, for Task 7.

- [ ] **Step 2: `Network`.** Three COSI lists in the `network` namespace:

- addresses from `network.AddressStatus`: `Interface` = `LinkName`, `Address` = the prefix as a string;
- links from `network.LinkStatus`: `Name` = the resource ID, `MAC` = `HardwareAddr.String()`, `MTU`, `Up` = operational state is up;
- routes from `network.RouteStatus`: `Destination` = the prefix as a string, or `"default"` when the prefix is not valid; `Gateway` = the address as a string, or `""` when not valid; `Interface` = `OutLinkName`; `Metric` = `Priority`.

All three slices sorted and never nil.

- [ ] **Step 3: `Disks`.**

- Disks from `c.Disks` (the storage API): `Device` = `DeviceName`, `Model`, `Type` = `Type.String()`, `SizeBytes` = `Size`. Add this comment above the call:

```go
	// ponytail: the Disks RPC is the one call that returns the disk type on
	// every Talos version. Its talosctl command is already gone; when the RPC
	// goes too, derive the type from the block.Disk resource (transport,
	// rotational, cdrom) as the Talos server does.
```

- Mounts from `c.Mounts`: keep entries where `isRealMount(stat.Filesystem)`; `Source` = `Filesystem` (it is the source device, despite the name), `Target` = `MountedOn`, `SizeBytes` = `Size`, `AvailableBytes` = `Available`.
- `Mount.Filesystem` (the type, such as `xfs`) comes from a second query joined by target: list `block.MountStatus` (Talos 1.10 and newer); if that type is not supported or the list is empty, list `runtime.MountStatus`. Build a map from target to filesystem type. A mount with no match keeps an empty `Filesystem`. Both queries are optional: on error, continue with an empty map.

- [ ] **Step 4: `Etcd`.**

1. `nodes`; keep those whose role is control plane. If there are none, ask every node (roles are unknown when discovery is off).
2. Member list: call `c.EtcdMemberList` on the candidates in order until one answers; if none does, return the last error.
3. For each member, find its node: the candidate whose hostname equals the member's hostname, or one of whose addresses appears in the member's peer URLs. Record `etcdMemberInfo{id, hostname, nodeID, learner}`; `nodeID` is empty when no node matches.
4. Status: for every member with a node, concurrently call `c.EtcdStatus` on that node under `nodeTimeout`, giving `etcdStatusInfo{leader, dbSize}` or `{err}`. Members with no node get no entry.
5. Alarms: `c.EtcdAlarmList` on the node that answered step 2; each alarm that is not `NONE` becomes its type's `String()`. Deduplicate. On error, no alarms.
6. `buildEtcd(members, statuses, alarms, etcd.FormatMemberID)`, members sorted by hostname.

- [ ] **Step 5: Verify**

Run: `gofmt -l . ; go vet ./... && go test -race ./...`
Expected: no gofmt output; all packages `ok`

- [ ] **Step 6: Commit**

```bash
git add internal/talos/live
git commit -m "feat(live): read services, network, disks and etcd"
```

### Task 7: Log and dmesg streams

**Files:**
- Create: `internal/talos/live/stream.go`
- Modify: `internal/talos/live/live.go` (remove the last two stubs)

**Probe functions:** `s5Logs`, `s5Dmesg`, `s5ManualStream`, `s5Lines`. Reference section 5, "Logs and dmesg".

- [ ] **Step 1: Implement the stream wrapper.** `client.ReadStream` returns a reader whose `Close` does not cancel the RPC. Wrap it:

```go
// cancelOnClose is a stream reader whose Close also cancels the RPC behind
// it. Closing the reader alone leaves the RPC running until its next write.
type cancelOnClose struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (s cancelOnClose) Close() error {
	s.cancel()
	return s.ReadCloser.Close()
}
```

Both methods derive `streamCtx, cancel := context.WithCancel(client.WithNode(ctx, node.ID))`, open the stream with it, pass the stream to `client.ReadStream`, and return `cancelOnClose{reader, cancel}`. On any error after `cancel` exists, call it before returning.

- [ ] **Step 2: `Logs`.** Resolve client and node; list the node's service IDs under `nodeTimeout` (this both validates the service and proves the node answers); an ID not in the list returns `fmt.Errorf("service %q: %w", service, talos.ErrNotFound)`. Then `c.Logs(streamCtx, "system" namespace constant, containerd driver constant, service, true, logTailLines)` with:

```go
// logTailLines is how much history a log stream starts with before following.
// Without it every connection, and every reconnection, replays the service's
// whole log.
const logTailLines = 500
```

- [ ] **Step 3: `Dmesg`.** Resolve client and node; call `c.Version` under `nodeTimeout` to prove the node answers; then `c.Dmesg(streamCtx, true, false)` (follow, and include the existing buffer).

Dmesg records may not end in a newline, and the HTTP layer splits on newlines. The reference marks this UNVERIFIED. Do not guess: leave the stream as it is here, and Task 9 checks it against a real node and adds normalisation if records run together.

- [ ] **Step 4: Verify**

Run: `gofmt -l . ; go vet ./... && go test -race ./... && grep -c 'not implemented' internal/talos/live/*.go`
Expected: no gofmt output; all packages `ok`; the grep prints `0` for every file (no stub is left)

- [ ] **Step 5: Commit**

```bash
git add internal/talos/live
git commit -m "feat(live): stream service logs and dmesg"
```

---

### Task 8: Use the real reader by default

**Files:**
- Modify: `internal/api/hostcheck.go`, `internal/api/hostcheck_test.go`, `cmd/skopos/main.go`, `README.md`

- [ ] **Step 1: Write the failing test.** Append to `internal/api/hostcheck_test.go`:

```go
func TestIsLoopback(t *testing.T) {
	cases := map[string]bool{
		"127.0.0.1:8080":    true,
		"127.0.0.53:8080":   true,
		"[::1]:8080":        true,
		"localhost:8080":    true,
		":8080":             false,
		"0.0.0.0:8080":      false,
		"[::]:8080":         false,
		"192.168.1.10:8080": false,
		"example.com:8080":  false,
		"no-port":           false,
	}
	for listen, want := range cases {
		if got := IsLoopback(listen); got != want {
			t.Errorf("%q: got %v, want %v", listen, got, want)
		}
	}
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/api/`
Expected: FAIL, build error `undefined: IsLoopback`

- [ ] **Step 3: Implement it.** Append to `internal/api/hostcheck.go`:

```go
// IsLoopback reports whether a listen address is reachable only from this
// machine. A hostname other than "localhost" is not trusted to be loopback.
func IsLoopback(listen string) bool {
	host, _, err := net.SplitHostPort(listen)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
```

- [ ] **Step 4: Run the test to verify it passes**

Run: `go test ./internal/api/`
Expected: `ok`

- [ ] **Step 5: Wire the reader.** In `cmd/skopos/main.go`:

Add the imports `"github.com/pagottoo/skopos/internal/talos"` and `"github.com/pagottoo/skopos/internal/talos/live"`.

Add two flags after the `demo` flag:

```go
	talosconfig := flag.String("talosconfig", "",
		"path to the talosconfig; defaults to $TALOSCONFIG, then ~/.talos/config")
	contextName := flag.String("context", "", "talosconfig context to open first; defaults to the file's current context")
```

Replace the block

```go
	if !*demo {
		return errors.New("connecting to a real cluster is not available in this build yet; run with --demo")
	}
```

with

```go
	var reader talos.Reader = fake.New()
	if !*demo {
		// Skopos has no login yet: whoever reaches the port reads the cluster.
		// On this machine that is the person who already holds the talosconfig.
		if !api.IsLoopback(*listen) {
			return fmt.Errorf("refusing to serve a real cluster on %s: Skopos has no login yet, so anyone who can "+
				"reach that address could read the cluster. Listen on 127.0.0.1, or use --demo", *listen)
		}
		path, err := live.ResolveConfigPath(*talosconfig)
		if err != nil {
			return err
		}
		r, err := live.New(path, *contextName)
		if err != nil {
			return err
		}
		defer r.Close()
		reader = r
		slog.Info("using talosconfig", "path", path)
	}
```

In the `api.Config` literal, change `Reader: fake.New(),` to `Reader: reader,`.

- [ ] **Step 6: Update `README.md`.**

Replace the status block (the blockquote that starts with `> **Status: early development.**`) with:

```markdown
> **Status: early development.** Skopos connects to a real cluster through
> your `talosconfig` and shows the fleet, each node and etcd. It has not had a
> release yet. See the [roadmap](#roadmap).
```

Replace everything from the line `## Try it` up to (not including) the line `## API` with:

````markdown
## Try it

Requires Go 1.26.5 or newer and Node.js 20 or newer.

```sh
git clone https://github.com/pagottoo/skopos.git
cd skopos
make build
./bin/skopos
```

Then open http://127.0.0.1:8080. Skopos reads the same `talosconfig` as
`talosctl` (`$TALOSCONFIG`, then `~/.talos/config`) and never writes to it.

```sh
./bin/skopos --talosconfig ./my-talosconfig --context prod   # a specific file and context
./bin/skopos --demo                                          # a fictional cluster, no credentials needed
```

A credential with the `os:reader` role is enough. Skopos only listens on your
own machine: with a real cluster it refuses any other address, because it has
no login yet.

````

In the roadmap, change `- [ ] Connect to a real cluster through \`talosconfig\`` to `- [x] ...` and `- [ ] Web UI: fleet view, node detail, etcd` to `- [x] ...`.

In the "Design principles" list, change the last bullet's second sentence from `The backend currently has no third-party dependencies.` to `The only third-party dependency is the official Talos client.`

In the "Development" code block, add the line `make integration   # run the reader against a real Talos cluster in Docker` after the `make test` line.

- [ ] **Step 7: Verify**

Run: `gofmt -l . ; make lint && make test && make build && ./bin/skopos --listen 0.0.0.0:8080; echo "exit=$?"`
Expected: checks pass; the last command prints the "refusing to serve a real cluster" message and `exit=1`

Run: `./bin/skopos --talosconfig /nonexistent/config; echo "exit=$?"; ls /nonexistent 2>&1 | head -1`
Expected: an error naming `/nonexistent/config`, `exit=1`, and `/nonexistent` still does not exist

- [ ] **Step 8: Commit**

```bash
git add internal/api cmd README.md
git commit -m "feat: read a real cluster by default; keep demo mode behind --demo"
```

---

### Task 9: Integration test against a real cluster

This task creates a two-node Talos cluster in Docker with the installed
`talosctl`, runs the reader against it, and fixes whatever the real API
contradicts. It needs Docker running and about 4 GB of memory; the first run
pulls the Talos image and takes several minutes.

**Files:**
- Create: `hack/integration.sh`, `internal/talos/live/integration_test.go`
- Modify: `Makefile`

- [ ] **Step 1: Create `hack/integration.sh`** and make it executable (`chmod +x`)

```sh
#!/usr/bin/env bash
# Creates a small Talos cluster in Docker, runs the live reader's integration
# tests against it, and destroys it. Uses its own talosconfig and never
# touches ~/.talos/config.
#
#   hack/integration.sh           create, test, destroy
#   KEEP=1 hack/integration.sh    leave the cluster running and print how to use it
set -euo pipefail

NAME=skopos-it
WORK=$(mktemp -d)
export SKOPOS_IT_TALOSCONFIG="$WORK/talosconfig"

cleanup() {
  if [ -n "${KEEP:-}" ]; then
    echo "Cluster kept. Use it with:"
    echo "  ./bin/skopos --talosconfig $SKOPOS_IT_TALOSCONFIG"
    echo "Destroy it with:"
    echo "  talosctl cluster destroy --name $NAME"
    return
  fi
  talosctl cluster destroy --name "$NAME" || true
  rm -rf "$WORK"
}
trap cleanup EXIT

talosctl cluster create \
  --name "$NAME" \
  --talosconfig "$SKOPOS_IT_TALOSCONFIG" \
  --skip-kubeconfig \
  --wait-timeout 15m

go test -tags integration -count=1 -v -run Integration ./internal/talos/live/
```

- [ ] **Step 2: Add the Makefile target.** Add `integration` to the `.PHONY` line and append:

```makefile
# Needs Docker and talosctl. Creates and destroys a two-node Talos cluster.
integration:
	hack/integration.sh
```

- [ ] **Step 3: Create `internal/talos/live/integration_test.go`**

```go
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
			up := false
			for _, l := range net.Links {
				up = up || l.Up
			}
			if !up {
				t.Errorf("no link is up: %+v", net.Links)
			}

			d, err := r.Disks(ctx, name, n.ID)
			if err != nil {
				t.Fatal(err)
			}
			noNulls(t, "disks", d)
			t.Logf("disks: %+v", d)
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
```

- [ ] **Step 4: Run it**

Run: `make integration`
Expected: the cluster is created, the tests run, the cluster is destroyed. On the first run, expect some tests to fail: this is where the plan meets the real API.

- [ ] **Step 5: Fix what the real cluster contradicts.** For each failure, decide whether the reader or the test's expectation is wrong, by looking at the real values the test logged (`t.Logf`) and at the reference document. Fix the reader when it mishandles real data; change an expectation only when the cluster legitimately differs from it (for example, hardware fields that are empty in a container), and say why in a comment. Likely points, from the reference's UNVERIFIED list:

- the kubelet version route on a Talos 1.9 cluster (`KubeletStatus` does not exist there);
- which mount-status resource a 1.9 cluster serves, and whether mounts get a filesystem type;
- whether dmesg records end in a newline;
- whether the Docker endpoint can forward requests to the worker node;
- whether `cluster.Info` gives a cluster name on 1.9;
- hardware information inside containers.

Use `KEEP=1 hack/integration.sh` to keep the cluster while iterating, then run the tests alone with the printed `SKOPOS_IT_TALOSCONFIG`, and destroy the cluster when done. Repeat until `make integration` passes from scratch.

- [ ] **Step 6: Check the whole application against the cluster**

```bash
KEEP=1 hack/integration.sh        # prints the talosconfig path
make build
./bin/skopos --talosconfig <printed path> --listen 127.0.0.1:18080 &
SERVER=$!
sleep 2
curl -s http://127.0.0.1:18080/api/v1/contexts
curl -s "http://127.0.0.1:18080/api/v1/contexts/<context>/cluster" | head -c 600
kill $SERVER
talosctl cluster destroy --name skopos-it
```

Expected: the context list, then a cluster with two nodes and no `error` field.

- [ ] **Step 7: Run every check**

Run: `gofmt -l . ; make lint && make test && make build`
Expected: no gofmt output; everything passes (the integration tests are excluded from `make test` by their build tag)

- [ ] **Step 8: Commit**

```bash
git add hack Makefile internal/talos/live
git commit -m "test(live): add integration tests against a Docker Talos cluster"
```

If Step 5 changed files outside `internal/talos/live`, add them to the same commit. In the commit body, list each thing the real cluster contradicted and how it was resolved.

---

## Done when

- `make lint`, `make test`, `make build` and `make integration` all succeed.
- `./bin/skopos` with a real talosconfig shows, in a browser: the fleet with real nodes, a node's six tabs with real data and live logs, and the etcd screen.
- `./bin/skopos --demo` still works as before.
- `go.mod` requires only the Talos client module and what it needs.
- Nothing in `internal/talos/live` writes to disk, reads the machine config, or uses a resource that needs more than `os:reader`.

## Known limits after this plan

- No login: Skopos serves a real cluster only on a loopback address.
- The first fleet request for a node takes 250 ms longer than later ones, to measure CPU.
- Dmesg replays its whole buffer on every connection; the Talos API has no tail option for it.
- Compatibility with Talos versions other than the one in the integration cluster (the installed `talosctl`'s version) is by design, not by test.
- With discovery disabled and no `nodes` in the talosconfig context, only the endpoints are shown.
- The request log still does not record requests rejected before identification (carried over from the backend review).

## Changes made after the integration run and the security review

Applied on top of the task text above, so the code differs from this plan in
these places. The commit `test(live): add integration tests against a Docker
Talos cluster` lists what the real cluster contradicted; in short:

- **Kubelet version before Talos 1.14.** The "Design decisions" table says it
  comes from the image of the `kubelet` container. That does not work: the
  container list of the system namespace has only `apid` and `trustd`. The
  fallback reads the image list of the system namespace and reports the
  kubelet tag when exactly one kubelet version is present.
- **Unsupported resource types.** A node answers a resource type it does not
  have with `PermissionDenied "resource type ... is not supported"`.
  Discovery falls back to the talosconfig only for that message or
  `Unimplemented`; any other `PermissionDenied` is an error.
- **Endpoints as node addresses.** A talosconfig endpoint may carry a port,
  which Talos rejects as a node target. The port is stripped.
- **Link state.** A link whose operational state is unknown but has carrier
  (`lo`, tunnel devices) counts as up.
- **`hack/integration.sh`** sets `DOCKER_HOST` from the current Docker context
  when it is unset, because `talosctl` ignores Docker contexts.

Security review of the loopback rule added two things:

- **Access token per launch.** With a real cluster, Skopos generates a random
  token at start and prints a URL that carries it. The first visit sets a
  session cookie and redirects to the clean URL; requests without the token
  or cookie get 401. Listening on loopback keeps other machines out but not
  other users or programs on the same machine. Demo mode has no token.
  Code: `internal/api/token.go`.
- **The loopback rule checks the bound address.** `api.IsLoopback` (Task 8)
  is gone; `cmd/skopos/main.go` checks the address the listener actually
  bound, so a host name that resolves elsewhere cannot pass.

With the token, the manual checks in Task 9 Step 6 need the cookie: open the
printed URL once with `curl -c jar`, then pass `-b jar`.

## Still unverified after the integration run

- **`os:reader`.** The integration cluster's credential is `os:admin`.
  Reader compatibility rests on the Talos role table and on not using
  sensitive resources.
- **Real hardware.** In Docker there are no block devices, no SMBIOS
  information and no mount-status entries, so disks, the mount filesystem
  type and hardware fields were never seen with real values. The mounts list
  shows one row per bind mount there.
- **Not exercised:** a node that is down, a cluster with discovery disabled,
  several etcd members, an endpoint that cannot forward, a real permission
  denial, and opening a stream against a node that hangs.
- **Kubelet version before Talos 1.14** is empty when two kubelet images are
  cached (just after a Kubernetes upgrade), and uses an RPC that Talos
  deprecates for removal in v1.18.

## Changes made after the code review

The values in "Design decisions" and the task text above are superseded here:

- **Omni contexts are left out.** A talosconfig context with Omni (SideroV1)
  authentication makes the Talos client write key files and open a browser.
  Such contexts are hidden, never get a client, and are listed in a warning
  at start.
- **Timeouts.** Discovery and etcd calls each have a 3-second limit; other
  node calls keep 5 seconds. The worst case for any request stays below the
  handler's 10 seconds, so a node that hangs gives partial results, not a 504.
- **etcd member list.** All candidates are asked at once and the first answer
  is used.
- **CPU usage.** The reader keeps each node's last sample, its time and its
  ratio. A sample younger than one second is reused (two browser tabs no
  longer spoil each other's measurement); one older than a minute is ignored.
- **Discovery.** Concurrent requests share one member-list call; nodes are
  deduplicated by ID.
- **Kubelet version before Talos 1.14** is cached per node for five minutes.
- **etcd alarms.** A failed alarm query is reported (`alarmsError`) and shown
  as a warning, instead of looking like "no alarms".
- **Startup.** A null context in the talosconfig, missing endpoints or
  unreadable credentials in the default context are startup errors.
- **Allowed hosts** are computed from the address actually bound, so the
  printed URL always works; the token redirect keeps the path escaped.
- **`hack/integration.sh`** fails if `~/.talos/config` changed while the test
  cluster was created.

Left as known limits: a client created after `Close` is not closed; the
session cookie is not scoped by port, so another HTTP server on the same host
that the browser visits could see it; titles show the node ID while a node
page loads; no gRPC keepalive, so a silently dead connection may leave a log
stream idle rather than failed; contexts with basic auth were not examined.
