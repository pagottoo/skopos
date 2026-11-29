# Skopos Frontend: Shell and Fleet Screen Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `make build && ./bin/skopos --demo` opens a real web UI: the application shell (sidebar, top bar, context selector, theme toggle) and the Fleet screen with a filterable, sortable node table.

**Architecture:** A Vite + React + TypeScript app in `web/`, built into `web/dist` and embedded in the Go binary. Screens are composed only from the design-system components already in `web/src/components`. Data comes from the existing `/api/v1` endpoints through TanStack Query with a 5-second refetch. All logic that can be wrong (formatting, status derivation, filtering, sorting) lives in pure functions with unit tests.

**Tech Stack:** React, React Router, TanStack Query, lucide-react, Vite, TypeScript, Vitest. Go standard library on the backend.

**Spec:** `docs/superpowers/specs/2026-11-28-skopos-design.md`
**Design system (read before any frontend task):** `docs/design-system/README.md`, `docs/design-system/screens.md`, `AGENTS.md`

**This is plan 3a.** Plan 3b adds node detail (six tabs, log streaming), the etcd screen, loading skeletons, the "updated N s ago" indicator and keyboard shortcuts. Until then those routes show a short "not built yet" card.

**Conventions for every task**

- Commands run from the repository root unless a step says otherwise.
- Work on a branch named `frontend-shell-fleet`.
- Commit messages are exactly as given. Do not add co-author trailers or any tool attribution.
- Package versions are not pinned in this plan: `npm install <name>` takes the current release and `package-lock.json` pins it. If a current release has a different import path or API from what the code here uses, adapt the code minimally and report it.
- Frontend rules from `AGENTS.md` apply: only `sk-*` classes and tokens, no hex colors or ad-hoc sizes in features, state always through `StatusBadge`, all UI text in `web/src/i18n/en.ts`.

---

## File map

| File | Responsibility |
|---|---|
| `internal/api/server.go`, `session.go` | Session reports `demo` and `version` |
| `internal/api/spa.go` | Clear message when the UI was not built |
| `cmd/skopos/main.go` | Passes demo flag and version to the API |
| `web/embed.go`, `web/dist/.gitkeep`, `.gitignore` | `web/dist` becomes build output, not source |
| `Makefile` | Builds and tests both halves; `make dev` runs both with hot reload |
| `web/package.json`, `tsconfig.json`, `vite.config.ts`, `index.html` | Frontend toolchain |
| `web/src/main.tsx` | Entry: styles, providers, router |
| `web/src/i18n/en.ts` | Every UI string |
| `web/src/api/types.ts` | TypeScript mirror of the Go JSON types |
| `web/src/api/client.ts` | `getJSON`, `ApiError` |
| `web/src/api/queries.ts` | TanStack Query hooks |
| `web/src/lib/format.ts` (+ test) | Bytes, percent, uptime formatting |
| `web/src/features/fleet/fleet.ts` (+ test) | Node status, summary, filter, sort |
| `web/src/features/fleet/NodeTable.tsx`, `FleetPage.tsx` | Fleet screen |
| `web/src/app/hooks.ts` | `useTheme`, `useMediaQuery` |
| `web/src/app/Shell.tsx`, `routes.tsx` | The single `AppShell`, routing |
| `web/src/components/data.tsx`, `primitives.tsx`, `web/src/styles/skopos.css`, `docs/design-system/components/DataTable.md` | Sortable headers in `DataTable`; `Unreachable` status tone |

---

### Task 1: Session reports demo mode and version

The sidebar footer shows the version and a "demo mode" badge, so the UI needs
both from the backend.

**Files:**
- Modify: `internal/api/server.go`, `internal/api/session.go`, `cmd/skopos/main.go`
- Test: `internal/api/server_test.go`

- [ ] **Step 1: Create the branch**

Run: `git switch -c frontend-shell-fleet`

- [ ] **Step 2: Write the failing test.** In `internal/api/server_test.go`, add `Demo: true` and `Version: "test"` to the `Config` literal inside `newTestHandler`, so it reads:

```go
func newTestHandler(r talos.Reader) http.Handler {
	return New(Config{
		Reader:       r,
		Resolver:     LocalResolver,
		AllowedHosts: map[string]bool{"example.com": true},
		UI:           fstest.MapFS{"index.html": {Data: []byte("<html>app</html>")}},
		Timeout:      time.Second,
		Demo:         true,
		Version:      "test",
	})
}
```

Then replace `TestSession` with:

```go
func TestSession(t *testing.T) {
	rec := get(t, newTestHandler(fake.New()), "/api/v1/session")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	got := decode[sessionResponse](t, rec)
	if got.Name != "local" || !slices.Equal(got.Permissions, []string{"read"}) {
		t.Fatalf("got %+v, want local with [read]", got)
	}
	if !got.Demo || got.Version != "test" {
		t.Fatalf("got demo=%v version=%q, want true and test", got.Demo, got.Version)
	}
}
```

- [ ] **Step 3: Run the test to verify it fails**

Run: `go test ./internal/api/`
Expected: FAIL, build errors `unknown field Demo in struct literal` and `got.Demo undefined`

- [ ] **Step 4: Add the fields.** In `internal/api/server.go`, replace the `Config` and `Server` types with:

```go
type Config struct {
	Reader       talos.Reader
	Resolver     Resolver
	AllowedHosts map[string]bool
	UI           fs.FS         // built frontend; nil serves no UI
	Timeout      time.Duration // limit for each non-streaming query
	Demo         bool          // true when serving built-in demo data
	Version      string        // shown in the UI
}

type Server struct {
	reader  talos.Reader
	timeout time.Duration
	demo    bool
	version string
}
```

and in `New`, replace the line that builds `s` with:

```go
	s := &Server{reader: cfg.Reader, timeout: cfg.Timeout, demo: cfg.Demo, version: cfg.Version}
```

- [ ] **Step 5: Return them.** Replace the contents of `internal/api/session.go` with:

```go
package api

import "net/http"

type sessionResponse struct {
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
	Demo        bool     `json:"demo"`
	Version     string   `json:"version"`
}

// session tells the UI who the caller is and what they may do, so it can hide
// what is not permitted, and which build it is talking to. The backend check
// in require is the real enforcement.
func (s *Server) session(w http.ResponseWriter, r *http.Request) {
	id := identityFrom(r.Context())
	writeJSON(w, http.StatusOK, sessionResponse{
		Name:        id.Name,
		Permissions: id.Permissions(),
		Demo:        s.demo,
		Version:     s.version,
	})
}
```

- [ ] **Step 6: Pass them from the command.** In `cmd/skopos/main.go`, add this declaration above `func main()`:

```go
// version is replaced at release time with -ldflags "-X main.version=...".
var version = "dev"
```

and add two fields to the `api.Config` literal in `run`:

```go
		Demo:         *demo,
		Version:      version,
```

- [ ] **Step 7: Run the tests to verify they pass**

Run: `gofmt -l . ; go test -race ./...`
Expected: no gofmt output; `ok` for `internal/api` and `internal/talos/fake`

