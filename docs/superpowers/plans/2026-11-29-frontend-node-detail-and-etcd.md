# Skopos Frontend: Node Detail and etcd Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Complete the v1 UI in demo mode: the node detail screen with its six tabs (including live logs and dmesg), the etcd screen, and the shared loading, error and freshness behaviour.

**Architecture:** Same as plan 3a. Each screen is a folder under `web/src/features`, composed only from design-system components, reading `/api/v1` through TanStack Query hooks. Log and dmesg tabs read the Server-Sent Event streams with the browser's `EventSource`. Decisions that can be wrong (etcd health, log buffer handling) are pure functions with tests. Loading and error handling for every query goes through one component, `QueryState`.

**Tech Stack:** React 19, React Router 7, TanStack Query 5, lucide-react, Vite 8, TypeScript 7, Vitest 4 (already installed; this plan adds no dependencies).

**Spec:** `docs/superpowers/specs/2026-11-28-skopos-design.md`
**Design system (read before any task):** `docs/design-system/README.md`, `docs/design-system/screens.md`, `AGENTS.md`
**Previous plan:** `docs/superpowers/plans/2026-11-29-frontend-shell-and-fleet.md` (see its last two sections for what changed after review)

**Conventions for every task**

- Commands run from the repository root. Work on a branch named `frontend-node-etcd`.
- Commit messages are exactly as given. Do not add co-author trailers or any tool attribution.
- Frontend rules from `AGENTS.md` apply: only design-system components and `sk-*` classes; no hex colors, font names or pixel sizes in `web/src/app` or `web/src/features`; state only through `StatusBadge`; every user-visible string in `web/src/i18n/en.ts`.
- Where a step says "replace the contents of" a file, the listing is the whole new file.
- The code here was written without running it. If something fails to type-check because of a mistake in this plan, make the smallest fix that keeps the intent and report it.

---

## File map

| File | Responsibility |
|---|---|
| `web/src/i18n/en.ts` | New strings for node, etcd, shared states |
| `web/src/api/types.ts`, `queries.ts` | Types and hooks for node, services, network, disks, etcd; stream URLs |
| `web/src/app/paths.ts` | The one place that builds UI paths |
| `web/src/app/QueryState.tsx` | Loading skeleton, first-load error, refresh-failed alert, for any query |
| `web/src/app/ErrorBoundary.tsx` | Keeps a crashing page from blanking the app |
| `web/src/app/UpdatedAgo.tsx` | "Updated 4s ago" |
| `web/src/app/Shell.tsx`, `routes.tsx` | Use the above; real routes for node and etcd |
| `web/src/components/primitives.tsx`, `data.tsx`, `web/src/styles/skopos.css`, `docs/design-system/components/*.md` | `Skeleton`; `Up`/`Down` status tones; `LogViewer` download button only when wired |
| `web/src/features/etcd/etcd.ts` (+ test), `EtcdPage.tsx` | etcd health and summary; the etcd screen |
| `web/src/features/fleet/FleetPage.tsx`, `fleet.ts`, `NodeTable.tsx` | etcd tile; uses `QueryState`, `UpdatedAgo`, `paths` |
| `web/src/lib/lineStream.ts` (+ test) | Log buffer cap, event decoding, clock formatting |
| `web/src/features/node/useLineStream.ts` | `EventSource` hook |
| `web/src/features/node/NodePage.tsx` | Header, meters, tabs |
| `web/src/features/node/tabs/*.tsx` | `OverviewTab`, `ServicesTab`, `NetworkTab`, `DisksTab`, `StreamPanel`, `LogsTab`, `DmesgTab` |

---

### Task 1: Strings, types, query hooks and paths

**Files:**
- Modify: `web/src/i18n/en.ts`, `web/src/api/types.ts`
- Replace: `web/src/api/queries.ts`
- Create: `web/src/app/paths.ts`

- [ ] **Step 1: Create the branch**

Run: `git switch -c frontend-node-etcd`

- [ ] **Step 2: Add strings.** In `web/src/i18n/en.ts`:

In `common`, add:

```ts
    reload: "Reload",
    updated: (seconds: number) =>
      seconds < 2 ? "Updated just now" : seconds < 60 ? `Updated ${seconds}s ago` : `Updated ${Math.floor(seconds / 60)}m ago`,
```

In `errors`, add:

```ts
    loadFailed: "Could not load this data",
    noContexts: "No contexts found in the talosconfig",
    pageCrashed: "This page hit an unexpected error",
```

In `fleet`, add:

```ts
    metricEtcd: "etcd members",
```

After the `fleet` section (before the final `};`), add two sections:

```ts
  node: {
    unreachableTitle: (node: string) => `Could not load node ${node}`,
    meterCpu: "CPU",
    meterMemory: "Memory",
    meterEphemeral: "EPHEMERAL",
    meterState: "STATE",
    tabOverview: "Overview",
    tabServices: "Services",
    tabLogs: "Logs",
    tabDmesg: "Dmesg",
    tabNetwork: "Network",
    tabDisks: "Disks",
    system: "System",
    hardware: "Hardware",
    conditions: "Unmet conditions",
    conditionsMet: "All conditions met.",
    kvHostname: "Hostname",
    kvRole: "Role",
    kvStage: "Stage",
    kvTalos: "Talos",
    kvKubelet: "Kubelet",
    kvAddresses: "Addresses",
    kvUptime: "Uptime",
    kvManufacturer: "Manufacturer",
    kvProduct: "Product",
    kvCpu: "CPU",
    kvCores: "Cores",
    kvMemory: "Memory",
    colService: "Service",
    colState: "State",
    colHealth: "Health",
    servicesEmpty: "No services reported.",
    logsService: "Service",
    logsHighlight: "Highlight text",
    logsHighlightPlaceholder: "Highlight",
    streamTitle: (node: string, source: string) => `${node} · ${source}`,
    streamReconnecting: "Reconnecting…",
    streamFailed: "Stream unavailable",
    dmesg: "dmesg",
    addresses: "Addresses",
    links: "Links",
    routes: "Routes",
    colInterface: "Interface",
    colAddress: "Address",
    colLink: "Link",
    colMac: "MAC",
    colMtu: "MTU",
    colDestination: "Destination",
    colGateway: "Gateway",
    colMetric: "Metric",
    disks: "Disks",
    mounts: "Mounts",
    colDevice: "Device",
    colModel: "Model",
    colType: "Type",
    colSize: "Size",
    colMountPoint: "Mount point",
    colSource: "Source",
    colFilesystem: "Filesystem",
    colUsage: "Usage",
    used: "Used",
  },
  etcd: {
    title: "etcd",
    members: (n: number) => (n === 1 ? "1 member" : `${n} members`),
    leader: (hostname: string) => `leader ${hostname}`,
    noLeader: "no leader",
    alarmTitle: (alarm: string) => `etcd alarm: ${alarm}`,
    metricMembers: "Members",
    metricLeader: "Leader",
    metricDbSize: "Database size",
    tableTitle: "Members",
    colId: "Member ID",
    colNode: "Node",
    colRole: "Role",
    colStatus: "Status",
    colDbSize: "DB size",
    roleLeader: "Leader",
    roleLearner: "Learner",
    roleFollower: "Follower",
  },
```

- [ ] **Step 3: Add types.** Append to `web/src/api/types.ts` (these mirror `internal/talos/types.go`):

```ts
export type Hardware = {
  manufacturer: string;
  productName: string;
  cpuModel: string;
  cpuCores: number;
};

export type Condition = {
  name: string;
  reason: string;
};

export type NodeOverview = Node & {
  hardware: Hardware;
  unmetConditions: Condition[];
};

export type Service = {
  id: string;
  state: string;
  health: "healthy" | "unhealthy" | "unknown";
};

export type Address = { interface: string; address: string };
export type Link = { name: string; mac: string; mtu: number; up: boolean };
export type Route = { destination: string; gateway: string; interface: string; metric: number };

export type Network = {
  addresses: Address[];
  links: Link[];
  routes: Route[];
};

export type Disk = { device: string; model: string; type: string; sizeBytes: number };

export type Mount = {
  source: string;
  target: string;
  filesystem: string;
  sizeBytes: number;
  availableBytes: number;
};

export type Disks = {
  disks: Disk[];
  mounts: Mount[];
};

export type EtcdMember = {
  hostname: string;
  id: string;
  leader: boolean;
  learner: boolean;
  dbSizeBytes: number;
  /** Set when the member could not be queried. */
  error?: string;
};

export type Etcd = {
  members: EtcdMember[];
  alarms: string[];
};
```

