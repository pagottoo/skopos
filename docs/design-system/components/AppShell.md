The console frame: sidebar navigation, top bar and scrolling content area.

**Consumer provides:** `nav` ({id,label,icon,section?,badge?}), `current`, `onNavigate`, `topbar` (ContextSwitcher, cluster StatusBadge, TopbarSpacer, search, notifications, theme toggle), `footer` (version), `collapsed` (true below 1100px), `children` = the page.

- Exactly one AppShell at the app root; pages render only their content.
- Sidebar sections: **Cluster** (Overview, Nodes, etcd, Upgrades, Machine config, Logs & events), **Security** (Certificates, Access), **Console** (Settings).
- Nav badges count problems only (NotReady nodes, pending upgrades), in danger/warn tones.
- Content is centered at `content-max` with `space-6` gutter and `space-6` between sections. Also exports `ContextSwitcher` and `TopbarSpacer`.