- [ ] **Step 8: Commit**

```bash
git add internal/api cmd
git commit -m "feat(api): report demo mode and version in the session"
```

---

### Task 2: `web/dist` becomes build output

Today `web/dist/index.html` is a committed placeholder. From now on Vite writes
`web/dist`, so it must not be tracked, and a binary built without the frontend
must say so instead of serving a directory listing.

**Files:**
- Modify: `internal/api/spa.go`, `.gitignore`
- Delete: `web/dist/index.html`
- Create: `web/dist/.gitkeep`
- Test: `internal/api/spa_test.go`

- [ ] **Step 1: Write the failing test.** Append to `internal/api/spa_test.go`:

```go
func TestSPAWithoutABuiltUIExplainsInsteadOfListingFiles(t *testing.T) {
	ui := fstest.MapFS{".gitkeep": {Data: []byte{}}}
	for _, path := range []string{"/", "/nodes/cp-1"} {
		rec := httptest.NewRecorder()
		spa(ui).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusServiceUnavailable {
			t.Errorf("%s: status = %d, want 503", path, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "make build") {
			t.Errorf("%s: body %q does not say how to build the UI", path, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), ".gitkeep") {
			t.Errorf("%s: body lists files: %q", path, rec.Body.String())
		}
	}
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/api/ -run TestSPAWithoutABuiltUI`
Expected: FAIL with `status = 200, want 503`

- [ ] **Step 3: Replace the contents of `internal/api/spa.go` with:**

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
//
// A binary built without the frontend (plain `go build`) has no index.html;
// it answers with an explanation rather than a listing of the directory.
func spa(ui fs.FS) http.Handler {
	if _, err := fs.Stat(ui, "index.html"); err != nil {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "The Skopos web UI was not included in this build. "+
				"Build with `make build`. The API is available under /api/v1.",
				http.StatusServiceUnavailable)
		})
	}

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

Run: `go test ./internal/api/`
Expected: `ok  	github.com/pagottoo/skopos/internal/api`

- [ ] **Step 5: Stop tracking the build output**

```bash
git rm -q web/dist/index.html
touch web/dist/.gitkeep
```

Replace the contents of `.gitignore` with:

```gitignore
/bin/
node_modules/
.DS_Store

# Frontend build output. The .gitkeep keeps the directory so go:embed works
# before the frontend has been built.
/web/dist/*
!/web/dist/.gitkeep
```

- [ ] **Step 6: Verify Go still builds and the placeholder is gone**

Run: `go build ./... && go test ./... 2>&1 | tail -3 && git status --short`
Expected: tests `ok`; status shows `M .gitignore`, `M internal/api/spa.go`, `M internal/api/spa_test.go`, `D web/dist/index.html`, `?? web/dist/.gitkeep`

- [ ] **Step 7: Commit**

```bash
git add .gitignore internal/api web/dist
git commit -m "build: treat web/dist as build output and explain a missing UI"
```

---

### Task 3: Frontend toolchain

**Files:**
- Create: `web/package.json` (via npm), `web/tsconfig.json`, `web/vite.config.ts`, `web/index.html`, `web/src/main.tsx`
- Modify: `Makefile`

- [ ] **Step 1: Create the package and install dependencies**

```bash
cd web
npm init -y
npm pkg set name=skopos-web private=true type=module
npm pkg delete main keywords author license description
npm pkg set scripts.dev="vite" scripts.build="tsc --noEmit && vite build && touch dist/.gitkeep" scripts.typecheck="tsc --noEmit" scripts.test="vitest run"
npm install react react-dom react-router-dom @tanstack/react-query lucide-react
npm install -D vite @vitejs/plugin-react typescript vitest @types/react @types/react-dom
cd ..
```

Expected: `web/package.json`, `web/package-lock.json` and `web/node_modules/` exist. `npm init` adds a `scripts.test` placeholder; the `npm pkg set` line above overwrites it.

- [ ] **Step 2: Create `web/tsconfig.json`**

```json
{
  "compilerOptions": {
    "target": "ES2022",
    "lib": ["ES2022", "DOM", "DOM.Iterable"],
    "module": "ESNext",
    "moduleResolution": "bundler",
    "jsx": "react-jsx",
    "strict": true,
    "noEmit": true,
    "skipLibCheck": true,
    "isolatedModules": true,
    "types": ["vite/client"]
  },
  "include": ["src", "vite.config.ts"]
}
```

- [ ] **Step 3: Create `web/vite.config.ts`**

`changeOrigin` makes the dev proxy send `Host: 127.0.0.1:8080`, which the
backend's host check accepts.

```ts
import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";

export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      "/api": { target: "http://127.0.0.1:8080", changeOrigin: true },
    },
  },
  test: { environment: "node" },
});
```

- [ ] **Step 4: Create `web/index.html`**

The inline script sets the theme before first paint, so a light-theme user
does not see a dark flash.

```html
<!doctype html>
<html lang="en" data-theme="dark">
  <head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>Skopos</title>
    <script>
      try {
        var saved = localStorage.getItem("skopos-theme");
        var light = saved ? saved === "light" : matchMedia("(prefers-color-scheme: light)").matches;
        document.documentElement.dataset.theme = light ? "light" : "dark";
      } catch (e) {}
    </script>
  </head>
  <body>
    <div id="root"></div>
    <script type="module" src="/src/main.tsx"></script>
  </body>
</html>
```

- [ ] **Step 5: Create a minimal `web/src/main.tsx`** (replaced in Task 8; it proves the toolchain and the design-system styles work)

```tsx
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import "./styles/tokens.css";
import "./styles/skopos.css";
import { Card, StatusBadge } from "./components";

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <div className="sk-root">
      <Card title="Skopos">
        <StatusBadge status="Running" />
      </Card>
    </div>
  </StrictMode>,
);
```

- [ ] **Step 6: Type-check and build**

Run: `npm --prefix web run build && ls web/dist`
Expected: build succeeds; `web/dist` contains `index.html`, an `assets` directory and `.gitkeep`.

If `tsc` reports errors inside the existing files under `web/src/components`, fix them with the smallest change that keeps behaviour, and list each change in your report.

- [ ] **Step 7: Replace the contents of `Makefile` with** (recipe lines use tabs):

```makefile
.PHONY: dev dev-api dev-web test lint build web

# Backend on :8080 with demo data, frontend on :5173 with hot reload.
dev: web/node_modules
	$(MAKE) -j2 dev-api dev-web

dev-api:
	go run ./cmd/skopos --demo --allowed-hosts localhost:5173,127.0.0.1:5173

dev-web:
	npm --prefix web run dev

web/node_modules: web/package.json web/package-lock.json
	npm --prefix web ci
	@touch web/node_modules

web: web/node_modules
	npm --prefix web run build

test: web/node_modules
	go test -race ./...
	npm --prefix web test

lint: web/node_modules
	go vet ./...
	@test -z "$$(gofmt -l .)" || (echo "gofmt needed on:"; gofmt -l .; exit 1)
	npm --prefix web run typecheck

build: web
	go build -o bin/skopos ./cmd/skopos
```

