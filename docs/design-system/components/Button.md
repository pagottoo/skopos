Buttons trigger actions; one `primary` per view, everything else `secondary` or `ghost`.

**Consumer provides:** `variant`, `size`, optional `icon` (lucide element, 16px), `children` label; `aria-label` when `iconOnly`.

- `primary` (beacon fill) — the single main action of the page: *Upgrade*, *Apply config*, *Add node*.
- `secondary` — default for header actions (*Reboot*, *Shell*, *kubeconfig*).
- `ghost` — toolbars, table rows, card headers, dialog *Cancelar*.
- `danger` — only as the confirm button inside `ConfirmDialog`. Never place a red button directly in a page header; the header button opens the dialog.
- `sm` inside tables, log/code toolbars and alerts. Labels: verb first, sentence case, en-US (`Reboot node`, not `REBOOT NODE`), from the `i18n/en.ts` catalog.
