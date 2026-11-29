# Skopos design system

The visual language of the Skopos UI: tokens, components and usage rules. Read this file, then [`screens.md`](screens.md), before building or changing any screen. Per-component guidelines live in [`components/`](components/). The live, browsable version (previews in both themes) is kept in Claude Design; this folder is the copy the code follows.

> **Scope.** The Skopos v1 spec ([`docs/superpowers/specs/2026-11-28-skopos-design.md`](../superpowers/specs/2026-11-28-skopos-design.md)) is read-only: no write actions and no machine config. Where this design system mentions reboot, reset, upgrade, apply-config or machine config (Button variants, `ConfirmDialog`, `CodeBlock`), it documents later phases. When the spec and this folder disagree, the spec wins.

Skopos (Greek: *watcher, sentinel*) is the web console for **Talos Linux** clusters. Operators open Skopos to see at a glance whether a cluster is healthy and to run machine operations (upgrade, reboot, reset, apply config) safely. The design is **dark-first, dense and technical**: the interface stays quiet and only state and the main action draw attention — like the beacon on a watchtower.

## Principles

1. **State comes first.** Every screen answers "is it healthy?" before anything else. State is always shown with `StatusBadge` (dot + word): in the page title, in table rows and in the top bar.
2. **One beacon per screen.** `beacon` marks only the main action, the active nav item and the selected tab. If two elements compete in orange, one of them is wrong.
3. **Dense but readable.** 36px rows (`row-h`), 13–14px text, tabular numbers. Technical data in mono.
4. **Dangerous operations need friction.** Nothing destructive happens in one click: `ConfirmDialog` with the typed name for reset, wipe, etcd member removal and cluster-wide actions.
5. **No decoration.** No gradients, no card shadows, no illustrations, no emoji.

## Content and voice

- UI language is **en-US** (open source project, for global community adoption). Short sentences, sentence case (`Add node`, not `ADD NODE` or `Add Node`). Address the user as "you" only when needed; prefer imperative verbs on buttons (*Reboot*, *Download kubeconfig*).
- Talos/Kubernetes terms use their official spelling: *node, control plane, worker, etcd, kubelet, machine config, maintenance mode*. States coming from the API (`Running`, `NotReady`) are shown as-is.
- Alert titles state the problem and the target: "wk-02 is NotReady". The body gives the evidence: "No kubelet heartbeat for 4 min."
- Missing values: "—". Short relative times ("4m ago", "18d 4h"), full timestamp (ISO 8601) in the tooltip. Dates and numbers are formatted with `Intl` in the browser's locale; fixed copy is always en-US.
- All strings live in a single catalog (`web/src/i18n/en.ts`) so the community can add translations later; no loose text in screen components.
- Real copy examples: *Plan upgrade*, *Type `wk-02` to confirm*, *Wipes STATE and EPHEMERAL, removes the node from the cluster and returns it to maintenance mode. This cannot be undone.*

## Visual foundations

**Color.** `dark` is the default theme (`<html data-theme="dark">`); `light` is available through the top bar toggle, following `prefers-color-scheme` on first visit.
- Layered surfaces: `bg-000` (canvas, sidebar, top bar, log/code wells) → `bg-100` (content area, cards) → `bg-200` (popovers, dialogs, table header) → `bg-300` (hover, selected, secondary button).
- Text: `ink-100` primary, `ink-200` secondary, `ink-300` muted (timestamps, column headers, hints). All ≥4.5:1 on every `bg-*` in both themes.
- Lines: `line-100` for decorative dividers; `line-200` for control borders (≥3:1).
- States: `ok` (teal, pulled toward blue so it never relies on red vs. green), `warn`, `danger`, `info`, each with a `-subtle` background. Never use a state color for decoration.
- `beacon`/`on-beacon` for fills, `beacon-text` for accent text and links, `beacon-subtle` for the active item background.

**Typography.** IBM Plex Sans for the interface, IBM Plex Mono for everything technical (IPs, versions, hashes, YAML, logs, big numbers). Styles: `title-lg` (page title), `title` (cards, dialogs), `body` (default), `body-sm` (tables, nav), `label` (labels, column headers), `metric`, `code`, `log`. `display` only on the login screen.