- [ ] **Step 8: Verify the full build serves the UI**

`npm test` fails while there are no test files; that is expected until Task 5, so this step does not run `make test`.

```bash
make build
./bin/skopos --demo --listen 127.0.0.1:18080 &
SERVER=$!
sleep 1
curl -s http://127.0.0.1:18080/ | grep -c 'id="root"'
curl -s -o /dev/null -w "deep-link=%{http_code}\n" http://127.0.0.1:18080/c/demo
kill $SERVER
```

Expected: `1`, then `deep-link=200`.

- [ ] **Step 9: Commit**

```bash
git add Makefile web/package.json web/package-lock.json web/tsconfig.json web/vite.config.ts web/index.html web/src/main.tsx
git commit -m "build(web): add Vite, React and TypeScript toolchain"
```

If Step 6 required changes under `web/src/components`, add those files to the same commit.

---

### Task 4: Strings, API types and client

**Files:**
- Create: `web/src/i18n/en.ts`, `web/src/api/types.ts`, `web/src/api/client.ts`, `web/src/api/queries.ts`

- [ ] **Step 1: Create `web/src/i18n/en.ts`**

```ts
/** Every string shown in the UI. Screens import `t`; no loose text in components. */
export const t = {
  common: {
    loading: "Loading…",
    tryAgain: "Try again",
    notBuiltYet: "This screen is not built yet.",
    missing: "—",
  },
  shell: {
    sectionCluster: "Cluster",
    navFleet: "Fleet",
    navEtcd: "etcd",
    context: "Context",
    demoMode: "demo mode",
    useLightTheme: "Switch to light theme",
    useDarkTheme: "Switch to dark theme",
  },
  errors: {
    contextFailed: (ctx: string) => `Could not load context ${ctx}`,
    contextsFailed: "Could not load the list of contexts",
  },
  fleet: {
    crumbContexts: "Contexts",
    controlPlane: (n: number) => `${n} control plane`,
    workers: (n: number) => (n === 1 ? "1 worker" : `${n} workers`),
    unreachableTitle: (n: number) => (n === 1 ? "1 node unreachable" : `${n} nodes unreachable`),
    metricNodesReady: "Nodes ready",
    metricTalos: "Talos version",
    metricTalosMixed: (n: number) => `${n} versions in use`,
    metricCpu: "Cluster CPU",
    metricMemory: "Cluster memory",
    tableTitle: "Nodes",
    tableCount: (shown: number, total: number) =>
      shown === total ? `${total} nodes` : `${shown} of ${total} nodes`,
    tableEmpty: "No nodes match the filter.",
    filterPlaceholder: "Filter by name or IP",
    filterLabel: "Filter nodes",
    roleLabel: "Role",
    roleAll: "All roles",
    roleControlPlane: "Control plane",
    roleWorker: "Worker",
    statusLabel: "Status",
    statusAll: "All statuses",
    statusOk: "Running",
    statusProblem: "With problems",
    colHostname: "Hostname",
    colRole: "Role",
    colStatus: "Status",
    colIP: "IP",
    colTalos: "Talos",
    colKubelet: "Kubelet",
    colCpu: "CPU",
    colMemory: "Memory",
    colUptime: "Uptime",
  },
};
```

- [ ] **Step 2: Create `web/src/api/types.ts`**

These mirror `internal/talos/types.go` and `internal/api/session.go`. They are
`type` aliases, not interfaces, so they satisfy `DataTable`'s row constraint.

```ts
export type Session = {
  name: string;
  permissions: string[];
  demo: boolean;
  version: string;
};

export type ContextList = {
  contexts: string[];
  default: string;
};

export type Role = "controlplane" | "worker";

export type Node = {
  hostname: string;
  role: Role;
  addresses: string[];
  talosVersion?: string;
  kubeletVersion?: string;
  stage?: string;
  ready: boolean;
  /** 0 to 1 */
  cpuUsage: number;
  memoryUsedBytes: number;
  memoryTotalBytes: number;
  uptimeSeconds: number;
  /** Set when the node could not be queried; the node's own fields are then empty. */
  error?: string;
};

export type Cluster = {
  name: string;
  nodes: Node[];
};
```

- [ ] **Step 3: Create `web/src/api/client.ts`**

```ts
/** An error response from the API, carrying the backend's error envelope. */
export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
    message: string,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

/** GET a JSON resource under /api/v1. Throws ApiError on a non-2xx response. */
export async function getJSON<T>(path: string): Promise<T> {
  const res = await fetch(`/api/v1${path}`, { headers: { Accept: "application/json" } });
  const body = await res.json().catch(() => null);
  if (!res.ok) {
    throw new ApiError(res.status, body?.error?.code ?? "unknown", body?.error?.message ?? res.statusText);
  }
  return body as T;
}
```

- [ ] **Step 4: Create `web/src/api/queries.ts`**

```ts
import { useQuery } from "@tanstack/react-query";
import { getJSON } from "./client";
import type { Cluster, ContextList, Session } from "./types";

/** How often live data is refetched. */
const REFRESH_MS = 5000;

const enc = encodeURIComponent;

export function useSession() {
  return useQuery({ queryKey: ["session"], queryFn: () => getJSON<Session>("/session"), staleTime: Infinity });
}

export function useContexts() {
  return useQuery({ queryKey: ["contexts"], queryFn: () => getJSON<ContextList>("/contexts"), staleTime: Infinity });
}

export function useCluster(ctx: string) {
  return useQuery({
    queryKey: ["cluster", ctx],
    queryFn: () => getJSON<Cluster>(`/contexts/${enc(ctx)}/cluster`),
    refetchInterval: REFRESH_MS,
    enabled: ctx !== "",
  });
}
```

- [ ] **Step 5: Type-check**

Run: `npm --prefix web run typecheck`
Expected: no output, exit code 0

- [ ] **Step 6: Commit**

```bash
git add web/src/i18n web/src/api
git commit -m "feat(web): add string catalog, API types and query hooks"
```

---

### Task 5: Formatting helpers

**Files:**
- Create: `web/src/lib/format.ts`
- Test: `web/src/lib/format.test.ts`

- [ ] **Step 1: Write the failing test, `web/src/lib/format.test.ts`**

```ts
import { describe, expect, it } from "vitest";
import { formatBytes, formatPercent, formatUptime } from "./format";

describe("formatBytes", () => {
  it("uses GiB with one decimal from 1 GiB up", () => {
    expect(formatBytes(3 * 2 ** 30)).toBe("3.0 GiB");
    expect(formatBytes(1.5 * 2 ** 30)).toBe("1.5 GiB");
  });
  it("uses whole MiB below 1 GiB", () => {
    expect(formatBytes(100 * 2 ** 20)).toBe("100 MiB");
    expect(formatBytes(0)).toBe("0 MiB");
  });
});

describe("formatPercent", () => {
  it("rounds a 0-1 ratio to a whole percentage", () => {
    expect(formatPercent(0.21)).toBe("21%");
    expect(formatPercent(0.625)).toBe("63%");
    expect(formatPercent(0)).toBe("0%");
  });
});

describe("formatUptime", () => {
  it("shows days and hours from one day up", () => {
    expect(formatUptime(1_209_600)).toBe("14d 0h");
    expect(formatUptime(90_000)).toBe("1d 1h");
  });
  it("shows hours and minutes below one day", () => {
    expect(formatUptime(3_660)).toBe("1h 1m");
  });
  it("shows minutes below one hour", () => {
    expect(formatUptime(125)).toBe("2m");
    expect(formatUptime(0)).toBe("0m");
  });
});
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `npm --prefix web test`
Expected: FAIL, cannot resolve `./format`

- [ ] **Step 3: Create `web/src/lib/format.ts`**

```ts
const GIB = 2 ** 30;
const MIB = 2 ** 20;