- [ ] **Step 4: Replace the contents of `web/src/api/queries.ts` with:**

```ts
import { useQuery } from "@tanstack/react-query";
import { getJSON } from "./client";
import type { Cluster, ContextList, Disks, Etcd, Network, NodeOverview, Service, Session } from "./types";

/** How often live data is refetched. */
const REFRESH_MS = 5000;

const enc = encodeURIComponent;
const contextBase = (ctx: string) => `/contexts/${enc(ctx)}`;
const nodeBase = (ctx: string, node: string) => `${contextBase(ctx)}/nodes/${enc(node)}`;

/** A query for live data: refetched on an interval, skipped until its path parameters exist. */
function useLive<T>(key: string[], path: string) {
  return useQuery({
    queryKey: key,
    queryFn: () => getJSON<T>(path),
    refetchInterval: REFRESH_MS,
    enabled: key.every((part) => part !== ""),
  });
}

export function useSession() {
  return useQuery({ queryKey: ["session"], queryFn: () => getJSON<Session>("/session"), staleTime: Infinity });
}

export function useContexts() {
  return useQuery({ queryKey: ["contexts"], queryFn: () => getJSON<ContextList>("/contexts"), staleTime: Infinity });
}

export const useCluster = (ctx: string) => useLive<Cluster>(["cluster", ctx], `${contextBase(ctx)}/cluster`);
export const useEtcd = (ctx: string) => useLive<Etcd>(["etcd", ctx], `${contextBase(ctx)}/etcd`);
export const useNode = (ctx: string, node: string) => useLive<NodeOverview>(["node", ctx, node], nodeBase(ctx, node));
export const useServices = (ctx: string, node: string) =>
  useLive<Service[]>(["services", ctx, node], `${nodeBase(ctx, node)}/services`);
export const useNetwork = (ctx: string, node: string) =>
  useLive<Network>(["network", ctx, node], `${nodeBase(ctx, node)}/network`);
export const useDisks = (ctx: string, node: string) =>
  useLive<Disks>(["disks", ctx, node], `${nodeBase(ctx, node)}/disks`);

/** The Server-Sent Events URL for a node's kernel log or one of its services' logs. */
export function streamURL(ctx: string, node: string, source: "dmesg" | { service: string }): string {
  const tail = source === "dmesg" ? "dmesg" : `logs/${enc(source.service)}`;
  return `/api/v1${nodeBase(ctx, node)}/${tail}`;
}
```

- [ ] **Step 5: Create `web/src/app/paths.ts`**

```ts
/** The one place that builds UI paths, so route shapes are not repeated across screens. */
const enc = encodeURIComponent;

export const fleetPath = (ctx: string) => `/c/${enc(ctx)}`;
export const etcdPath = (ctx: string) => `${fleetPath(ctx)}/etcd`;
export const nodePath = (ctx: string, hostname: string, tab?: string) =>
  `${fleetPath(ctx)}/nodes/${enc(hostname)}${tab ? `/${tab}` : ""}`;
```

- [ ] **Step 6: Use the paths.** In `web/src/features/fleet/NodeTable.tsx`, delete the local `nodePath` constant and add `import { nodePath } from "../../app/paths";`. The local helper took a node; the shared one takes a hostname, so change both call sites from `nodePath(ctx, n)` to `nodePath(ctx, n.hostname)`.

In `web/src/app/Shell.tsx`, add `import { etcdPath, fleetPath } from "./paths";`, delete the line `const base = \`/c/${encodeURIComponent(ctx)}\`;`, and change:

- `onNavigate={(id) => navigate(id === "etcd" ? \`${base}/etcd\` : base)}` to `onNavigate={(id) => navigate(id === "etcd" ? etcdPath(ctx) : fleetPath(ctx))}`
- `onChange={(e) => navigate(\`/c/${encodeURIComponent(e.target.value)}\`)}` to `onChange={(e) => navigate(fleetPath(e.target.value))}`

- [ ] **Step 7: Type-check and test**

Run: `npm --prefix web run typecheck && npm --prefix web test`
Expected: no type errors; 27 tests pass

- [ ] **Step 8: Commit**

```bash
git add web/src
git commit -m "feat(web): add types, query hooks and paths for node and etcd"
```

---

### Task 2: Design system additions

Three small additions, made in the design system itself and documented there.

**Files:**
- Modify: `web/src/components/primitives.tsx`, `web/src/components/data.tsx`, `web/src/styles/skopos.css`, `docs/design-system/components/Badge.md`, `docs/design-system/components/LogViewer.md`
- Create: `docs/design-system/components/Skeleton.md`

- [ ] **Step 1: Status tones for network links.** In `web/src/components/primitives.tsx`, in `STATUS_TONE`, change the first line from

```ts
  Running: "ok", Ready: "ok", Healthy: "ok", Finished: "ok",
```

to

```ts
  Running: "ok", Ready: "ok", Healthy: "ok", Finished: "ok", Up: "ok",
```

and in the line that starts with `Failed: "danger"`, add `Down: "danger", ` immediately before `Unknown: "neutral"`.

- [ ] **Step 2: Skeleton component.** In `web/src/components/primitives.tsx`, add this immediately before the final `export { cx };` line:

```tsx
/* ---------- Skeleton ---------- */
/** Placeholder blocks shown while content loads for the first time. */
export function Skeleton({ rows = 3 }: { rows?: number }) {
  return (
    <div className="sk-stack" aria-busy="true" aria-label="Loading">
      {Array.from({ length: rows }, (_, i) => <div key={i} className="sk-skeleton" />)}
    </div>
  );
}

```

In `web/src/styles/skopos.css`, add this rule on the line after the `.sk-stack` rule:

```css
.sk-skeleton { height: var(--row-h); border-radius: var(--radius-md); background: var(--bg-300); }
```

- [ ] **Step 3: `LogViewer` shows the download button only when it does something.** In `web/src/components/data.tsx`:

Replace

```tsx
export type LogViewerProps = { title: string; lines: LogLine[]; height?: number | string; following?: boolean; onToggleFollow?: () => void; highlight?: string; toolbar?: React.ReactNode };
```

with

```tsx
export type LogViewerProps = { title: string; lines: LogLine[]; height?: number | string; following?: boolean; onToggleFollow?: () => void; onDownload?: () => void; highlight?: string; toolbar?: React.ReactNode };
```

Replace

```tsx
export function LogViewer({ title, lines, height = 320, following = true, onToggleFollow, highlight, toolbar }: LogViewerProps) {
```

with

```tsx
export function LogViewer({ title, lines, height = 320, following = true, onToggleFollow, onDownload, highlight, toolbar }: LogViewerProps) {
```

Replace

```tsx
        <Button size="sm" variant="ghost" iconOnly icon={<Download />} aria-label="Download logs" />
```

with

```tsx
        {onDownload && <Button size="sm" variant="ghost" iconOnly icon={<Download />} aria-label="Download logs" onClick={onDownload} />}
```

- [ ] **Step 4: Document.**

Create `docs/design-system/components/Skeleton.md`:

```markdown
Placeholder blocks shown while a view loads for the first time.

**Consumer provides:** `rows` (default 3).

- Use only for the first load. A refresh keeps the previous content on screen; never swap loaded content for a skeleton.
- Blocks are `row-h` tall on `bg-300`, stacked with `sk-stack`. No shimmer animation.
- Screens do not use it directly: `QueryState` (`web/src/app/QueryState.tsx`) renders it for any query.
```

In `docs/design-system/components/Badge.md`, replace `` `ok` Running/Ready/Healthy `` with `` `ok` Running/Ready/Healthy/Up `` and replace `Failed/NotReady/Stopped/Unreachable` with `Failed/NotReady/Stopped/Unreachable/Down`.

In `docs/design-system/components/LogViewer.md`, append this bullet to the list:

```markdown
- The download button appears only when `onDownload` is passed. Do not show a control that does nothing.
```

- [ ] **Step 5: Type-check and build**

Run: `npm --prefix web run build`
Expected: build succeeds

- [ ] **Step 6: Commit**

