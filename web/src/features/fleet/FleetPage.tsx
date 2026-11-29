import { useEffect, useState } from "react";
import { useLocation, useParams, useSearchParams } from "react-router-dom";
import { Database, MemoryStick, Server } from "lucide-react";
import { useCluster, useEtcd } from "../../api/queries";
import { QueryState } from "../../app/QueryState";
import { UpdatedAgo } from "../../app/UpdatedAgo";
import { Alert, Card, Input, Metric, PageHeader, Select, StatusBadge } from "../../components";
import { t } from "../../i18n/en";
import { formatBytes, formatPercent } from "../../lib/format";
import { etcdHealth, etcdSummary } from "../etcd/etcd";
import { NodeTable } from "./NodeTable";
import { SORT_KEYS, clusterHealth, filterNodes, sortNodes, summarize, type SortDir, type SortKey } from "./fleet";

const ICON = { size: 14, strokeWidth: 1.75, "aria-hidden": true } as const;

const ROLES = ["controlplane", "worker"];
const STATUSES = ["ok", "problem"];
/** A URL parameter typed by hand can hold anything; unknown values mean "no filter". */
const oneOf = (value: string | null, allowed: string[]) => (value && allowed.includes(value) ? value : "");

export function FleetPage() {
  const { ctx = "" } = useParams();
  const cluster = useCluster(ctx);
  const etcd = useEtcd(ctx);
  const [params, setParams] = useSearchParams();
  const location = useLocation();

  // The filter box has its own state. The URL updates asynchronously, and an
  // input bound straight to it drops characters when typing fast. Every change
  // is written to the URL, marked in the history state; on any navigation that
  // did not come from here (sidebar, context switch, back) the box re-reads it.
  const urlQ = params.get("q") ?? "";
  const [q, setQ] = useState(urlQ);
  useEffect(() => {
    if (!(location.state as { fromFilter?: boolean } | null)?.fromFilter) setQ(urlQ);
  }, [location.key]);

  const filter = { q, role: oneOf(params.get("role"), ROLES), status: oneOf(params.get("status"), STATUSES) };
  const sortParam = params.get("sort") ?? "";
  const sortKey: SortKey = (SORT_KEYS as readonly string[]).includes(sortParam) ? (sortParam as SortKey) : "hostname";
  const sortDir: SortDir = params.get("dir") === "desc" ? "desc" : "asc";

  /** Sets or clears URL parameters without adding a history entry. */
  const setParam = (changes: Record<string, string>) => {
    const next = new URLSearchParams(params);
    for (const [key, value] of Object.entries(changes)) {
      if (value) next.set(key, value);
      else next.delete(key);
    }
    setParams(next, { replace: true, state: { fromFilter: true } });
  };

  const onSort = (key: string) =>
    setParam({ sort: key, dir: key === sortKey && sortDir === "asc" ? "desc" : "" });

  // The etcd tile is secondary here: while it loads or if it fails, it shows a dash.
  const etcdSum = etcd.data ? etcdSummary(etcd.data) : null;

  return (
    <QueryState query={cluster} errorTitle={t.errors.contextFailed(ctx)}>
      {({ name, nodes }) => {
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
                s.talosVersions.length === 1 ? t.fleet.talos(s.talosVersions[0]) : "",
                s.kubeletVersions.length === 1 ? t.fleet.kubernetes(s.kubeletVersions[0]) : "",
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
              <Metric
                label={t.fleet.metricEtcd}
                icon={<Database {...ICON} />}
                value={etcdSum ? `${etcdSum.reachable}/${etcdSum.total}` : t.common.missing}
                foot={
                  etcd.data && etcdSum ? (
                    <StatusBadge
                      status={etcdHealth(etcd.data)}
                      label={etcdSum.leader ? t.etcd.leader(etcdSum.leader) : t.etcd.noLeader}
                    />
                  ) : undefined
                }
              />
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
              subtitle={
                <>
                  {t.fleet.tableCount(shown.length, s.total)} · <UpdatedAgo at={cluster.dataUpdatedAt} />
                </>
              }
              actions={
                <>
                  <Input
                    search
                    aria-label={t.fleet.filterLabel}
                    placeholder={t.fleet.filterPlaceholder}
                    value={q}
                    onChange={(e) => {
                      setQ(e.target.value);
                      setParam({ q: e.target.value });
                    }}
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
      }}
    </QueryState>
  );
}