export function formatBytes(bytes: number): string {
  if (bytes >= GIB) return `${(bytes / GIB).toFixed(1)} GiB`;
  return `${Math.round(bytes / MIB)} MiB`;
}

/** Formats a 0-1 ratio as a whole percentage. */
export function formatPercent(ratio: number): string {
  return `${Math.round(ratio * 100)}%`;
}

export function formatUptime(seconds: number): string {
  const minutes = Math.floor(seconds / 60);
  const hours = Math.floor(minutes / 60);
  const days = Math.floor(hours / 24);
  if (days > 0) return `${days}d ${hours % 24}h`;
  if (hours > 0) return `${hours}h ${minutes % 60}m`;
  return `${minutes}m`;
}
```

- [ ] **Step 4: Run the test to verify it passes**

Run: `npm --prefix web test`
Expected: all tests in `format.test.ts` pass

- [ ] **Step 5: Commit**

```bash
git add web/src/lib
git commit -m "feat(web): add byte, percent and uptime formatting"
```

---

### Task 6: Fleet logic

Everything the Fleet screen decides, as pure functions: a node's status, the
cluster summary, filtering and sorting.

**Files:**
- Create: `web/src/features/fleet/fleet.ts`
- Test: `web/src/features/fleet/fleet.test.ts`

- [ ] **Step 1: Write the failing test, `web/src/features/fleet/fleet.test.ts`**

```ts
import { describe, expect, it } from "vitest";
import type { Node } from "../../api/types";
import { clusterHealth, filterNodes, nodeStatus, sortNodes, summarize } from "./fleet";

function node(over: Partial<Node>): Node {
  return {
    hostname: "n",
    role: "worker",
    addresses: ["10.0.0.1"],
    talosVersion: "v1.9.5",
    kubeletVersion: "v1.32.3",
    stage: "running",
    ready: true,
    cpuUsage: 0.1,
    memoryUsedBytes: 1,
    memoryTotalBytes: 4,
    uptimeSeconds: 100,
    ...over,
  };
}

const cp1 = node({ hostname: "cp-1", role: "controlplane", addresses: ["10.5.0.2"], cpuUsage: 0.2 });
const w1 = node({ hostname: "worker-1", addresses: ["10.5.0.5"], talosVersion: "v1.9.4", cpuUsage: 0.6 });
const w10 = node({ hostname: "worker-10", addresses: ["10.5.0.14"], cpuUsage: 0.4 });
const down: Node = {
  hostname: "worker-2",
  role: "worker",
  addresses: ["10.5.0.6"],
  ready: false,
  cpuUsage: 0,
  memoryUsedBytes: 0,
  memoryTotalBytes: 0,
  uptimeSeconds: 0,
  error: "connection refused",
};
const all = [w10, down, cp1, w1];

describe("nodeStatus", () => {
  it("is Unreachable when the node has an error, whatever else it says", () => {
    expect(nodeStatus(down)).toBe("Unreachable");
    expect(nodeStatus(node({ error: "x", ready: true }))).toBe("Unreachable");
  });
  it("is NotReady when reachable but not ready", () => {
    expect(nodeStatus(node({ ready: false }))).toBe("NotReady");
  });
  it("is the capitalised stage otherwise", () => {
    expect(nodeStatus(node({ stage: "running" }))).toBe("Running");
    expect(nodeStatus(node({ stage: "booting" }))).toBe("Booting");
    expect(nodeStatus(node({ stage: undefined }))).toBe("Unknown");
  });
});

describe("clusterHealth", () => {
  it("is Healthy only when every node is Running", () => {
    expect(clusterHealth([cp1, w1])).toBe("Healthy");
    expect(clusterHealth(all)).toBe("Degraded");
    expect(clusterHealth([node({ stage: "booting" })])).toBe("Degraded");
  });
});

describe("summarize", () => {
  it("counts roles and readiness and lists distinct versions", () => {
    const s = summarize(all);
    expect(s.total).toBe(4);
    expect(s.running).toBe(3);
    expect(s.controlPlanes).toBe(1);
    expect(s.workers).toBe(3);
    expect(s.unreachable).toEqual([down]);
    expect(s.talosVersions).toEqual(["v1.9.4", "v1.9.5"]);
  });
  it("averages CPU and sums memory over reachable nodes only", () => {
    const s = summarize(all);
    expect(s.cpuUsage).toBeCloseTo((0.4 + 0.2 + 0.6) / 3);
    expect(s.memoryUsedBytes).toBe(3);
    expect(s.memoryTotalBytes).toBe(12);
  });
  it("reports zero usage when no node is reachable", () => {
    expect(summarize([down]).cpuUsage).toBe(0);
  });
});

describe("filterNodes", () => {
  it("matches hostname or address, case-insensitively", () => {
    expect(filterNodes(all, { q: "CP-", role: "", status: "" })).toEqual([cp1]);
    expect(filterNodes(all, { q: "10.5.0.6", role: "", status: "" })).toEqual([down]);
  });
  it("filters by role", () => {
    expect(filterNodes(all, { q: "", role: "controlplane", status: "" })).toEqual([cp1]);
  });
  it("filters by status group", () => {
    expect(filterNodes(all, { q: "", role: "", status: "problem" })).toEqual([down]);
    expect(filterNodes(all, { q: "", role: "", status: "ok" })).toEqual([w10, cp1, w1]);
  });
  it("combines filters", () => {
    expect(filterNodes(all, { q: "worker", role: "worker", status: "ok" })).toEqual([w10, w1]);
  });
});

describe("sortNodes", () => {
  it("sorts hostnames naturally, so worker-2 comes before worker-10", () => {
    expect(sortNodes(all, "hostname", "asc").map((n) => n.hostname)).toEqual([
      "cp-1",
      "worker-1",
      "worker-2",
      "worker-10",
    ]);
  });
  it("sorts by CPU descending, with unreachable nodes last", () => {
    expect(sortNodes(all, "cpu", "desc").map((n) => n.hostname)).toEqual([
      "worker-1",
      "worker-10",
      "cp-1",
      "worker-2",
    ]);
  });
  it("keeps unreachable nodes last when ascending too", () => {
    expect(sortNodes(all, "cpu", "asc").map((n) => n.hostname)).toEqual([
      "cp-1",
      "worker-10",
      "worker-1",
      "worker-2",
    ]);
  });
  it("does not mutate its input", () => {
    const input = [...all];
    sortNodes(input, "hostname", "asc");
    expect(input).toEqual(all);
  });
});
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `npm --prefix web test`
Expected: FAIL, cannot resolve `./fleet`

