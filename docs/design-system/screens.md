# Screens

How each Skopos screen is laid out with the design system. Scope follows the v1 spec: read-only, one talosconfig context at a time. Every screen lives inside `AppShell` and starts with `PageHeader`. The live reference screens (*ScreenClusterOverview*, *ScreenNodeDetail*) are in the Claude Design version of this system.

## Shell

```
┌ sidebar (sidebar-w) ┬ top bar (topbar-h): ContextSwitcher (talosconfig contexts) · cluster StatusBadge · ─── · search ⌘K · theme ┐
│ ● skopos            ├────────────────────────────────────────────────────────────────────────────────────────────────────────────┤
│ CLUSTER             │ main (bg-100, scrolls) — max content-max, padding space-6, gap space-6                                     │
│  Fleet          (1) │   PageHeader: crumbs / title + StatusBadge / description "a · b · c" / actions                             │
│  etcd               │   Alerts (0–2): unreachable nodes, etcd alarms, connection errors                                         │
│                     │   .sk-grid--4 of Metric (Fleet, etcd)                                                                     │
│                     │   content: DataTable in Card flush, or Tabs (node detail)                                                 │
│ skopos v0.1.0       │                                                                                                           │
│ demo mode           │                                                                                                           │
└─────────────────────┴───────────────────────────────────────────────────────────────────────────────────────────────────────────┘
```

- Sidebar, v1: section **Cluster** with *Fleet* (`Server`) and *etcd* (`Database`). Nav badge on Fleet = number of nodes not ready or unreachable (danger). Footer: version, and `demo mode` as an `info` Badge when the backend runs with `--demo`.
- Top bar: `ContextSwitcher` (kind "Context") lists contexts from `GET /api/v1/contexts`; switching changes the `:ctx` route param. Cluster `StatusBadge` reflects the aggregated health from the cluster endpoint.
- Hide controls the session cannot use (`GET /api/v1/session` permissions). In v1 everything is `read`, so no action buttons that mutate the cluster exist.

## Routes

| Route | Screen | API |
| --- | --- | --- |
| `/` | Redirect to the default context's Fleet | `GET /contexts` |
| `/c/:ctx` | Fleet (home) | `GET /contexts/{ctx}/cluster` |
| `/c/:ctx/nodes/:node/:tab?` | Node detail | `GET /contexts/{ctx}/nodes/{node}[/services|/network|/disks]`, SSE `/logs/{service}`, `/dmesg` |
| `/c/:ctx/etcd` | etcd | `GET /contexts/{ctx}/etcd` |

Tab, filters, sort and search live in the URL (`?role=worker&sort=cpu`), so reload and links keep the view.

## 1. Fleet (home)

- **PageHeader:** crumbs `Contexts › <ctx>`, title = cluster name, `StatusBadge` (Healthy / Degraded), description `Talos v1.9.2 · Kubernetes v1.32.1 · 3 control plane · 3 workers`. No mutating actions in v1.
- **Alerts:** one `danger` Alert per unreachable node group ("2 nodes unreachable") with the error from the per-node error list; partial results still render.
- **Metrics** (`.sk-grid--4`): Nodes ready `5/6`; Talos versions in use (`v1.9.2`, foot "2 versions" when mixed, as `warn`); etcd (`3/3`, foot `StatusBadge` "quorum ok · leader cp-01"); Cluster CPU or Memory with sparkline from recent polls.
- **Node table** (`Card flush` + `DataTable`), columns: Hostname (`primary`), Role (`Badge beacon` controlplane / `outline` worker), Status (`StatusBadge` from stage + readiness; `Unreachable` → danger with the error in a tooltip), IP (`mono`), Talos (`mono`), Kubelet (`mono`), CPU (`num`), Memory (`num`), Uptime (`num`). Row click → node detail. Filter input and role/status Selects in the card `actions`; sorting by clicking headers; all client-side.
- Unreachable nodes stay in the table with "—" in metric columns.

## 2. Node detail

