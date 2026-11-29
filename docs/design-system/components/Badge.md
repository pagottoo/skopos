Badges label state and category; `StatusBadge` turns a Talos/Kubernetes state string into the right tone.

**Consumer provides:** `StatusBadge status="Running"` (optionally `label`), or `Badge tone=… dot? icon?` for categories.

- ALWAYS render node/service/cluster state through `StatusBadge`; add new states to `STATUS_TONE` in `primitives.tsx`, never pick a tone in a screen.
- Tones: `ok` Running/Ready/Healthy/Up · `info` Booting/Installing/Maintenance (pulsing dot) · `warn` Upgrading/Rebooting/Degraded · `danger` Failed/NotReady/Stopped/Unreachable/Down · neutral Unknown.
- Color is never the only cue: the dot + word are mandatory.
- `beacon` = controlplane role, `outline` = worker role and other tags; neutral for versions.