- [ ] **Step 3: Create `web/src/features/fleet/fleet.ts`**

```ts
import type { Node } from "../../api/types";

/**
 * The single status word shown for a node. The result is passed to
 * StatusBadge, so every value it can return must be in STATUS_TONE.
 */
export function nodeStatus(n: Node): string {
  if (n.error) return "Unreachable";
  if (!n.ready) return "NotReady";
  if (!n.stage) return "Unknown";
  return n.stage[0].toUpperCase() + n.stage.slice(1);
}

const isRunning = (n: Node) => nodeStatus(n) === "Running";

export function clusterHealth(nodes: Node[]): "Healthy" | "Degraded" {
  return nodes.every(isRunning) ? "Healthy" : "Degraded";
}

export type FleetSummary = {
  total: number;
  running: number;
  controlPlanes: number;
  workers: number;
  unreachable: Node[];
  talosVersions: string[];
  /** Mean of reachable nodes, 0 to 1. */
  cpuUsage: number;
  memoryUsedBytes: number;
  memoryTotalBytes: number;
};

export function summarize(nodes: Node[]): FleetSummary {
  const reachable = nodes.filter((n) => !n.error);
  const sum = (pick: (n: Node) => number) => reachable.reduce((acc, n) => acc + pick(n), 0);
  const versions = new Set(reachable.map((n) => n.talosVersion).filter((v): v is string => !!v));
  return {
    total: nodes.length,
    running: nodes.filter(isRunning).length,
    controlPlanes: nodes.filter((n) => n.role === "controlplane").length,
    workers: nodes.filter((n) => n.role === "worker").length,
    unreachable: nodes.filter((n) => !!n.error),
    talosVersions: [...versions].sort(),
    cpuUsage: reachable.length ? sum((n) => n.cpuUsage) / reachable.length : 0,
    memoryUsedBytes: sum((n) => n.memoryUsedBytes),
    memoryTotalBytes: sum((n) => n.memoryTotalBytes),
  };
}

export type NodeFilter = {
  /** Substring of hostname or address. */
  q: string;
  /** "" for any role. */
  role: string;
  /** "" for any, "ok" for Running, "problem" for everything else. */
  status: string;
};

export function filterNodes(nodes: Node[], f: NodeFilter): Node[] {
  const q = f.q.trim().toLowerCase();
  return nodes.filter((n) => {
    if (q && !n.hostname.toLowerCase().includes(q) && !n.addresses.some((a) => a.includes(q))) return false;
    if (f.role && n.role !== f.role) return false;
    if (f.status === "ok" && !isRunning(n)) return false;
    if (f.status === "problem" && isRunning(n)) return false;
    return true;
  });
}

export const SORT_KEYS = ["hostname", "role", "status", "talos", "cpu", "memory", "uptime"] as const;
export type SortKey = (typeof SORT_KEYS)[number];
export type SortDir = "asc" | "desc";

const naturally = new Intl.Collator("en", { numeric: true, sensitivity: "base" });

/** The value a node is sorted by. Unreachable nodes have no metrics: null. */
function sortValue(n: Node, key: SortKey): string | number | null {
  switch (key) {
    case "hostname":
      return n.hostname;
    case "role":
      return n.role;
    case "status":
      return nodeStatus(n);
    case "talos":
      return n.talosVersion ?? null;
    case "cpu":
      return n.error ? null : n.cpuUsage;
    case "memory":
      return n.error || !n.memoryTotalBytes ? null : n.memoryUsedBytes / n.memoryTotalBytes;
    case "uptime":
      return n.error ? null : n.uptimeSeconds;
  }
}

/** Returns a sorted copy. Nodes without a value for the key always come last. */
export function sortNodes(nodes: Node[], key: SortKey, dir: SortDir): Node[] {
  const sign = dir === "asc" ? 1 : -1;
  return [...nodes].sort((a, b) => {
    const va = sortValue(a, key);
    const vb = sortValue(b, key);
    if (va === null || vb === null) return va === vb ? 0 : va === null ? 1 : -1;
    const cmp = typeof va === "number" && typeof vb === "number" ? va - vb : naturally.compare(String(va), String(vb));
    return sign * cmp || naturally.compare(a.hostname, b.hostname);
  });
}
```

- [ ] **Step 4: Run the tests to verify they pass**

Run: `npm --prefix web test && npm --prefix web run typecheck`
Expected: all tests pass; no type errors

- [ ] **Step 5: Commit**

```bash
git add web/src/features/fleet
git commit -m "feat(web): add fleet status, summary, filter and sort logic"
```

---

### Task 7: Design system: sortable table headers and the Unreachable status

The Fleet table sorts by clicking a header, and shows a status the design
system does not know yet. Both are added to the design system itself, as its
rules require, not worked around in the feature.

**Files:**
- Modify: `web/src/components/primitives.tsx`, `web/src/components/data.tsx`, `web/src/styles/skopos.css`, `docs/design-system/components/DataTable.md`, `docs/design-system/components/Badge.md`

- [ ] **Step 1: Add the status.** In `web/src/components/primitives.tsx`, in `STATUS_TONE`, replace the line

```ts
  Failed: "danger", NotReady: "danger", Unhealthy: "danger", Stopped: "danger", Unknown: "neutral",
```

with

```ts
  Failed: "danger", NotReady: "danger", Unhealthy: "danger", Stopped: "danger", Unreachable: "danger", Unknown: "neutral",
```

- [ ] **Step 2: Add sorting to `DataTable`.** In `web/src/components/data.tsx`, replace everything from `/* ---------- DataTable ---------- */` up to (not including) `/* ---------- KeyValue ---------- */` with:

