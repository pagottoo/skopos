Dense table for nodes, services, members, disks, events.

**Consumer provides:** `columns` (`kind`: `primary` for the row identity, `mono` for IPs/versions/hashes, `num` for right-aligned numbers; `render` for badges/actions), `rows`, `rowKey`, optional `onRowClick`, `selectedKey`, `empty`, `maxHeight`.

- Row height `row-h` (36px); sticky header; first column is the identity; last column is an `sm ghost` "…" menu.
- Status column always uses `StatusBadge`. Percentages right-aligned with tabular numbers.
- Put tables inside `Card flush`. Filtering/search lives in the card `actions` or a toolbar above, not in column headers.
- For >200 rows, virtualize (TanStack Virtual) keeping the same classes.
- Sorting: mark a column `sortable`, pass `sort` ({key, dir}) and `onSort`. The table only shows the arrow and sets `aria-sort`; the caller sorts `rows` and keeps the sort in the URL.