```bash
git add web/src/components web/src/styles/skopos.css docs/design-system/components
git commit -m "feat(design-system): add Skeleton, link status tones and optional log download"
```

---

### Task 3: Shared loading, error and freshness handling

Plan 3a handled loading and errors by hand in `FleetPage`. With six more
queries coming, that logic moves into one component.

**Files:**
- Create: `web/src/app/QueryState.tsx`, `web/src/app/ErrorBoundary.tsx`, `web/src/app/UpdatedAgo.tsx`
- Modify: `web/src/app/Shell.tsx`, `web/src/app/routes.tsx`

- [ ] **Step 1: Create `web/src/app/QueryState.tsx`**

```tsx
import type { ReactNode } from "react";
import type { UseQueryResult } from "@tanstack/react-query";
import { Alert, Button, Skeleton } from "../components";
import { t } from "../i18n/en";

type QueryStateProps<T> = {
  query: UseQueryResult<T, Error>;
  /** Title of the error shown when the first load fails. */
  errorTitle?: string;
  children: (data: T) => ReactNode;
};

/**
 * Renders a query's three states the same way everywhere:
 * - first load: skeleton;
 * - first load failed: the error, with a retry;
 * - loaded: the content. If a later refresh fails, the content stays, under an
 *   alert, because stale data with a warning beats an empty screen.
 */
export function QueryState<T>({ query, errorTitle = t.errors.loadFailed, children }: QueryStateProps<T>) {
  const retry = <Button size="sm" onClick={() => query.refetch()}>{t.common.tryAgain}</Button>;
  const cause = query.error ? <code className="sk-inline-code">{query.error.message}</code> : null;

  if (query.data === undefined) {
    if (!query.isError) return <Skeleton />;
    return <Alert tone="danger" title={errorTitle} actions={retry}>{cause}</Alert>;
  }
  return (
    <>
      {query.isError && <Alert tone="danger" title={t.errors.refreshFailed} actions={retry}>{cause}</Alert>}
      {children(query.data)}
    </>
  );
}
```

- [ ] **Step 2: Create `web/src/app/ErrorBoundary.tsx`**

```tsx
import { Component, type ReactNode } from "react";
import { Alert, Button } from "../components";
import { t } from "../i18n/en";

/**
 * Catches a render error in a page (for example an API response with an
 * unexpected shape) and shows it, instead of leaving the whole app blank.
 * The shell stays usable. Give it a `key` that changes on navigation so the
 * next page starts clean.
 */
export class ErrorBoundary extends Component<{ children: ReactNode }, { error: Error | null }> {
  state: { error: Error | null } = { error: null };

  static getDerivedStateFromError(error: Error) {
    return { error };
  }

  render() {
    if (!this.state.error) return this.props.children;
    return (
      <Alert
        tone="danger"
        title={t.errors.pageCrashed}
        actions={<Button size="sm" onClick={() => window.location.reload()}>{t.common.reload}</Button>}
      >
        <code className="sk-inline-code">{this.state.error.message}</code>
      </Alert>
    );
  }
}
```

- [ ] **Step 3: Create `web/src/app/UpdatedAgo.tsx`**

```tsx
import { useEffect, useState } from "react";
import { t } from "../i18n/en";

/** "Updated 4s ago", ticking once a second. `at` is a query's `dataUpdatedAt`. */
export function UpdatedAgo({ at }: { at: number }) {
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    const id = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(id);
  }, []);
  return <span>{t.common.updated(Math.max(0, Math.floor((now - at) / 1000)))}</span>;
}
```

- [ ] **Step 4: Wrap pages in the boundary.** In `web/src/app/Shell.tsx`:

- change the react-router import to `import { Outlet, useLocation, useMatch, useNavigate, useParams } from "react-router-dom";`
- add `import { ErrorBoundary } from "./ErrorBoundary";`
- inside `Shell`, after the `useNavigate()` line, add `const { pathname } = useLocation();`
- replace `<Outlet />` with:

```tsx
      <ErrorBoundary key={pathname}>
        <Outlet />
      </ErrorBoundary>
```

- [ ] **Step 5: Handle a talosconfig with no contexts.** In `web/src/app/routes.tsx`, in `DefaultContextRedirect`, replace the final `return <Navigate ... />;` line with:

```tsx
  if (!contexts.data.default) {
    return (
      <div className="sk-root sk-main__inner">
        <Alert tone="warn" title={t.errors.noContexts} />
      </div>
    );
  }
  return <Navigate to={fleetPath(contexts.data.default)} replace />;
```

and add `import { fleetPath } from "./paths";` to the imports.

- [ ] **Step 6: Type-check and build**

Run: `npm --prefix web run build`
Expected: build succeeds

- [ ] **Step 7: Commit**

```bash
git add web/src/app
git commit -m "feat(web): add shared query states, error boundary and freshness label"
```

---

### Task 4: etcd logic

**Files:**
- Create: `web/src/features/etcd/etcd.ts`
- Test: `web/src/features/etcd/etcd.test.ts`

- [ ] **Step 1: Write the failing test, `web/src/features/etcd/etcd.test.ts`**

```ts
import { describe, expect, it } from "vitest";
import type { Etcd, EtcdMember } from "../../api/types";
import { etcdHealth, etcdSummary, memberRole } from "./etcd";

const member = (over: Partial<EtcdMember>): EtcdMember => ({
  hostname: "cp",
  id: "1",
  leader: false,
  learner: false,
  dbSizeBytes: 100,
  ...over,
});

const leader = member({ hostname: "cp-1", id: "a", leader: true, dbSizeBytes: 300 });
const follower = member({ hostname: "cp-2", id: "b", dbSizeBytes: 200 });
const learner = member({ hostname: "cp-3", id: "c", learner: true });
const down = member({ hostname: "cp-4", id: "d", dbSizeBytes: 0, error: "connection refused" });

const etcd = (members: EtcdMember[], alarms: string[] = []): Etcd => ({ members, alarms });

describe("etcdHealth", () => {
  it("is Healthy when every member answers, one leads and there are no alarms", () => {
    expect(etcdHealth(etcd([leader, follower, learner]))).toBe("Healthy");
  });
  it("is Degraded when a member is unreachable", () => {
    expect(etcdHealth(etcd([leader, follower, down]))).toBe("Degraded");
  });
  it("is Degraded when an alarm is active", () => {
    expect(etcdHealth(etcd([leader, follower], ["NOSPACE"]))).toBe("Degraded");
  });
  it("is Failed when no reachable member is the leader", () => {
    expect(etcdHealth(etcd([follower, learner]))).toBe("Failed");
    expect(etcdHealth(etcd([{ ...leader, error: "timeout" }, follower]))).toBe("Failed");
    expect(etcdHealth(etcd([]))).toBe("Failed");
  });
});

describe("etcdSummary", () => {
  it("counts members, names the leader and reports the largest database", () => {
    expect(etcdSummary(etcd([leader, follower, down]))).toEqual({
      total: 3,
      reachable: 2,
      leader: "cp-1",
      dbSizeBytes: 300,
    });
  });
  it("has no leader and zero size when nothing answers", () => {
    expect(etcdSummary(etcd([down]))).toEqual({ total: 1, reachable: 0, leader: null, dbSizeBytes: 0 });
  });
});

describe("memberRole", () => {
  it("prefers leader, then learner, then follower", () => {
    expect(memberRole(leader)).toBe("leader");
    expect(memberRole(learner)).toBe("learner");
    expect(memberRole(follower)).toBe("follower");
  });
});
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `npm --prefix web test`
Expected: FAIL, cannot resolve `./etcd`

- [ ] **Step 3: Create `web/src/features/etcd/etcd.ts`**

```ts
import type { Etcd, EtcdMember } from "../../api/types";

const reachable = (e: Etcd) => e.members.filter((m) => !m.error);

/**
 * The cluster-level etcd state. The result is passed to StatusBadge, so every
 * value it can return must be in STATUS_TONE.
 *
 * Failed: no reachable member is the leader, so the cluster cannot commit writes.
 * Degraded: it works, but a member is unreachable or an alarm is active.
 */
export function etcdHealth(e: Etcd): "Healthy" | "Degraded" | "Failed" {
  const up = reachable(e);
  if (!up.some((m) => m.leader)) return "Failed";
  if (up.length < e.members.length || e.alarms.length > 0) return "Degraded";
  return "Healthy";
}

