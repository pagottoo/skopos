Streaming log panel for `talosctl logs`, `dmesg` and events.

**Consumer provides:** `title` ("node · service"), `lines` ({ts, level?, msg}), `following` + `onToggleFollow`, `highlight` (search term), `toolbar` (service Select, filter Input), `height`.

- Backend streams via WebSocket/SSE from the Go API; keep at most ~5,000 lines in memory and virtualize beyond that.
- Auto-scroll only while following; pause when the user scrolls up.
- Timestamps local time with ms; levels colored + uppercase word.
- The download button appears only when `onDownload` is passed. Do not show a control that does nothing.
