import { useParams, useSearchParams } from "react-router-dom";
import { Cpu, MemoryStick, Server } from "lucide-react";
import { useCluster } from "../../api/queries";
import { Alert, Button, Card, Input, Metric, PageHeader, Select, StatusBadge } from "../../components";
import { t } from "../../i18n/en";
import { formatBytes, formatPercent } from "../../lib/format";
import { NodeTable } from "./NodeTable";
import { SORT_KEYS, clusterHealth, filterNodes, sortNodes, summarize, type SortDir, type SortKey } from "./fleet";

const ICON = { size: 14, strokeWidth: 1.75, "aria-hidden": true } as const;

export function FleetPage() {
  const { ctx = "" } = useParams();
  const cluster = useCluster(ctx);
  const [params, setParams] = useSearchParams();

  const filter = { q: params.get("q") ?? "", role: params.get("role") ?? "", status: params.get("status") ?? "" };
  const sortParam = params.get("sort") ?? "";
  const sortKey: SortKey = (SORT_KEYS as readonly string[]).includes(sortParam) ? (sortParam as SortKey) : "hostname";
  const sortDir: SortDir = params.get("dir") === "desc" ? "desc" : "asc";

  /** Sets or clears one URL parameter without adding a history entry. */
  const setParam = (changes: Record<string, string>) => {
    const next = new URLSearchParams(params);
    for (const [key, value] of Object.entries(changes)) {
      if (value) next.set(key, value);
      else next.delete(key);
    }
    setParams(next, { replace: true });
  };

  const onSort = (key: string) =>
    setParam({ sort: key, dir: key === sortKey && sortDir === "asc" ? "desc" : "" });

  if (cluster.isPending) {
    return <Card>{t.common.loading}</Card>;
  }
  if (cluster.isError) {
    return (
      <Alert
        tone="danger"
        title={t.errors.contextFailed(ctx)}
        actions={<Button size="sm" onClick={() => cluster.refetch()}>{t.common.tryAgain}</Button>}
      >
        <code className="sk-inline-code">{cluster.error.message}</code>
      </Alert>
    );
  }

  const { name, nodes } = cluster.data;
  const s = summarize(nodes);
  const shown = sortNodes(filterNodes(nodes, filter), sortKey, sortDir);
  const mixedVersions = s.talosVersions.length > 1;

  return (
    <>
      <PageHeader
        crumbs={[{ label: t.fleet.crumbContexts }, { label: ctx }]}
        title={name}
        status={<StatusBadge status={clusterHealth(nodes)} />}
        description={[
          s.talosVersions.length === 1 ? `Talos ${s.talosVersions[0]}` : "",
          t.fleet.controlPlane(s.controlPlanes),
          t.fleet.workers(s.workers),
        ]
          .filter(Boolean)
          .join(" · ")}
      />

      {s.unreachable.length > 0 && (
        <Alert tone="danger" title={t.fleet.unreachableTitle(s.unreachable.length)}>
          {s.unreachable.map((n) => (
            <div key={n.hostname}>
              {n.hostname}: <code className="sk-inline-code">{n.error}</code>
            </div>
          ))}
        </Alert>
      )}

      <div className="sk-grid sk-grid--4">
        <Metric label={t.fleet.metricNodesReady} icon={<Server {...ICON} />} value={`${s.running}/${s.total}`} />
        <Metric
          label={t.fleet.metricTalos}
          value={s.talosVersions[s.talosVersions.length - 1] ?? t.common.missing}
          foot={mixedVersions ? <StatusBadge status="Degraded" label={t.fleet.metricTalosMixed(s.talosVersions.length)} /> : undefined}
        />
        <Metric label={t.fleet.metricCpu} icon={<Cpu {...ICON} />} value={formatPercent(s.cpuUsage)} />
        <Metric
          label={t.fleet.metricMemory}
          icon={<MemoryStick {...ICON} />}
          value={s.memoryTotalBytes ? formatPercent(s.memoryUsedBytes / s.memoryTotalBytes) : t.common.missing}
          foot={`${formatBytes(s.memoryUsedBytes)} / ${formatBytes(s.memoryTotalBytes)}`}
        />
      </div>

      <Card
        flush
        title={t.fleet.tableTitle}
        subtitle={t.fleet.tableCount(shown.length, s.total)}
        actions={
          <>
            {/* Uncontrolled on purpose: the URL updates asynchronously, and a
                controlled input bound to it drops characters when typing fast.
                The key resets the box when the context changes. */}
            <Input
              key={ctx}
              search
              aria-label={t.fleet.filterLabel}
              placeholder={t.fleet.filterPlaceholder}
              defaultValue={filter.q}
              onChange={(e) => setParam({ q: e.target.value })}
            />
            <Select
              aria-label={t.fleet.roleLabel}
              value={filter.role}
              onChange={(e) => setParam({ role: e.target.value })}
              options={[
                { value: "", label: t.fleet.roleAll },
                { value: "controlplane", label: t.fleet.roleControlPlane },
                { value: "worker", label: t.fleet.roleWorker },
              ]}
            />
            <Select
              aria-label={t.fleet.statusLabel}
              value={filter.status}
              onChange={(e) => setParam({ status: e.target.value })}
              options={[
                { value: "", label: t.fleet.statusAll },
                { value: "ok", label: t.fleet.statusOk },
                { value: "problem", label: t.fleet.statusProblem },
              ]}
            />
          </>
        }
      >
        <NodeTable ctx={ctx} nodes={shown} sort={{ key: sortKey, dir: sortDir }} onSort={onSort} />
      </Card>
    </>
  );
}