export type EtcdSummary = {
  total: number;
  reachable: number;
  /** Hostname of the leader, or null when no reachable member leads. */
  leader: string | null;
  /** The largest database among reachable members. */
  dbSizeBytes: number;
};

export function etcdSummary(e: Etcd): EtcdSummary {
  const up = reachable(e);
  return {
    total: e.members.length,
    reachable: up.length,
    leader: up.find((m) => m.leader)?.hostname ?? null,
    dbSizeBytes: Math.max(0, ...up.map((m) => m.dbSizeBytes)),
  };
}

export function memberRole(m: EtcdMember): "leader" | "learner" | "follower" {
  if (m.leader) return "leader";
  return m.learner ? "learner" : "follower";
}
```

- [ ] **Step 4: Run the tests to verify they pass**

Run: `npm --prefix web test && npm --prefix web run typecheck`
Expected: all tests pass; no type errors

- [ ] **Step 5: Commit**

```bash
git add web/src/features/etcd
git commit -m "feat(web): add etcd health and summary logic"
```

---

### Task 5: etcd screen, and the etcd tile on Fleet

**Files:**
- Create: `web/src/features/etcd/EtcdPage.tsx`
- Replace: `web/src/features/fleet/FleetPage.tsx`
- Modify: `web/src/features/fleet/fleet.ts`, `web/src/features/fleet/fleet.test.ts`, `web/src/i18n/en.ts`, `web/src/app/routes.tsx`

- [ ] **Step 1: Create `web/src/features/etcd/EtcdPage.tsx`**

```tsx
import { useParams } from "react-router-dom";
import { Database } from "lucide-react";
import { useEtcd } from "../../api/queries";
import type { EtcdMember } from "../../api/types";
import { QueryState } from "../../app/QueryState";
import { UpdatedAgo } from "../../app/UpdatedAgo";
import { fleetPath, nodePath } from "../../app/paths";
import { Alert, Badge, Card, DataTable, Metric, PageHeader, StatusBadge, type Column } from "../../components";
import { t } from "../../i18n/en";
import { formatBytes } from "../../lib/format";
import { etcdHealth, etcdSummary, memberRole } from "./etcd";

const ICON = { size: 14, strokeWidth: 1.75, "aria-hidden": true } as const;

const ROLE_BADGE = {
  leader: <Badge tone="beacon">{t.etcd.roleLeader}</Badge>,
  learner: <Badge tone="info">{t.etcd.roleLearner}</Badge>,
  follower: <Badge tone="outline">{t.etcd.roleFollower}</Badge>,
};

const columns = (ctx: string): Column<EtcdMember>[] => [
  { key: "id", header: t.etcd.colId, kind: "mono" },
  {
    key: "hostname",
    header: t.etcd.colNode,
    kind: "primary",
    render: (m) => (
      <a className="sk-link" href={nodePath(ctx, m.hostname)}>
        {m.hostname}
      </a>
    ),
  },
  { key: "role", header: t.etcd.colRole, render: (m) => ROLE_BADGE[memberRole(m)] },
  {
    key: "status",
    header: t.etcd.colStatus,
    render: (m) => (
      <span title={m.error}>
        <StatusBadge status={m.error ? "Unreachable" : "Healthy"} />
      </span>
    ),
  },
  {
    key: "dbSize",
    header: t.etcd.colDbSize,
    kind: "num",
    render: (m) => (m.error ? t.common.missing : formatBytes(m.dbSizeBytes)),
  },
];

export function EtcdPage() {
  const { ctx = "" } = useParams();
  const etcd = useEtcd(ctx);

  return (
    <QueryState query={etcd}>
      {(data) => {
        const s = etcdSummary(data);
        return (
          <>
            <PageHeader
              crumbs={[{ label: ctx, href: fleetPath(ctx) }, { label: t.etcd.title }]}
              title={t.etcd.title}
              status={<StatusBadge status={etcdHealth(data)} />}
              description={[t.etcd.members(s.total), s.leader ? t.etcd.leader(s.leader) : t.etcd.noLeader].join(" · ")}
            />

            {data.alarms.map((alarm) => (
              <Alert key={alarm} tone="danger" title={t.etcd.alarmTitle(alarm)} />
            ))}

            <div className="sk-grid sk-grid--3">
              <Metric label={t.etcd.metricMembers} icon={<Database {...ICON} />} value={`${s.reachable}/${s.total}`} />
              <Metric label={t.etcd.metricLeader} value={s.leader ?? t.common.missing} />
              <Metric label={t.etcd.metricDbSize} value={formatBytes(s.dbSizeBytes)} />
            </div>

            <Card flush title={t.etcd.tableTitle} subtitle={<UpdatedAgo at={etcd.dataUpdatedAt} />}>
              <DataTable columns={columns(ctx)} rows={data.members} rowKey={(m) => m.id} />
            </Card>
          </>
        );
      }}
    </QueryState>
  );
}
```

- [ ] **Step 2: Remove the cluster CPU figure.** The Fleet screen's four tiles become Nodes ready, Talos version, etcd and Cluster memory (as `screens.md` lists), so the cluster-wide CPU average is no longer shown anywhere.

In `web/src/features/fleet/fleet.ts`: in the `FleetSummary` type delete the `cpuUsage` field and its comment line; in `summarize` delete the `cpuUsage:` line.

In `web/src/features/fleet/fleet.test.ts`: rename the test `"averages CPU and sums memory over reachable nodes only"` to `"sums memory over reachable nodes only"` and delete its `expect(s.cpuUsage)` line; delete the whole test `"reports zero usage when no node is reachable"`.

In `web/src/i18n/en.ts`: delete the `metricCpu` line from `fleet`.

- [ ] **Step 3: Replace the contents of `web/src/features/fleet/FleetPage.tsx` with:**

```tsx
import { useEffect, useState } from "react";
import { useLocation, useParams, useSearchParams } from "react-router-dom";
import { Database, MemoryStick, Server } from "lucide-react";
import { useCluster, useEtcd } from "../../api/queries";
import { QueryState } from "../../app/QueryState";
import { UpdatedAgo } from "../../app/UpdatedAgo";
import { Alert, Card, Input, Metric, PageHeader, Select, StatusBadge } from "../../components";
import { t } from "../../i18n/en";
import { formatBytes, formatPercent } from "../../lib/format";
import { etcdHealth, etcdSummary } from "../etcd/etcd";
import { NodeTable } from "./NodeTable";
import { SORT_KEYS, clusterHealth, filterNodes, sortNodes, summarize, type SortDir, type SortKey } from "./fleet";

const ICON = { size: 14, strokeWidth: 1.75, "aria-hidden": true } as const;

const ROLES = ["controlplane", "worker"];
const STATUSES = ["ok", "problem"];
/** A URL parameter typed by hand can hold anything; unknown values mean "no filter". */
const oneOf = (value: string | null, allowed: string[]) => (value && allowed.includes(value) ? value : "");

