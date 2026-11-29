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
- Be ready to grow into write actions and login without restructuring: the
  seams exist in v1, the features do not (see "Extension seams").
- Be easy to contribute to, for people writing code by hand and for people
  working with AI coding tools (see "Contributor experience").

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
cmd/skopos/          main: flags, start server, open browser
internal/talos/      connection from talosconfig, node discovery, queries
internal/talos/fake/ in-memory implementation with fixture data (tests, demo)
internal/api/        HTTP handlers, JSON types, SSE streaming, middleware
web/                 React + Vite + TypeScript; build output in web/dist,
                     embedded in the binary with go:embed
  src/app/           router, layout, providers
  src/api/           typed API client and types
  src/features/      one folder per screen: fleet/, node/, etcd/
  src/components/    design system components
docs/                specs, architecture notes
```

The code is organised in vertical slices. Adding a screen touches exactly
three places: one query in `internal/talos`, one handler in `internal/api`,
one folder in `web/src/features`. Nothing else needs to change.

### Backend

- **Credentials**: `talosconfig` is resolved the same way `talosctl` does it:
  `--talosconfig` flag, then `TALOSCONFIG` env var, then `~/.talos/config`.
- **Context**: `--context` flag sets the default; the UI can switch between the
  contexts in the file.
- **Listen address**: `127.0.0.1:8080` by default. With a real cluster, a
  non-loopback address is refused until login exists.
- **Access token**: with a real cluster, every start generates a random token
  and prints a URL carrying it; requests without the token (or the session
  cookie set on the first visit) are rejected. Loopback keeps other machines
  out, not other users of the same machine. Demo mode has no token. This was
  added after the first security review; the original design had no
  authentication in local mode.
- **Node discovery**: cluster `Members` resource. If discovery is disabled in
  the cluster, fall back to the nodes and endpoints listed in the `talosconfig`
  context.
- **Security boundary**: `internal/talos` exposes only the specific queries the
  UI needs. There is no generic "read any resource" route.
- **Host and Origin check**: requests whose `Host` header is not the listen
  address (or an explicitly allowed one) are rejected. This blocks DNS
  rebinding, where a malicious web page reads a server on `localhost`.
- **Demo mode**: `skopos --demo` serves the fake Talos layer instead of a real
  cluster. It needs no cluster and no credentials. It is used for frontend
  development, screenshots, and trying the project out.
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

Stateless and versioned; the context is part of the path. All responses are
JSON except the two SSE streams. Errors use one envelope everywhere:
`{"error": {"code": "...", "message": "..."}}`.

```
GET /api/v1/session                                      identity + permissions
GET /api/v1/contexts
GET /api/v1/contexts/{ctx}/cluster                       summary + node list
GET /api/v1/contexts/{ctx}/etcd
GET /api/v1/contexts/{ctx}/nodes/{node}                  overview
GET /api/v1/contexts/{ctx}/nodes/{node}/services
GET /api/v1/contexts/{ctx}/nodes/{node}/network
GET /api/v1/contexts/{ctx}/nodes/{node}/disks
GET /api/v1/contexts/{ctx}/nodes/{node}/logs/{service}   SSE
GET /api/v1/contexts/{ctx}/nodes/{node}/dmesg            SSE
```

`{ctx}`, `{node}` and `{service}` are validated against the talosconfig
contexts, the discovered node list and the node's service list respectively
before any Talos call is made.

## Extension seams (write actions and login)

v1 ships no login and no write action. It ships the places where they plug in,
so adding them later is additive. Each seam below is small and is exercised by
v1 code, so it cannot rot unnoticed.

- **Identity in every request.** A middleware resolves the caller's identity
  and puts it in the request context. In v1 there is one resolver, which
  returns a fixed local identity. Login (OIDC, or headers from a proxy such as
  oauth2-proxy) is a second resolver; handlers do not change.
- **Permission declared per route.** Each route is registered with the
  permission it requires. The levels mirror Talos roles: `read` (`os:reader`),
  `operate` (`os:operator`), `admin` (`os:admin`). One middleware enforces
  them. In v1 every route is `read` and the local identity holds `read`.
- **Session endpoint.** `GET /api/v1/session` returns the identity and its
  permissions. The frontend reads it once and uses it to decide what to show.
  Action buttons added later are hidden for callers without the permission;
  the backend check remains the real enforcement.
- **Talos layer split by capability.** `internal/talos` exposes a `Reader`
  interface in v1. Write operations go in a separate `Operator` interface, so
  a read-only deployment cannot reach them even by mistake.
- **Request log with identity.** Every request is logged with `log/slog`,
  including the identity. When write actions arrive, this is the audit trail.
- **Versioned API and one error envelope.** `/api/v1` and the shared error
  format let the API evolve without breaking the UI or third-party clients.

Rules that write actions must follow when they are added (recorded now so the
design is not rediscovered later):

- Mutations use `POST` and require a CSRF defence in addition to the Host and
  Origin check.
- Outside `localhost`, write actions require login. There is no anonymous
  write mode.
- Destructive actions require explicit confirmation naming the target node.

Deliberately not built in v1: user store, sessions, OIDC client, role
management UI, audit storage.

## Contributor experience

The aim is that a newcomer, with or without AI tooling, can make a first
change in under an hour.

- **One command per task**, in a `Makefile`: `make dev` (backend and frontend
  with hot reload), `make test`, `make lint`, `make build`.
- **No cluster needed to contribute.** `make dev` runs in demo mode by
  default. A real cluster is only needed for the integration test.
- **`CONTRIBUTING.md`** covers setup, the vertical-slice recipe ("how to add a
  screen"), commit and PR conventions, and how to run each kind of test.
- **`AGENTS.md`** gives AI coding tools the same information in the form they
  read: architecture map, commands, conventions, and the rules that must not
  be broken (no machine config, no generic resource route, every route
  declares a permission). `CLAUDE.md` points to it.
- **AI-assisted contributions are welcome** under the same bar as any other:
  the author understands the change, has run it, and the tests pass.
- **CI on every PR**: Go and TypeScript lint, type check, unit tests, build.
  The integration test runs on `main` and on release.
- **Repository hygiene**: `README.md` with screenshots and a one-line install,
  `CODE_OF_CONDUCT.md`, `SECURITY.md`, issue and PR templates, issues labelled
  `good first issue`. No CLA.
- **Small files with one purpose.** One handler per file, one feature per
  folder. This is easier to review and easier for AI tools to edit correctly.

## Error handling

- Every per-node query has its own timeout. The cluster endpoint returns what
  it collected plus a per-node error for each node that failed (partial
  results, HTTP 200).
- Invalid credentials or an unreachable endpoint produce a clear error in the
  UI naming the context and the cause, not an empty screen.
- SSE streams reconnect automatically when the connection drops.

## Testing

- **Backend**: handlers are tested against the fake implementation of the
  `internal/talos` layer (the same one demo mode uses): partial failure,
  timeout, JSON shape. Middleware tests cover the Host check and permission
  enforcement, including a route that requires a permission the caller lacks.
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