```tsx
/* ---------- DataTable ---------- */
export type Column<T> = {
  key: string;
  header: string;
  /** "primary" = the row's identity (node name); "mono" = IPs, versions, hashes; "num" = right-aligned numbers */
  kind?: "primary" | "mono" | "num";
  width?: number | string;
  /** The header becomes a button that calls onSort with this column's key. */
  sortable?: boolean;
  render?: (row: T) => React.ReactNode;
};
export type TableSort = { key: string; dir: "asc" | "desc" };
export type DataTableProps<T> = {
  columns: Column<T>[];
  rows: T[];
  rowKey: (row: T) => string;
  selectedKey?: string;
  onRowClick?: (row: T) => void;
  /** The current sort, shown as an arrow on its column. The caller sorts the rows. */
  sort?: TableSort;
  onSort?: (key: string) => void;
  empty?: React.ReactNode;
  maxHeight?: number | string;
};
export function DataTable<T extends Record<string, any>>({ columns, rows, rowKey, selectedKey, onRowClick, sort, onSort, empty = "Nothing here yet.", maxHeight }: DataTableProps<T>) {
  return (
    <div className="sk-table-wrap" style={{ maxHeight }}>
      <table className="sk-table">
        <thead>
          <tr>
            {columns.map((c) => {
              const active = sort?.key === c.key ? sort : undefined;
              return (
                <th key={c.key} className={cx(c.kind === "num" && "sk-td--num")} style={{ width: c.width }} aria-sort={active ? (active.dir === "asc" ? "ascending" : "descending") : undefined}>
                  {c.sortable && onSort ? (
                    <button type="button" className="sk-table__sort" onClick={() => onSort(c.key)}>
                      {c.header}
                      <span className="sk-table__sort-dir" aria-hidden="true">{active ? (active.dir === "asc" ? "↑" : "↓") : ""}</span>
                    </button>
                  ) : c.header}
                </th>
              );
            })}
          </tr>
        </thead>
        <tbody>
          {rows.length === 0 ? (
            <tr><td colSpan={columns.length} className="sk-table__empty">{empty}</td></tr>
          ) : rows.map((r) => {
            const k = rowKey(r);
            return (
              <tr key={k} aria-selected={selectedKey === k || undefined} onClick={onRowClick ? () => onRowClick(r) : undefined} style={onRowClick ? { cursor: "pointer" } : undefined}>
                {columns.map((c) => (
                  <td key={c.key} className={cx(c.kind && `sk-td--${c.kind}`)}>{c.render ? c.render(r) : String(r[c.key] ?? "—")}</td>
                ))}
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}

```

- [ ] **Step 3: Style the header button.** In `web/src/styles/skopos.css`, find the rule that starts with `.sk-table td.sk-td--num, .sk-table th.sk-td--num` and add these rules on the lines after it:

```css
.sk-table__sort { all: unset; cursor: pointer; display: inline-flex; align-items: center; gap: var(--space-1); }
.sk-table__sort:hover { color: var(--ink-100); }
.sk-table__sort:focus-visible { outline: 2px solid var(--focus); outline-offset: 2px; border-radius: var(--radius-sm); }
.sk-table__sort-dir { display: inline-block; width: 1em; color: var(--beacon-text); }
```

Confirm each token exists before relying on it: `grep -c -E '^\s*--(space-1|ink-100|focus|radius-sm|beacon-text):' web/src/styles/tokens.css` must print a number of at least 5. If a token is missing, stop and report it rather than inventing a value.

- [ ] **Step 4: Document both.** In `docs/design-system/components/DataTable.md`, append this bullet to the list:

```markdown
- Sorting: mark a column `sortable`, pass `sort` ({key, dir}) and `onSort`. The table only shows the arrow and sets `aria-sort`; the caller sorts `rows` and keeps the sort in the URL.
```

In `docs/design-system/components/Badge.md`, replace

```markdown
`danger` Failed/NotReady/Stopped
```

with

```markdown
`danger` Failed/NotReady/Stopped/Unreachable
```

- [ ] **Step 5: Type-check and build**

Run: `npm --prefix web run build`
Expected: build succeeds

- [ ] **Step 6: Commit**

```bash
git add web/src/components web/src/styles/skopos.css docs/design-system/components
git commit -m "feat(design-system): add sortable table headers and Unreachable status"
```

---

### Task 8: Application shell and routing

**Files:**
- Create: `web/src/app/hooks.ts`, `web/src/app/Shell.tsx`, `web/src/app/routes.tsx`
- Modify: `web/src/main.tsx` (replace)

- [ ] **Step 1: Create `web/src/app/hooks.ts`**

```ts
import { useEffect, useState } from "react";

export type Theme = "dark" | "light";

const THEME_KEY = "skopos-theme";

/** The current theme and a function that switches it. index.html sets the initial value. */
export function useTheme(): [Theme, () => void] {
  const [theme, setTheme] = useState<Theme>(() =>
    document.documentElement.dataset.theme === "light" ? "light" : "dark",
  );
  const toggle = () => {
    const next: Theme = theme === "dark" ? "light" : "dark";
    document.documentElement.dataset.theme = next;
    try {
      localStorage.setItem(THEME_KEY, next);
    } catch {
      // Storage can be unavailable (private mode); the theme still applies for this visit.
    }
    setTheme(next);
  };
  return [theme, toggle];
}

export function useMediaQuery(query: string): boolean {
  const [matches, setMatches] = useState(() => window.matchMedia(query).matches);
  useEffect(() => {
    const mq = window.matchMedia(query);
    const update = () => setMatches(mq.matches);
    update();
    mq.addEventListener("change", update);
    return () => mq.removeEventListener("change", update);
  }, [query]);
  return matches;
}
```

- [ ] **Step 2: Create `web/src/app/Shell.tsx`**

```tsx
import { useEffect } from "react";
import { Outlet, useLocation, useNavigate, useParams } from "react-router-dom";
import { Database, Moon, Server, Sun } from "lucide-react";
import { useCluster, useContexts, useSession } from "../api/queries";
import { AppShell, Badge, Button, Select, StatusBadge, TopbarSpacer } from "../components";
import { clusterHealth, nodeStatus } from "../features/fleet/fleet";
import { t } from "../i18n/en";
import { useMediaQuery, useTheme } from "./hooks";

const ICON = { size: 16, strokeWidth: 1.75, "aria-hidden": true } as const;

/**
 * Design-system components render plain <a href> links (breadcrumbs). This
 * turns a click on any same-origin link into client-side navigation, so they
 * do not reload the page.
 */
function useClientSideLinks() {
  const navigate = useNavigate();
  useEffect(() => {
    const onClick = (e: MouseEvent) => {
      if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
      const link = (e.target as Element).closest?.("a[href]") as HTMLAnchorElement | null;
      if (!link || link.target || link.origin !== window.location.origin) return;
      if (link.pathname.startsWith("/api/")) return;
      e.preventDefault();
      navigate(link.pathname + link.search);
    };
    document.addEventListener("click", onClick);
    return () => document.removeEventListener("click", onClick);
  }, [navigate]);
}

/** The single AppShell. Pages render inside it through <Outlet />. */
export function Shell() {
  const { ctx = "" } = useParams();
  const navigate = useNavigate();
  const { pathname } = useLocation();
  const session = useSession();
  const contexts = useContexts();
  const cluster = useCluster(ctx);
  const collapsed = useMediaQuery("(max-width: 1100px)");
  const [theme, toggleTheme] = useTheme();
  useClientSideLinks();

  const base = `/c/${encodeURIComponent(ctx)}`;
  const problems = cluster.data?.nodes.filter((n) => nodeStatus(n) !== "Running").length ?? 0;

  // ponytail: a native select stands in for the design system's ContextSwitcher
  // popover. Build the popover when someone has enough contexts to need search.
  const contextSelect = (
    <Select
      aria-label={t.shell.context}
      value={ctx}
      onChange={(e) => navigate(`/c/${encodeURIComponent(e.target.value)}`)}
      options={(contexts.data?.contexts ?? [ctx]).map((c) => ({ value: c, label: c }))}
    />
  );

  return (
    <AppShell
      collapsed={collapsed}
      current={pathname.startsWith(`${base}/etcd`) ? "etcd" : "fleet"}
      onNavigate={(id) => navigate(id === "etcd" ? `${base}/etcd` : base)}
      nav={[
        {
          id: "fleet",
          label: t.shell.navFleet,
          section: t.shell.sectionCluster,
          icon: <Server {...ICON} />,
          badge: problems > 0 ? <Badge tone="danger">{problems}</Badge> : undefined,
        },
        { id: "etcd", label: t.shell.navEtcd, section: t.shell.sectionCluster, icon: <Database {...ICON} /> },
      ]}
      topbar={
        <>
          {contextSelect}
          {cluster.data && <StatusBadge status={clusterHealth(cluster.data.nodes)} />}
          <TopbarSpacer />
          <Button
            variant="ghost"
            iconOnly
            icon={theme === "dark" ? <Sun {...ICON} /> : <Moon {...ICON} />}
            aria-label={theme === "dark" ? t.shell.useLightTheme : t.shell.useDarkTheme}
            onClick={toggleTheme}
          />
        </>
      }
      footer={
        session.data && (
          <div className="sk-stack">
            <span>skopos {session.data.version}</span>
            {session.data.demo && <Badge tone="info">{t.shell.demoMode}</Badge>}
          </div>
        )
      }
    >
      <Outlet />
    </AppShell>
  );
}
```