export function FleetPage() {
  const { ctx = "" } = useParams();
  const cluster = useCluster(ctx);
  const etcd = useEtcd(ctx);
  const [params, setParams] = useSearchParams();
  const location = useLocation();

  // The filter box has its own state. The URL updates asynchronously, and an
  // input bound straight to it drops characters when typing fast. Every change
  // is written to the URL, marked in the history state; on any navigation that
  // did not come from here (sidebar, context switch, back) the box re-reads it.
  const urlQ = params.get("q") ?? "";
  const [q, setQ] = useState(urlQ);
  useEffect(() => {
    if (!(location.state as { fromFilter?: boolean } | null)?.fromFilter) setQ(urlQ);
  }, [location.key]);

  const filter = { q, role: oneOf(params.get("role"), ROLES), status: oneOf(params.get("status"), STATUSES) };
  const sortParam = params.get("sort") ?? "";
  const sortKey: SortKey = (SORT_KEYS as readonly string[]).includes(sortParam) ? (sortParam as SortKey) : "hostname";
  const sortDir: SortDir = params.get("dir") === "desc" ? "desc" : "asc";

  /** Sets or clears URL parameters without adding a history entry. */
  const setParam = (changes: Record<string, string>) => {
    const next = new URLSearchParams(params);
    for (const [key, value] of Object.entries(changes)) {
      if (value) next.set(key, value);
      else next.delete(key);
    }
    setParams(next, { replace: true, state: { fromFilter: true } });
  };

  const onSort = (key: string) =>
    setParam({ sort: key, dir: key === sortKey && sortDir === "asc" ? "desc" : "" });

  // The etcd tile is secondary here: while it loads or if it fails, it shows a dash.
  const etcdSum = etcd.data ? etcdSummary(etcd.data) : null;

  return (
    <QueryState query={cluster} errorTitle={t.errors.contextFailed(ctx)}>
      {({ name, nodes }) => {
        const s = summarize(nodes);
        const shown = sortNodes(filterNodes(nodes, filter), sortKey, sortDir);
        const mixedVersions = s.talosVersions.length > 1;
        return (
          <>
            <PageHeader
              crumbs={[{ label: t.fleet.crumbContexts }, { label: ctx }]}
              title={name}
              status={<StatusBadge status={clusterHealth(nodes)} />}
              description={[
                s.talosVersions.length === 1 ? t.fleet.talos(s.talosVersions[0]) : "",
                s.kubeletVersions.length === 1 ? t.fleet.kubernetes(s.kubeletVersions[0]) : "",
                t.fleet.controlPlane(s.controlPlanes),
                t.fleet.workers(s.workers),
              ]
                .filter(Boolean)
                .join(" · ")}
            />

            {s.unreachable.length > 0 && (
              <Alert tone="danger" title={t.fleet.unreachableTitle(s.unreachable.length)}>
                {s.unreachable.map((n) => (
                  <div key={n.hostname}>
                    {n.hostname}: <code className="sk-inline-code">{n.error}</code>
                  </div>
                ))}
              </Alert>
            )}

            <div className="sk-grid sk-grid--4">
              <Metric label={t.fleet.metricNodesReady} icon={<Server {...ICON} />} value={`${s.running}/${s.total}`} />
              <Metric
                label={t.fleet.metricTalos}
                value={s.talosVersions[s.talosVersions.length - 1] ?? t.common.missing}
                foot={mixedVersions ? <StatusBadge status="Degraded" label={t.fleet.metricTalosMixed(s.talosVersions.length)} /> : undefined}
              />
              <Metric
                label={t.fleet.metricEtcd}
                icon={<Database {...ICON} />}
                value={etcdSum ? `${etcdSum.reachable}/${etcdSum.total}` : t.common.missing}
                foot={
                  etcd.data && etcdSum ? (
                    <StatusBadge
                      status={etcdHealth(etcd.data)}
                      label={etcdSum.leader ? t.etcd.leader(etcdSum.leader) : t.etcd.noLeader}
                    />
                  ) : undefined
                }
              />
              <Metric
                label={t.fleet.metricMemory}
                icon={<MemoryStick {...ICON} />}
                value={s.memoryTotalBytes ? formatPercent(s.memoryUsedBytes / s.memoryTotalBytes) : t.common.missing}
                foot={`${formatBytes(s.memoryUsedBytes)} / ${formatBytes(s.memoryTotalBytes)}`}
              />
            </div>

            <Card
              flush
              title={t.fleet.tableTitle}
              subtitle={
                <>
                  {t.fleet.tableCount(shown.length, s.total)} · <UpdatedAgo at={cluster.dataUpdatedAt} />
                </>
              }
              actions={
                <>
                  <Input
                    search
                    aria-label={t.fleet.filterLabel}
                    placeholder={t.fleet.filterPlaceholder}
                    value={q}
                    onChange={(e) => {
                      setQ(e.target.value);
                      setParam({ q: e.target.value });
                    }}
                  />
                  <Select
                    aria-label={t.fleet.roleLabel}
                    value={filter.role}
                    onChange={(e) => setParam({ role: e.target.value })}
                    options={[
                      { value: "", label: t.fleet.roleAll },
                      { value: "controlplane", label: t.fleet.roleControlPlane },
                      { value: "worker", label: t.fleet.roleWorker },
                    ]}
                  />
                  <Select
                    aria-label={t.fleet.statusLabel}
                    value={filter.status}
                    onChange={(e) => setParam({ status: e.target.value })}
                    options={[
                      { value: "", label: t.fleet.statusAll },
                      { value: "ok", label: t.fleet.statusOk },
                      { value: "problem", label: t.fleet.statusProblem },
                    ]}
                  />
                </>
              }
            >
              <NodeTable ctx={ctx} nodes={shown} sort={{ key: sortKey, dir: sortDir }} onSort={onSort} />
            </Card>
          </>
        );
      }}
    </QueryState>
  );
}
```

- [ ] **Step 4: Route to the etcd screen.** In `web/src/app/routes.tsx`, add `import { EtcdPage } from "../features/etcd/EtcdPage";` and replace `<Route path="etcd" element={<NotBuiltYet />} />` with `<Route path="etcd" element={<EtcdPage />} />`.

- [ ] **Step 5: Run every check**

Run: `make lint && make test && make build`
Expected: no errors; all Vitest tests pass (one fewer in `fleet.test.ts` than before, plus the etcd tests)

- [ ] **Step 6: Commit**

```bash
git add web/src
git commit -m "feat(web): add etcd screen and etcd tile on Fleet"
```

---

### Task 6: Log stream buffer and hook

**Files:**
- Create: `web/src/lib/lineStream.ts`, `web/src/features/node/useLineStream.ts`
- Test: `web/src/lib/lineStream.test.ts`

- [ ] **Step 1: Write the failing test, `web/src/lib/lineStream.test.ts`**

```ts
import { describe, expect, it } from "vitest";
import { appendLine, decodeEvent, formatClock } from "./lineStream";

describe("appendLine", () => {
  it("appends without mutating the input", () => {
    const before = ["a"];
    expect(appendLine(before, "b", 10)).toEqual(["a", "b"]);
    expect(before).toEqual(["a"]);
  });
  it("drops the oldest lines once the cap is reached", () => {
    expect(appendLine(["a", "b", "c"], "d", 3)).toEqual(["b", "c", "d"]);
    expect(appendLine(["a", "b", "c", "d", "e"], "f", 3)).toEqual(["d", "e", "f"]);
  });
});

describe("decodeEvent", () => {
  it("decodes the JSON string the backend sends", () => {
    expect(decodeEvent('"kubelet: started"')).toBe("kubelet: started");
    expect(decodeEvent('"a\\rb"')).toBe("a\rb");
  });
  it("returns the raw data when it is not a JSON string", () => {
    expect(decodeEvent("plain text")).toBe("plain text");
    expect(decodeEvent("42")).toBe("42");
    expect(decodeEvent("")).toBe("");
  });
});

describe("formatClock", () => {
  it("formats local time with zero-padded milliseconds", () => {
    expect(formatClock(new Date(2026, 0, 2, 3, 4, 5, 6))).toBe("03:04:05.006");
    expect(formatClock(new Date(2026, 0, 2, 23, 59, 59, 999))).toBe("23:59:59.999");
  });
});
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `npm --prefix web test`
Expected: FAIL, cannot resolve `./lineStream`

- [ ] **Step 3: Create `web/src/lib/lineStream.ts`**

```ts
// ponytail: LogViewer renders every line, so the buffer is capped rather than
// virtualized. Raise the cap together with adding TanStack Virtual to LogViewer.
export const MAX_LINES = 2000;

/** Returns a new array with the line appended, keeping at most `max` lines. */
export function appendLine<T>(lines: T[], line: T, max = MAX_LINES): T[] {
  return [...lines.slice(Math.max(0, lines.length - max + 1)), line];
}

/**
 * The backend sends every event's data as a JSON string, so that log content
 * cannot break the event framing. Anything else is shown as it came.
 */
export function decodeEvent(data: string): string {
  try {
    const value: unknown = JSON.parse(data);
    return typeof value === "string" ? value : data;
  } catch {
    return data;
  }
}

const pad = (n: number, width: number) => String(n).padStart(width, "0");

/** Local time as HH:MM:SS.mmm. */
export function formatClock(d: Date): string {
  return `${pad(d.getHours(), 2)}:${pad(d.getMinutes(), 2)}:${pad(d.getSeconds(), 2)}.${pad(d.getMilliseconds(), 3)}`;
}
```

- [ ] **Step 4: Run the tests to verify they pass**

Run: `npm --prefix web test`
Expected: all tests pass

- [ ] **Step 5: Create `web/src/features/node/useLineStream.ts`**