- **PageHeader:** crumbs `<ctx> › Fleet › <hostname>`, title = hostname, `StatusBadge` = stage, description `controlplane · 10.20.0.13 · Talos v1.9.2`.
- **Meters** (`.sk-grid--4`, each in a Card): CPU, Memory (`display` "21.1 / 32 GiB"), EPHEMERAL, STATE.
- **Tabs** (spec order): Overview · Services (`count`) · Logs · Dmesg · Network · Disks.
  - **Overview:** `.sk-grid--main-aside`. Main: Card "System" with `KeyValue` (hostname, machine type, Talos, kernel, install disk, uptime, mono where copyable) and Card "Hardware" (CPU model/cores, memory, product). Aside: Card "Unmet conditions" listing each as an `Alert warn`, or "All conditions met" in `ink-300`.
  - **Services:** `DataTable` — Service (`mono`), State (`StatusBadge`), Health (`StatusBadge` Healthy/Unhealthy/Unknown), Last message (`ink-200`, truncated with tooltip). Row click opens the Logs tab with that service selected.
  - **Logs:** `LogViewer` full width, height `calc(100vh - 360px)`; `toolbar` = service `Select` + filter `Input search` (drives `highlight`). Follow/Pause per spec; SSE reconnects automatically and shows a `Badge info` "Reconnecting…" in the toolbar meanwhile.
  - **Dmesg:** same `LogViewer`, title `<node> · dmesg`, no service select.
  - **Network:** three Cards stacked — Addresses, Links (name, state `StatusBadge` up/down, MAC mono, MTU num), Routes (destination, gateway, interface, metric) — each a `DataTable`.
  - **Disks:** Card "Disks" (`DataTable`: device mono, model, size num, type, system disk Badge) and Card "Mounts" (mount point mono, filesystem, `Meter` usage in the cell).

## 3. etcd

- **PageHeader:** title "etcd", `StatusBadge` (Healthy / Degraded when quorum is at risk / Failed), description `3 members · leader cp-01`.
- **Alerts:** one per active alarm (`NOSPACE`, `CORRUPT`) in `danger`.
- **Metrics:** Members `3/3`, Leader (`mono`), DB size (`MB`, sparkline), Raft index/revision (`mono`).
- **Members table:** Member ID (`mono`), Node (`primary`, links to node detail), Role (leader `Badge beacon`, learner `Badge info`, follower `outline`), Status (`StatusBadge`), DB size (`num`), Raft term (`num`).

## States (all screens)

- **Loading:** skeleton blocks in `bg-300` shaped like the content; never a full-page spinner after first load.
- **Empty:** short `ink-300` text in the card (`DataTable empty`).
- **Errors:** invalid credentials or unreachable endpoint → `Alert danger` naming the context and cause (API `error.message` in mono) with *Try again*; never an empty screen.
- **Freshness:** card subtitle "Updated 4s ago" in `ink-300`, driven by TanStack Query `dataUpdatedAt`.
- **Shortcuts:** `⌘K`/`Ctrl K` search nodes; `g f` Fleet, `g e` etcd; `Esc` closes overlays.

## Later phases (designed, not in v1)

From the roadmap: reboot and service restart (secondary Button in PageHeader / row menu → `ConfirmDialog`; typed confirmation for control plane nodes), upgrade (plan screen with per-node `Meter` and `LogViewer`), apply-config with diff (`CodeBlock` + editor, mode select), reset (`ConfirmDialog` with typed node name, `danger`). Machine config is never displayed raw; any future config view shows only server-redacted content.

## Feature folder pattern

```
web/src/features/fleet/   FleetPage.tsx, NodeTable.tsx, useCluster.ts, fleet.test.ts
web/src/features/node/    NodePage.tsx, tabs/OverviewTab.tsx, ServicesTab.tsx, LogsTab.tsx, DmesgTab.tsx, NetworkTab.tsx, DisksTab.tsx
web/src/features/etcd/    EtcdPage.tsx, MembersTable.tsx, useEtcd.ts
web/src/app/              Shell.tsx (the single AppShell), routes.tsx, providers.tsx
web/src/i18n/en.ts        every UI string
```