- [ ] **Step 3: Create `web/src/app/routes.tsx`**

`FleetPage` is created in Task 9; until then the index route shows the same
"not built yet" card as the other screens, so this task builds on its own.

```tsx
import { Navigate, Route, Routes } from "react-router-dom";
import { useContexts } from "../api/queries";
import { Alert, Button, Card } from "../components";
import { t } from "../i18n/en";
import { Shell } from "./Shell";

/** "/" has no context yet: send the user to the default one. */
function DefaultContextRedirect() {
  const contexts = useContexts();
  if (contexts.isPending) {
    return <div className="sk-root sk-main__inner">{t.common.loading}</div>;
  }
  if (contexts.isError) {
    return (
      <div className="sk-root sk-main__inner">
        <Alert
          tone="danger"
          title={t.errors.contextsFailed}
          actions={<Button size="sm" onClick={() => contexts.refetch()}>{t.common.tryAgain}</Button>}
        >
          <code className="sk-inline-code">{contexts.error.message}</code>
        </Alert>
      </div>
    );
  }
  return <Navigate to={`/c/${encodeURIComponent(contexts.data.default)}`} replace />;
}

function NotBuiltYet() {
  return <Card>{t.common.notBuiltYet}</Card>;
}

export function AppRoutes() {
  return (
    <Routes>
      <Route path="/" element={<DefaultContextRedirect />} />
      <Route path="/c/:ctx" element={<Shell />}>
        <Route index element={<NotBuiltYet />} />
        <Route path="etcd" element={<NotBuiltYet />} />
        <Route path="nodes/:node/:tab?" element={<NotBuiltYet />} />
      </Route>
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  );
}
```

- [ ] **Step 4: Replace the contents of `web/src/main.tsx` with:**

```tsx
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { BrowserRouter } from "react-router-dom";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import "./styles/tokens.css";
import "./styles/skopos.css";
import { AppRoutes } from "./app/routes";

// The API is local and polled every few seconds, so a failed request is
// simply shown; the next poll is the retry.
const queryClient = new QueryClient({
  defaultOptions: { queries: { retry: false, refetchOnWindowFocus: false } },
});

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <AppRoutes />
      </BrowserRouter>
    </QueryClientProvider>
  </StrictMode>,
);
```

- [ ] **Step 5: Type-check and build**

Run: `npm --prefix web run build`
Expected: build succeeds

- [ ] **Step 6: Commit**

```bash
git add web/src/app web/src/main.tsx
git commit -m "feat(web): add application shell, theme toggle and routing"
```

---

### Task 9: Fleet screen

**Files:**
- Create: `web/src/features/fleet/NodeTable.tsx`, `web/src/features/fleet/FleetPage.tsx`
- Modify: `web/src/app/routes.tsx`

- [ ] **Step 1: Create `web/src/features/fleet/NodeTable.tsx`**

```tsx
import { useNavigate } from "react-router-dom";
import type { Node } from "../../api/types";
import { Badge, DataTable, StatusBadge, type Column, type TableSort } from "../../components";
import { t } from "../../i18n/en";
import { formatBytes, formatPercent, formatUptime } from "../../lib/format";
import { nodeStatus } from "./fleet";

/** Shows a value from a reachable node, or the "missing" dash. */
const metric = (n: Node, value: () => string) => (n.error ? t.common.missing : value());

const columns: Column<Node>[] = [
  { key: "hostname", header: t.fleet.colHostname, kind: "primary", sortable: true },
  {
    key: "role",
    header: t.fleet.colRole,
    sortable: true,
    render: (n) =>
      n.role === "controlplane" ? (
        <Badge tone="beacon">{t.fleet.roleControlPlane}</Badge>
      ) : (
        <Badge tone="outline">{t.fleet.roleWorker}</Badge>
      ),
  },
  {
    key: "status",
    header: t.fleet.colStatus,
    sortable: true,
    // The connection error is available on hover; the Alert above the table shows it too.
    render: (n) => (
      <span title={n.error}>
        <StatusBadge status={nodeStatus(n)} />
      </span>
    ),
  },
  { key: "ip", header: t.fleet.colIP, kind: "mono", render: (n) => n.addresses[0] ?? t.common.missing },
  { key: "talos", header: t.fleet.colTalos, kind: "mono", sortable: true, render: (n) => n.talosVersion ?? t.common.missing },
  { key: "kubelet", header: t.fleet.colKubelet, kind: "mono", render: (n) => n.kubeletVersion ?? t.common.missing },
  { key: "cpu", header: t.fleet.colCpu, kind: "num", sortable: true, render: (n) => metric(n, () => formatPercent(n.cpuUsage)) },
  {
    key: "memory",
    header: t.fleet.colMemory,
    kind: "num",
    sortable: true,
    render: (n) => metric(n, () => `${formatBytes(n.memoryUsedBytes)} / ${formatBytes(n.memoryTotalBytes)}`),
  },
  { key: "uptime", header: t.fleet.colUptime, kind: "num", sortable: true, render: (n) => metric(n, () => formatUptime(n.uptimeSeconds)) },
];

export type NodeTableProps = {
  ctx: string;
  nodes: Node[];
  sort: TableSort;
  onSort: (key: string) => void;
};

export function NodeTable({ ctx, nodes, sort, onSort }: NodeTableProps) {
  const navigate = useNavigate();
  return (
    <DataTable
      columns={columns}
      rows={nodes}
      rowKey={(n) => n.hostname}
      sort={sort}
      onSort={onSort}
      onRowClick={(n) => navigate(`/c/${encodeURIComponent(ctx)}/nodes/${encodeURIComponent(n.hostname)}`)}
      empty={t.fleet.tableEmpty}
    />
  );
}
```

- [ ] **Step 2: Create `web/src/features/fleet/FleetPage.tsx`**

Filter and sort live in the URL (`?q=&role=&status=&sort=&dir=`), so a reload
or a shared link keeps the view.

