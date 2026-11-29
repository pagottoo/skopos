Tabs switch between sub-views of one object (a node, a cluster).

**Consumer provides:** `items` ({id,label,icon?,count?}), `value`, `onChange`. Sync `value` with the URL (`/nodes/cp-03/logs`).

- Node detail tabs, in this order: Overview · Services · Logs · Machine config · Disks · Network · Events.
- Use `count` for collections. Never more than 7 tabs.