```ts
import { useEffect, useState } from "react";
import type { LogLine } from "../../components";
import { appendLine, decodeEvent, formatClock } from "../../lib/lineStream";

/**
 * connecting: first connection in progress.
 * open: receiving.
 * reconnecting: the connection dropped; the browser is retrying by itself.
 * failed: the server refused the stream (for example an unknown service); no retry.
 */
export type StreamState = "connecting" | "open" | "reconnecting" | "failed";

/** Reads a Server-Sent Events stream of text lines. Pass null to stay idle. */
export function useLineStream(url: string | null): { lines: LogLine[]; state: StreamState } {
  const [lines, setLines] = useState<LogLine[]>([]);
  const [state, setState] = useState<StreamState>("connecting");

  useEffect(() => {
    setLines([]);
    setState("connecting");
    if (!url) return;

    const source = new EventSource(url);
    let dropped = false;
    // The timestamp is when the line arrived; Talos log lines carry no uniform one.
    const add = (msg: string, level?: LogLine["level"]) =>
      setLines((prev) => appendLine(prev, { ts: formatClock(new Date()), level, msg }));

    source.onopen = () => {
      // ponytail: the backend replays a stream from its start on every
      // connection, so after a reconnect the buffer is cleared instead of
      // duplicated. Keep the buffer once the API accepts a "since" position.
      if (dropped) setLines([]);
      dropped = false;
      setState("open");
    };
    source.onmessage = (e: MessageEvent<string>) => add(decodeEvent(e.data));
    source.addEventListener("stream-error", (e) => add(decodeEvent((e as MessageEvent<string>).data), "error"));
    source.onerror = () => {
      dropped = true;
      setState(source.readyState === EventSource.CLOSED ? "failed" : "reconnecting");
    };

    return () => source.close();
  }, [url]);

  return { lines, state };
}
```

- [ ] **Step 6: Type-check**

Run: `npm --prefix web run typecheck`
Expected: no type errors

- [ ] **Step 7: Commit**

```bash
git add web/src/lib web/src/features/node
git commit -m "feat(web): add log stream buffer and EventSource hook"
```

---

### Task 7: Node page with Overview and Services tabs

**Files:**
- Create: `web/src/features/node/NodePage.tsx`, `web/src/features/node/tabs/OverviewTab.tsx`, `web/src/features/node/tabs/ServicesTab.tsx`
- Modify: `web/src/app/routes.tsx`

- [ ] **Step 1: Create `web/src/features/node/tabs/OverviewTab.tsx`**

```tsx
import type { NodeOverview } from "../../../api/types";
import { Alert, Card, KeyValue } from "../../../components";
import { t } from "../../../i18n/en";
import { formatBytes, formatUptime } from "../../../lib/format";

export function OverviewTab({ node }: { node: NodeOverview }) {
  const { hardware } = node;
  return (
    <div className="sk-grid sk-grid--main-aside">
      <div className="sk-stack">
        <Card title={t.node.system}>
          <KeyValue
            items={[
              { label: t.node.kvHostname, value: node.hostname, mono: true },
              { label: t.node.kvRole, value: node.role === "controlplane" ? t.fleet.roleControlPlane : t.fleet.roleWorker },
              { label: t.node.kvStage, value: node.stage ?? t.common.missing },
              { label: t.node.kvTalos, value: node.talosVersion ?? t.common.missing, mono: true },
              { label: t.node.kvKubelet, value: node.kubeletVersion ?? t.common.missing, mono: true },
              { label: t.node.kvAddresses, value: node.addresses.join(", ") || t.common.missing, mono: true },
              { label: t.node.kvUptime, value: formatUptime(node.uptimeSeconds) },
            ]}
          />
        </Card>
        <Card title={t.node.hardware}>
          <KeyValue
            items={[
              { label: t.node.kvManufacturer, value: hardware.manufacturer || t.common.missing },
              { label: t.node.kvProduct, value: hardware.productName || t.common.missing },
              { label: t.node.kvCpu, value: hardware.cpuModel || t.common.missing },
              { label: t.node.kvCores, value: String(hardware.cpuCores) },
              { label: t.node.kvMemory, value: formatBytes(node.memoryTotalBytes) },
            ]}
          />
        </Card>
      </div>
      <Card title={t.node.conditions}>
        {node.unmetConditions.length === 0 ? (
          t.node.conditionsMet
        ) : (
          <div className="sk-stack">
            {node.unmetConditions.map((c) => (
              <Alert key={c.name} tone="warn" title={c.name}>
                {c.reason}
              </Alert>
            ))}
          </div>
        )}
      </Card>
    </div>
  );
}
```

- [ ] **Step 2: Create `web/src/features/node/tabs/ServicesTab.tsx`**

```tsx
import { useNavigate } from "react-router-dom";
import { useServices } from "../../../api/queries";
import type { Service } from "../../../api/types";
import { QueryState } from "../../../app/QueryState";
import { nodePath } from "../../../app/paths";
import { Card, DataTable, StatusBadge, type Column } from "../../../components";
import { t } from "../../../i18n/en";

/** The API reports health in lower case; StatusBadge knows the capitalised words. */
const HEALTH_STATUS = { healthy: "Healthy", unhealthy: "Unhealthy", unknown: "Unknown" };

const columns: Column<Service>[] = [
  { key: "id", header: t.node.colService, kind: "mono" },
  { key: "state", header: t.node.colState, render: (s) => <StatusBadge status={s.state} /> },
  { key: "health", header: t.node.colHealth, render: (s) => <StatusBadge status={HEALTH_STATUS[s.health]} /> },
];

export function ServicesTab({ ctx, node }: { ctx: string; node: string }) {
  const navigate = useNavigate();
  const services = useServices(ctx, node);
  return (
    <QueryState query={services}>
      {(rows) => (
        <Card flush>
          <DataTable
            columns={columns}
            rows={rows}
            rowKey={(s) => s.id}
            empty={t.node.servicesEmpty}
            // A row opens that service's logs.
            onRowClick={(s) => navigate(`${nodePath(ctx, node, "logs")}?service=${encodeURIComponent(s.id)}`)}
          />
        </Card>
      )}
    </QueryState>
  );
}
```

- [ ] **Step 3: Create `web/src/features/node/NodePage.tsx`**

The Logs, Dmesg, Network and Disks tabs are added in Tasks 8 and 9; until
then selecting them shows nothing below the tab bar.

```tsx
import { useNavigate, useParams } from "react-router-dom";
import { useDisks, useNode, useServices } from "../../api/queries";
import type { Mount } from "../../api/types";
import { QueryState } from "../../app/QueryState";
import { fleetPath, nodePath } from "../../app/paths";
import { Card, Meter, PageHeader, StatusBadge, Tabs } from "../../components";
import { t } from "../../i18n/en";
import { formatBytes } from "../../lib/format";
import { nodeStatus } from "../fleet/fleet";
import { OverviewTab } from "./tabs/OverviewTab";
import { ServicesTab } from "./tabs/ServicesTab";

const TABS = ["overview", "services", "logs", "dmesg", "network", "disks"] as const;
type TabId = (typeof TABS)[number];

/** Talos partitions shown as meters, by mount point. */
const PARTITIONS = [
  { target: "/var", label: t.node.meterEphemeral },
  { target: "/system/state", label: t.node.meterState },
];

const usage = (used: number, total: number) => `${formatBytes(used)} / ${formatBytes(total)}`;

function PartitionMeter({ label, mount }: { label: string; mount: Mount }) {
  const used = mount.sizeBytes - mount.availableBytes;
  return (
    <Card>
      {/* max must not be zero: Meter divides by it. */}
      <Meter label={label} value={used} max={mount.sizeBytes || 1} display={usage(used, mount.sizeBytes)} />
    </Card>
  );
}

export function NodePage() {
  const { ctx = "", node = "", tab = "" } = useParams();
  const navigate = useNavigate();
  const overview = useNode(ctx, node);
  const services = useServices(ctx, node);
  const disks = useDisks(ctx, node);

  const active: TabId = (TABS as readonly string[]).includes(tab) ? (tab as TabId) : "overview";
  const crumbs = [{ label: ctx }, { label: t.shell.navFleet, href: fleetPath(ctx) }, { label: node }];

  return (
    <>
      {/* While loading, or when the node cannot be reached, the page still says where you are. */}
      {!overview.data && <PageHeader crumbs={crumbs} title={node} />}

      <QueryState query={overview} errorTitle={t.node.unreachableTitle(node)}>
        {(n) => (
          <>
            <PageHeader
              crumbs={crumbs}
              title={n.hostname}
              status={<StatusBadge status={nodeStatus(n)} />}
              description={[
                n.role === "controlplane" ? t.fleet.roleControlPlane : t.fleet.roleWorker,
                n.addresses[0],
                n.talosVersion ? t.fleet.talos(n.talosVersion) : "",
              ]
                .filter(Boolean)
                .join(" · ")}
            />

            <div className="sk-grid sk-grid--4">
              <Card>
                <Meter label={t.node.meterCpu} value={n.cpuUsage * 100} />
              </Card>
              <Card>
                <Meter
                  label={t.node.meterMemory}
                  value={n.memoryUsedBytes}
                  max={n.memoryTotalBytes || 1}
                  display={usage(n.memoryUsedBytes, n.memoryTotalBytes)}
                />
              </Card>
              {PARTITIONS.map(({ target, label }) => {
                const mount = disks.data?.mounts.find((m) => m.target === target);
                return mount ? <PartitionMeter key={target} label={label} mount={mount} /> : null;
              })}
            </div>

            <Tabs
              value={active}
              onChange={(id) => navigate(nodePath(ctx, node, id === "overview" ? undefined : id))}
              items={[
                { id: "overview", label: t.node.tabOverview },
                { id: "services", label: t.node.tabServices, count: services.data?.length },
                { id: "logs", label: t.node.tabLogs },
                { id: "dmesg", label: t.node.tabDmesg },
                { id: "network", label: t.node.tabNetwork },
                { id: "disks", label: t.node.tabDisks },
              ]}
            />

            {active === "overview" && <OverviewTab node={n} />}
            {active === "services" && <ServicesTab ctx={ctx} node={node} />}
          </>
        )}
      </QueryState>
    </>
  );
}
```

