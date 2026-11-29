import { useNavigate } from "react-router-dom";
import type { Node } from "../../api/types";
import { Badge, DataTable, StatusBadge, type Column, type TableSort } from "../../components";
import { t } from "../../i18n/en";
import { formatBytes, formatPercent, formatUptime } from "../../lib/format";
import { nodeStatus } from "./fleet";

/** Shows a value from a reachable node, or the "missing" dash. */
const metric = (n: Node, value: () => string) => (n.error ? t.common.missing : value());

const nodePath = (ctx: string, n: Node) => `/c/${encodeURIComponent(ctx)}/nodes/${encodeURIComponent(n.hostname)}`;

const columns = (ctx: string): Column<Node>[] => [
  {
    key: "hostname",
    header: t.fleet.colHostname,
    kind: "primary",
    sortable: true,
    // A real link, so the node can be reached by keyboard and opened in a new tab.
    render: (n) => (
      <a className="sk-link" href={nodePath(ctx, n)}>
        {n.hostname}
      </a>
    ),
  },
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
      columns={columns(ctx)}
      rows={nodes}
      rowKey={(n) => n.hostname}
      sort={sort}
      onSort={onSort}
      onRowClick={(n) => navigate(nodePath(ctx, n))}
      empty={t.fleet.tableEmpty}
    />
  );
}
