Form controls: `Field` (label + hint/error) wrapping `Input` or `Select`.

**Consumer provides:** `Field label hint? error?`, then `Input` (`mono` for IPs, endpoints, versions, disks; `search` for filter boxes; `invalid` with an error) or `Select options`.

- Every control has a visible label above it; placeholders are examples, never labels.
- Validation message replaces the hint, in `danger`, says what to do.
- Inputs sit on `bg-000` with a `line-200` border (≥3:1) so they read on cards in both themes.
- Machine config editing is NOT an Input: use a code editor (Monaco/CodeMirror) themed with the CodeBlock tokens.