- [ ] **Step 4: Route to it.** In `web/src/app/routes.tsx`, add `import { NodePage } from "../features/node/NodePage";` and replace `<Route path="nodes/:node/:tab?" element={<NotBuiltYet />} />` with `<Route path="nodes/:node/:tab?" element={<NodePage />} />`.

Nothing uses `NotBuiltYet` any more: delete the `NotBuiltYet` function from `routes.tsx`, delete the `notBuiltYet` line from `common` in `web/src/i18n/en.ts`, and remove any import in `routes.tsx` that is now unused (`Card`).

- [ ] **Step 5: Type-check and build**

Run: `npm --prefix web run build`
Expected: build succeeds

- [ ] **Step 6: Commit**

```bash
git add web/src
git commit -m "feat(web): add node page with overview and services tabs"
```

---

### Task 8: Network and Disks tabs

**Files:**
- Create: `web/src/features/node/tabs/NetworkTab.tsx`, `web/src/features/node/tabs/DisksTab.tsx`
- Modify: `web/src/features/node/NodePage.tsx`

- [ ] **Step 1: Create `web/src/features/node/tabs/NetworkTab.tsx`**

```tsx
import { useNetwork } from "../../../api/queries";
import type { Address, Link, Route } from "../../../api/types";
import { QueryState } from "../../../app/QueryState";
import { Card, DataTable, StatusBadge, type Column } from "../../../components";
import { t } from "../../../i18n/en";

const addressColumns: Column<Address>[] = [
  { key: "interface", header: t.node.colInterface, kind: "primary" },
  { key: "address", header: t.node.colAddress, kind: "mono" },
];

const linkColumns: Column<Link>[] = [
  { key: "name", header: t.node.colLink, kind: "primary" },
  { key: "up", header: t.node.colState, render: (l) => <StatusBadge status={l.up ? "Up" : "Down"} /> },
  { key: "mac", header: t.node.colMac, kind: "mono" },
  { key: "mtu", header: t.node.colMtu, kind: "num" },
];

const routeColumns: Column<Route>[] = [
  { key: "destination", header: t.node.colDestination, kind: "mono" },
  { key: "gateway", header: t.node.colGateway, kind: "mono", render: (r) => r.gateway || t.common.missing },
  { key: "interface", header: t.node.colInterface },
  { key: "metric", header: t.node.colMetric, kind: "num" },
];

export function NetworkTab({ ctx, node }: { ctx: string; node: string }) {
  const network = useNetwork(ctx, node);
  return (
    <QueryState query={network}>
      {(n) => (
        <>
          <Card flush title={t.node.addresses}>
            <DataTable columns={addressColumns} rows={n.addresses} rowKey={(a) => `${a.interface} ${a.address}`} />
          </Card>
          <Card flush title={t.node.links}>
            <DataTable columns={linkColumns} rows={n.links} rowKey={(l) => l.name} />
          </Card>
          <Card flush title={t.node.routes}>
            <DataTable
              columns={routeColumns}
              rows={n.routes}
              rowKey={(r) => `${r.destination} ${r.gateway} ${r.interface}`}
            />
          </Card>
        </>
      )}
    </QueryState>
  );
}
```

- [ ] **Step 2: Create `web/src/features/node/tabs/DisksTab.tsx`**

```tsx
import { useDisks } from "../../../api/queries";
import type { Disk, Mount } from "../../../api/types";
import { QueryState } from "../../../app/QueryState";
import { Card, DataTable, Meter, type Column } from "../../../components";
import { t } from "../../../i18n/en";
import { formatBytes } from "../../../lib/format";

const diskColumns: Column<Disk>[] = [
  { key: "device", header: t.node.colDevice, kind: "mono" },
  { key: "model", header: t.node.colModel, render: (d) => d.model || t.common.missing },
  { key: "type", header: t.node.colType, render: (d) => d.type || t.common.missing },
  { key: "sizeBytes", header: t.node.colSize, kind: "num", render: (d) => formatBytes(d.sizeBytes) },
];

const mountColumns: Column<Mount>[] = [
  { key: "target", header: t.node.colMountPoint, kind: "mono" },
  { key: "source", header: t.node.colSource, kind: "mono" },
  { key: "filesystem", header: t.node.colFilesystem },
  {
    key: "usage",
    header: t.node.colUsage,
    render: (m) => {
      const used = m.sizeBytes - m.availableBytes;
      return (
        <Meter
          label={t.node.used}
          value={used}
          max={m.sizeBytes || 1}
          display={`${formatBytes(used)} / ${formatBytes(m.sizeBytes)}`}
        />
      );
    },
  },
];

export function DisksTab({ ctx, node }: { ctx: string; node: string }) {
  const disks = useDisks(ctx, node);
  return (
    <QueryState query={disks}>
      {(d) => (
        <>
          <Card flush title={t.node.disks}>
            <DataTable columns={diskColumns} rows={d.disks} rowKey={(x) => x.device} />
          </Card>
          <Card flush title={t.node.mounts}>
            <DataTable columns={mountColumns} rows={d.mounts} rowKey={(m) => m.target} />
          </Card>
        </>
      )}
    </QueryState>
  );
}
```

- [ ] **Step 3: Show them.** In `web/src/features/node/NodePage.tsx`, add the imports

```tsx
import { DisksTab } from "./tabs/DisksTab";
import { NetworkTab } from "./tabs/NetworkTab";
```

and add after the `{active === "services" && ...}` line:

```tsx
            {active === "network" && <NetworkTab ctx={ctx} node={node} />}
            {active === "disks" && <DisksTab ctx={ctx} node={node} />}
```

- [ ] **Step 4: Type-check and build**

Run: `npm --prefix web run build`
Expected: build succeeds

- [ ] **Step 5: Commit**

```bash
git add web/src/features/node
git commit -m "feat(web): add network and disks tabs"
```

---

### Task 9: Logs and Dmesg tabs

**Files:**
- Create: `web/src/features/node/tabs/StreamPanel.tsx`, `web/src/features/node/tabs/LogsTab.tsx`, `web/src/features/node/tabs/DmesgTab.tsx`
- Modify: `web/src/features/node/NodePage.tsx`

- [ ] **Step 1: Create `web/src/features/node/tabs/StreamPanel.tsx`**