**Space and shape.** 4px grid: `space-1`…`space-12`. Page gutter and gap between sections `space-6`; card padding and grid gap `space-4`. Radii: `radius-sm` badges, `radius-md` controls, `radius-lg` cards/dialogs/logs, `radius-full` only dots and meters.

**Elevation.** Cards have no shadow (`line-100` border). `shadow-pop` only on popovers, menus and dialogs, over `scrim`.

**Focus.** Every focusable element shows a 2px solid `focus` outline with 2px offset (≥3:1 on every surface). Never remove focus.

**Motion.** 120ms transitions on color/border only. The `StatusBadge` dot pulses in transient states (Booting, Upgrading, Rebooting) and stops under `prefers-reduced-motion`.

**Layout.** Fixed shell: sidebar `sidebar-w` (collapses to `sidebar-w-collapsed` below 1100px), top bar `topbar-h`, scrolling content centered at `content-max`. Ready-made grids: `.sk-grid--4` (metrics), `.sk-grid--main-aside` (table + side column), `.sk-grid--2/3`. [`screens.md`](screens.md) describes every screen.

## Iconography

- **lucide-react**, 16px in the UI (14px in metric labels, 12px in badges), `strokeWidth={1.75}`, always `aria-hidden` next to text and with an `aria-label` on icon-only buttons.
- Fixed map: Overview `LayoutDashboard` · Nodes `Server` · etcd `Database` · Upgrades `ArrowUpCircle` · Machine config `FileCode2` · Logs `ScrollText` · Certificates `ShieldCheck` · Access `Users` · Settings `Settings` · Reboot `RotateCw` · Shutdown `Power` · Reset `Eraser` · Shell `Terminal` · CPU `Cpu` · Memory `MemoryStick` · Disk `HardDrive` · Network `Network`.
- No logo yet: the brand is the "skopos" wordmark in lowercase `title`, preceded by the `beacon` dot (see `AppShell`). Don't draw a logo without approval.

## Where things live in the repo

| What | Path |
| --- | --- |
| Tokens (source of truth) | `docs/design-system/tokens.json` |
| Generated CSS variables, type classes, `@font-face` | `web/src/styles/tokens.css` |
| Component styles (`sk-*` classes) | `web/src/styles/skopos.css` |
| Fonts (IBM Plex, OFL) | `web/src/styles/fonts/` |
| React components | `web/src/components/` (`primitives.tsx`, `data.tsx`, `layout.tsx`, `index.ts`) |
| Component guidelines | `docs/design-system/components/<Component>.md` |
| Screen layouts | `docs/design-system/screens.md` |

## Rules for building the UI

- Import `styles/tokens.css` then `styles/skopos.css` once, in `main.tsx`. Set `data-theme` on `<html>` (`dark` by default, `light` from the toggle or `prefers-color-scheme`).
- Build screens only from `web/src/components`. If something is missing, add or extend a component there (typed props, `sk-<name>` classes, no global state) and document it in `components/<Name>.md` before using it on a second screen.
- Styling: only `sk-*` classes and `var(--token)`. Never hex values, raw colors, font names or ad-hoc pixel sizes in features. A missing value means a new token in `tokens.json`, then regenerate `tokens.css`.
- Status is always `StatusBadge` (dot + word); map new states in `STATUS_TONE`, never pick a tone in a feature.
- Icons: `lucide-react` only, per the map in Iconography.
- Fonts are bundled; no Google Fonts and no CDN at runtime (the binary must be self-contained and work offline).
- UI text in en-US, from `web/src/i18n/en.ts` (component default labels such as *Pause*, *Copy*, *Cancel* should move there too).
- Accessibility: keep the focus ring, `aria-label` on icon-only buttons, color never the only cue, contrast pairs as documented in `tokens.json` usage notes.
- Dependencies the components expect: `react`, `react-dom`, `lucide-react`; screens also use `react-router-dom` and `@tanstack/react-query` (spec), plus `@tanstack/react-virtual` for long logs/tables.