```tsx
import { useParams, useSearchParams } from "react-router-dom";
import { Cpu, MemoryStick, Server } from "lucide-react";
import { useCluster } from "../../api/queries";
import { Alert, Button, Card, Input, Metric, PageHeader, Select, StatusBadge } from "../../components";
import { t } from "../../i18n/en";
import { formatBytes, formatPercent } from "../../lib/format";
import { NodeTable } from "./NodeTable";
import { SORT_KEYS, clusterHealth, filterNodes, sortNodes, summarize, type SortDir, type SortKey } from "./fleet";

const ICON = { size: 14, strokeWidth: 1.75, "aria-hidden": true } as const;

export function FleetPage() {
  const { ctx = "" } = useParams();
  const cluster = useCluster(ctx);
  const [params, setParams] = useSearchParams();

  const filter = { q: params.get("q") ?? "", role: params.get("role") ?? "", status: params.get("status") ?? "" };
  const sortParam = params.get("sort") ?? "";
  const sortKey: SortKey = (SORT_KEYS as readonly string[]).includes(sortParam) ? (sortParam as SortKey) : "hostname";
  const sortDir: SortDir = params.get("dir") === "desc" ? "desc" : "asc";

  /** Sets or clears one URL parameter without adding a history entry. */
  const setParam = (changes: Record<string, string>) => {
    const next = new URLSearchParams(params);
    for (const [key, value] of Object.entries(changes)) {
      if (value) next.set(key, value);
      else next.delete(key);
    }
    setParams(next, { replace: true });
  };

  const onSort = (key: string) =>
    setParam({ sort: key, dir: key === sortKey && sortDir === "asc" ? "desc" : "" });

  if (cluster.isPending) {
    return <Card>{t.common.loading}</Card>;
  }
  if (cluster.isError) {
    return (
      <Alert
        tone="danger"
        title={t.errors.contextFailed(ctx)}
        actions={<Button size="sm" onClick={() => cluster.refetch()}>{t.common.tryAgain}</Button>}
      >
        <code className="sk-inline-code">{cluster.error.message}</code>
      </Alert>
    );
  }

  const { name, nodes } = cluster.data;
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
          s.talosVersions.length === 1 ? `Talos ${s.talosVersions[0]}` : "",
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
        <Metric label={t.fleet.metricCpu} icon={<Cpu {...ICON} />} value={formatPercent(s.cpuUsage)} />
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
        subtitle={t.fleet.tableCount(shown.length, s.total)}
        actions={
          <>
            <Input
              search
              aria-label={t.fleet.filterLabel}
              placeholder={t.fleet.filterPlaceholder}
              value={filter.q}
              onChange={(e) => setParam({ q: e.target.value })}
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
}
```

- [ ] **Step 3: Use it.** In `web/src/app/routes.tsx`, add the import

```tsx
import { FleetPage } from "../features/fleet/FleetPage";
```

and replace the line

```tsx
        <Route index element={<NotBuiltYet />} />
```

with

```tsx
        <Route index element={<FleetPage />} />
```

- [ ] **Step 4: Run every check**

Run: `make lint && make test && make build`
Expected: no lint or type errors; Go tests `ok`; all Vitest tests pass; `bin/skopos` is built

- [ ] **Step 5: Smoke-test the built binary**

```bash
./bin/skopos --demo --listen 127.0.0.1:18080 &
SERVER=$!
sleep 1
curl -s http://127.0.0.1:18080/c/demo | grep -c 'id="root"'
JS=$(curl -s http://127.0.0.1:18080/ | grep -o '/assets/[^"]*\.js' | head -1)
curl -s -o /dev/null -w "js=%{http_code}\n" "http://127.0.0.1:18080$JS"
curl -s http://127.0.0.1:18080/api/v1/session
kill $SERVER
```

Expected: `1`; `js=200`; `{"name":"local","permissions":["read"],"demo":true,"version":"dev"}`

- [ ] **Step 6: Commit**

```bash
git add web/src/features/fleet web/src/app/routes.tsx
git commit -m "feat(web): add Fleet screen with filterable, sortable node table"
```

---

## Done when

- `make lint`, `make test` and `make build` all succeed from a clean checkout (`git clean -fdx web/node_modules web/dist` first, then keep `web/dist/.gitkeep`).
- `./bin/skopos --demo` at `http://127.0.0.1:8080/` redirects to `/c/demo` and shows, checked in a real browser:
  - the sidebar with *Fleet* (badge `1`) and *etcd*, the footer with the version and a "demo mode" badge;
  - the page header with `demo-cluster` and a *Degraded* badge;
  - one alert naming `worker-2` and its connection error;
  - four metric tiles;
  - a table of five nodes, where `worker-2` shows *Unreachable* and dashes in the metric columns;
  - typing in the filter, choosing a role or status, and clicking a column header all change the table and the URL, and survive a reload;
  - the theme toggle switches between dark and light and survives a reload.
- No hex colors, font names or pixel sizes appear in `web/src/features` or `web/src/app`.

## Known limits, for plan 3b

- Node detail and etcd routes show "This screen is not built yet."
- The context selector is a native select, not the design system's popover.
- Loading is plain text, not skeleton blocks; there is no "updated N s ago".
- The CPU and memory tiles have no sparkline.
- No ESLint yet; `make lint` type-checks only. CI and ESLint come with plan 4.
- A binary built with plain `go build` or `go install` has no UI and says so. Release binaries (plan 4) are built with `make build`.

## Changes made after the browser check and the code review

Applied on top of the task code above, so the files differ from the listings
in this plan:

- The app fills the viewport (`html, body, #root` rules in `skopos.css`).
- The filter box keeps its own state and writes through to the URL; bound
  straight to the URL it dropped characters when typing fast. It re-reads the
  URL on navigations that did not come from the box.
- A failed refresh keeps the data on screen under an alert; only a failed
  first load replaces the page.
- The hostname cell is a real link (`.sk-link`), so nodes are reachable by
  keyboard and open in a new tab. `DataTable` ignores row clicks that land on
  a link or button.
- Unknown `role` and `status` values in the URL are ignored.
- Versions sort numerically (`v1.9.5` before `v1.10.0`); the address filter is
  case-insensitive; an empty cluster is not Healthy; sort ties fall back to
  hostname.
- The page description shows the Kubernetes version when all nodes agree.
- Nav highlighting uses route matching, so context names such as
  `admin@cluster` work; the context select always lists the current context.
- `getJSON` rejects a 2xx response that is not JSON.

## Still open from the review, for plan 3b

- No etcd tile on Fleet (needs the etcd query); CPU and memory tiles stand in.
- Cluster CPU reads `0%` when every node is unreachable; it should be a dash.
- No error boundary around the page; a malformed API response would blank it.
  Related: a real reader must never encode `nodes` or `addresses` as `null`.
- `/` loops if the backend ever reports an empty default context.
- The sidebar breakpoint (`1100px`) is a literal in `Shell.tsx`, duplicating
  the one in `skopos.css`.
- No component or URL-state tests; the issues above were found in a browser.