```tsx
import { useState, type ReactNode } from "react";
import { Badge, Input, LogViewer } from "../../../components";
import { t } from "../../../i18n/en";
import { useLineStream } from "../useLineStream";

type StreamPanelProps = {
  title: string;
  /** The SSE URL, or null while there is nothing to stream yet. */
  url: string | null;
  /** Extra controls shown before the highlight box (the service select). */
  toolbar?: ReactNode;
};

/** A live log view over one SSE stream: follow or pause, highlight text, connection state. */
export function StreamPanel({ title, url, toolbar }: StreamPanelProps) {
  const { lines, state } = useLineStream(url);
  const [following, setFollowing] = useState(true);
  const [highlight, setHighlight] = useState("");

  return (
    <LogViewer
      title={title}
      lines={lines}
      height="60vh"
      following={following}
      onToggleFollow={() => setFollowing((f) => !f)}
      highlight={highlight}
      toolbar={
        <>
          {state === "reconnecting" && <Badge tone="info" dot pulse>{t.node.streamReconnecting}</Badge>}
          {state === "failed" && <Badge tone="danger" dot>{t.node.streamFailed}</Badge>}
          {toolbar}
          <Input
            search
            aria-label={t.node.logsHighlight}
            placeholder={t.node.logsHighlightPlaceholder}
            value={highlight}
            onChange={(e) => setHighlight(e.target.value)}
          />
        </>
      }
    />
  );
}
```

- [ ] **Step 2: Create `web/src/features/node/tabs/LogsTab.tsx`**

The selected service lives in the URL (`?service=kubelet`), so the Services
tab can link straight to a service's logs.

```tsx
import { useSearchParams } from "react-router-dom";
import { streamURL, useServices } from "../../../api/queries";
import { Select } from "../../../components";
import { t } from "../../../i18n/en";
import { StreamPanel } from "./StreamPanel";

export function LogsTab({ ctx, node }: { ctx: string; node: string }) {
  const services = useServices(ctx, node);
  const [params, setParams] = useSearchParams();

  const ids = services.data?.map((s) => s.id) ?? [];
  const requested = params.get("service") ?? "";
  // An unknown or missing service in the URL falls back to the first one.
  const service = ids.includes(requested) ? requested : (ids[0] ?? "");

  return (
    <StreamPanel
      title={t.node.streamTitle(node, service || t.common.missing)}
      url={service ? streamURL(ctx, node, { service }) : null}
      toolbar={
        <Select
          aria-label={t.node.logsService}
          value={service}
          onChange={(e) => setParams({ service: e.target.value }, { replace: true })}
          options={ids.map((id) => ({ value: id, label: id }))}
        />
      }
    />
  );
}
```

- [ ] **Step 3: Create `web/src/features/node/tabs/DmesgTab.tsx`**

```tsx
import { streamURL } from "../../../api/queries";
import { t } from "../../../i18n/en";
import { StreamPanel } from "./StreamPanel";

export function DmesgTab({ ctx, node }: { ctx: string; node: string }) {
  return <StreamPanel title={t.node.streamTitle(node, t.node.dmesg)} url={streamURL(ctx, node, "dmesg")} />;
}
```

- [ ] **Step 4: Show them.** In `web/src/features/node/NodePage.tsx`, add the imports

```tsx
import { DmesgTab } from "./tabs/DmesgTab";
import { LogsTab } from "./tabs/LogsTab";
```

and add after the `{active === "services" && ...}` line:

```tsx
            {active === "logs" && <LogsTab ctx={ctx} node={node} />}
            {active === "dmesg" && <DmesgTab ctx={ctx} node={node} />}
```

Then delete the sentence in the comment above `NodePage`'s code, if you copied it, that says the other tabs come later; every tab now renders.

- [ ] **Step 5: Run every check**

Run: `make lint && make test && make build`
Expected: no lint or type errors; Go tests `ok`; all Vitest tests pass; `bin/skopos` is built

- [ ] **Step 6: Smoke-test the built binary**

```bash
./bin/skopos --demo --listen 127.0.0.1:18080 &
SERVER=$!
sleep 1
for p in /c/demo/etcd /c/demo/nodes/cp-1 /c/demo/nodes/cp-1/logs; do
  curl -s -o /dev/null -w "$p=%{http_code}\n" "http://127.0.0.1:18080$p"
done
curl -sN --max-time 2 http://127.0.0.1:18080/api/v1/contexts/demo/nodes/cp-1/logs/kubelet | head -2
kill $SERVER
```

Expected: three lines ending in `=200`, then `data: "kubelet: service starting"` and a blank line.

- [ ] **Step 7: Commit**

```bash
git add web/src/features/node
git commit -m "feat(web): add live logs and dmesg tabs"
```

---

## Done when

- `make lint`, `make test` and `make build` all succeed.
- With `./bin/skopos --demo`, checked in a real browser:
  - **Fleet** shows an *etcd members* tile reading `3/3` with a *leader cp-1* badge, and "Updated … ago" in the table card.
  - **etcd** (sidebar) shows a *Healthy* header, three tiles, and a three-row members table whose node names link to node detail.
  - **Node detail** for `cp-1` shows the header with status, four meters (CPU, Memory, EPHEMERAL, STATE), and six tabs; each tab's URL survives a reload.
  - **Services** lists the services with state and health; clicking `kubelet` opens the Logs tab with `kubelet` selected.
  - **Logs** shows lines arriving about once a second; Pause stops the auto-scroll; typing in the highlight box marks matching text; changing the service restarts the stream.
  - **Dmesg** streams kernel lines.
  - **Network** and **Disks** show their tables.
  - `worker-2` (unreachable) shows the page header and an error with the connection message, not a blank page.
  - `worker-1` has no etcd service in its Services tab.
- No hex colors, font names or pixel sizes appear in `web/src/features` or `web/src/app`, apart from the existing sidebar breakpoint in `Shell.tsx`.

## Known limits after this plan

- No component or URL-state tests; behaviour beyond the pure functions is verified in a browser.
- Log lines show the time they arrived, not a timestamp parsed from the line, and have no level.
- The log buffer is capped at 2,000 lines and is not virtualized.
- After a dropped connection the log view restarts from the beginning of the stream, because the API has no "since" parameter yet (see the plan 2 carry-over in the backend plan).
- Keyboard shortcuts (`g f`, `g e`, search with `Ctrl K`) from `screens.md` are not built.
- The context selector is still a native select.
- The Overview tab has no kernel version or install disk; the API does not report them.

## Changes made after the browser check and the code review

Applied on top of the task code above, so the files differ from the listings
in this plan:

- **Log stream.** Lines are added to the view in batches (every 100 ms) with
  stable ids, instead of one re-render of the whole buffer per line, which
  froze the page on a busy stream. `appendLine` became `appendLines`.
- **Stream errors.** A `stream-error` event stops the stream and keeps the
  error line and what was received; before, the browser reconnected, the
  buffer was cleared and the error vanished. A failed stream shows *Try again*.
- **Pause** freezes the visible lines, not only the auto-scroll.
- **Logs tab** goes through `QueryState` and says so when a node reports no
  services.
- **Error boundary** is keyed on the page (context plus node), not the full
  path, so changing tab no longer remounts the page and drops keyboard focus.
- **Service rows** carry a real link to that service's logs.
- **etcd health** counts voting members against quorum: below quorum or with
  an active alarm is Failed; a quorum answering with a member or the leader
  unreachable is Degraded.
- The etcd page shows its header while loading or failing.
- `STATUS_TONE` knows the service states Talos reports (`Preparing`,
  `Starting`, `Stopping`, `Skipped`).
- `formatUsage` and `roleLabel` replace four and three copies of the same code.

## Still open from the review

- `screens.md` items the API has no data for: etcd Raft index and term,
  service "last message", system-disk badge, DB size sparkline.
- A refresh-failed alert renders above the page header (it comes from
  `QueryState`, which wraps the header).
- While data is stale after a failed refresh, status badges still show the
  last known state.
- Partition meters are absent while the disks query loads or fails.
- An unknown tab or service in the URL falls back without correcting the URL.
- Accessibility of design-system components that pre-date this work: `Tabs`
  has no arrow-key navigation or tab panels, the Pause button has no
  `aria-pressed`, `Meter` has no `aria-valuetext`.
- Each open Logs or Dmesg tab holds one HTTP/1.1 connection; about six
  streaming browser tabs on one origin would stall other requests.
- "All conditions met." and the log height (`60vh`) differ slightly from
  `screens.md`.
