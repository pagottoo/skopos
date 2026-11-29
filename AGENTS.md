# AGENTS.md

Guidance for AI coding tools working on Skopos. The full design is in
`docs/superpowers/specs/2026-11-28-skopos-design.md`; read it before any
architectural change.

<!-- TODO: architecture map, commands (make dev/test/lint/build), conventions
     and the non-negotiable rules from the spec ("Contributor experience"). -->

## Frontend and design system

Before creating or changing anything in `web/`:

1. Read `docs/design-system/README.md` (principles, tokens, voice, rules) and
   `docs/design-system/screens.md` (layout of every screen).
2. Read `docs/design-system/components/<Component>.md` for each component you use.

Rules:

- Build screens only from `web/src/components` (exported from `index.ts`).
  Missing something? Extend or add a component there and document it in
  `docs/design-system/components/`, instead of styling inside a feature.
- Styles come only from `web/src/styles/tokens.css` (generated from
  `docs/design-system/tokens.json`, do not edit by hand) and
  `web/src/styles/skopos.css` (`sk-*` classes). No hex colors, font names or
  ad-hoc sizes in features; add a token instead.
- Node, service and etcd states are always rendered with `StatusBadge`.
- Icons: `lucide-react` only, using the map in the design system README.
- No runtime CDNs or Google Fonts: fonts are bundled in `web/src/styles/fonts`.
- All UI text is en-US and lives in `web/src/i18n/en.ts`.
- v1 is read-only (spec): do not add buttons or flows that change the cluster,
  and never display the machine config.
