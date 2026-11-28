# Skopos — design spec (v1)

Date: 2026-11-28
Status: approved design, pending implementation plan

## Summary

Skopos is an open-source web console for Talos Linux. It points at an existing
`talosconfig` and shows the fleet of nodes in a cluster: versions, health,
services, logs, network, disks and etcd.

The name is Greek (σκοπός, "watcher, lookout"), in line with the ecosystem
(Talos, Sidero, Kubernetes). The project is not affiliated with Sidero Labs and
does not use "Talos" in its name.

- Binary and command: `skopos`
- Tagline: "Skopos — web console for Talos Linux"
- License: Apache-2.0
- Language of all code, docs, UI text and commits: English

## Goals

- Give a fleet-level view that `talosctl dashboard` (one node at a time, TUI)
  does not.
- Install and run with zero configuration: one binary, reads the user's
  existing `talosconfig`, opens in the browser.
- Be safe to try: v1 changes nothing in the cluster.
- Be a product people want to use and contribute to: polished UI, simple
  install, clear docs.

## Non-goals (v1)

- Any action that changes the cluster: reboot, service restart, upgrade,
  apply-config, reset, bootstrap.
- Displaying the machine config. It contains secrets (CA keys, tokens) and is
  never read or returned by the backend.
- Kubernetes workloads (pods, deployments). No `kubeconfig` is used.
- Aggregated multi-cluster view. One cluster (talosconfig context) at a time.
- Built-in authentication, in-cluster deployment, Helm chart (phase 2).
- Process list, historical metrics charts.

## Roadmap after v1

1. Phase 2: deployed mode. Docker image and Helm chart, Talos credentials with
   the `os:reader` role, login delegated to a proxy in front (e.g.
   oauth2-proxy).
2. Safe actions: reboot, service restart, with confirmation.
3. Full management: upgrade, apply-config with diff, reset.

v1 must not block these: the only differences between local and deployed mode
are where credentials come from and which address the server listens on.

## Architecture

```
browser ──HTTP/JSON + SSE──▶ skopos (Go) ──gRPC + mTLS──▶ Talos API
                              └─ serves the embedded React UI
```

One Go binary. The backend queries the Talos API using the official client
(`github.com/siderolabs/talos/pkg/machinery/client`), aggregates results across
nodes, and returns JSON shaped for each screen. The frontend never sees the
Talos API, so the UI is independent of Talos API versions and sensitive
resources cannot leak.

### Repository layout

```
cmd/skopos/        main: flags, start server, open browser
internal/talos/    connection from talosconfig, node discovery, queries
internal/api/      HTTP handlers, JSON types, SSE streaming
web/               React + Vite + TypeScript; build output in web/dist,
                   embedded in the binary with go:embed
```

### Backend

- **Credentials**: `talosconfig` is resolved the same way `talosctl` does it:
  `--talosconfig` flag, then `TALOSCONFIG` env var, then `~/.talos/config`.
- **Context**: `--context` flag sets the default; the UI can switch between the
  contexts in the file.
- **Listen address**: `127.0.0.1:8080` by default. Any other address requires
  an explicit `--listen`.
- **Node discovery**: cluster `Members` resource. If discovery is disabled in
  the cluster, fall back to the nodes and endpoints listed in the `talosconfig`
  context.
- **Security boundary**: `internal/talos` exposes only the specific queries the
  UI needs. There is no generic "read any resource" route.
- **Data freshness**: the backend queries Talos on each request. The frontend
  polls every few seconds. Watch-based updates can replace polling per screen
  later without changing the architecture.

### Frontend

- React, Vite, TypeScript.
- React Router for navigation.
- TanStack Query for fetching, caching and periodic refetch.
- Visual components and tokens come from the Skopos design system (being
  created separately in Claude Design; consumed when frontend work starts).
- API types are hand-written TypeScript mirroring the Go structs. If they
  drift, generate them from a spec.
- Development: Vite dev server proxies `/api` to the Go backend.

### Distribution

GoReleaser: binaries on GitHub Releases, Homebrew tap, Docker image.

## Screens

### 1. Fleet (home)

- Header: cluster name, node count per role, Talos versions in use, etcd
  health.
- Node table: hostname, role, IP, Talos version, kubelet version, stage and
  readiness, CPU and memory usage, uptime. Filtering and sorting happen in the
  browser.
- An unreachable node stays in the table, marked unreachable with its error.

### 2. Node detail (tabs)

- **Overview**: hardware, machine status, unmet conditions.
- **Services**: list with state and health.
- **Logs**: service selector, live stream, follow and pause.
- **Dmesg**: kernel log stream.
- **Network**: addresses, links, routes.
- **Disks**: disks and mounts.

### 3. Etcd

Members, leader, database size, alarms.

### 4. Context switcher

In the header; lists the contexts in the `talosconfig`.

## HTTP API

Stateless; the context is part of the path. All responses are JSON except the
two SSE streams.

```
GET /api/contexts
GET /api/contexts/{ctx}/cluster                       summary + node list
GET /api/contexts/{ctx}/etcd
GET /api/contexts/{ctx}/nodes/{node}                  overview
GET /api/contexts/{ctx}/nodes/{node}/services
GET /api/contexts/{ctx}/nodes/{node}/network
GET /api/contexts/{ctx}/nodes/{node}/disks
GET /api/contexts/{ctx}/nodes/{node}/logs/{service}   SSE
GET /api/contexts/{ctx}/nodes/{node}/dmesg            SSE
```

`{ctx}`, `{node}` and `{service}` are validated against the talosconfig
contexts, the discovered node list and the node's service list respectively
before any Talos call is made.

## Error handling

- Every per-node query has its own timeout. The cluster endpoint returns what
  it collected plus a per-node error for each node that failed (partial
  results, HTTP 200).
- Invalid credentials or an unreachable endpoint produce a clear error in the
  UI naming the context and the cause, not an empty screen.
- SSE streams reconnect automatically when the connection drops.

## Testing

- **Backend**: handlers are tested against a fake implementation of the
  `internal/talos` layer: partial failure, timeout, JSON shape.
- **Integration**: a CI smoke test creates a real cluster with
  `talosctl cluster create` (Docker) and checks that the cluster endpoint and
  log streaming respond.
- **Frontend**: tests for the parts with logic (filtering, sorting, error
  states). Browser end-to-end tests are deferred until the UI stabilizes.

## Open items

- Domain, npm, Homebrew and trademark availability for "Skopos" have not been
  checked (only GitHub name collisions were).
- Minimum supported Talos version is to be decided during implementation,
  based on what the integration test covers.
