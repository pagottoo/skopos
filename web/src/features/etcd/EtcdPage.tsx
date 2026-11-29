import { useParams } from "react-router-dom";
import { Database } from "lucide-react";
import { useEtcd } from "../../api/queries";
import type { EtcdMember } from "../../api/types";
import { QueryState } from "../../app/QueryState";
import { UpdatedAgo } from "../../app/UpdatedAgo";
import { fleetPath, nodePath } from "../../app/paths";
import { Alert, Badge, Card, DataTable, Metric, PageHeader, StatusBadge, type Column } from "../../components";
import { t } from "../../i18n/en";
import { formatBytes } from "../../lib/format";
import { etcdHealth, etcdSummary, memberRole } from "./etcd";

const ICON = { size: 14, strokeWidth: 1.75, "aria-hidden": true } as const;

const ROLE_BADGE = {
  leader: <Badge tone="beacon">{t.etcd.roleLeader}</Badge>,
  learner: <Badge tone="info">{t.etcd.roleLearner}</Badge>,
  follower: <Badge tone="outline">{t.etcd.roleFollower}</Badge>,
};

const columns = (ctx: string): Column<EtcdMember>[] => [
  { key: "id", header: t.etcd.colId, kind: "mono" },
  {
    key: "hostname",
    header: t.etcd.colNode,
    kind: "primary",
    // A member that matched no node has nowhere to link to.
    render: (m) =>
      m.nodeId ? (
        <a className="sk-link" href={nodePath(ctx, m.nodeId)}>
          {m.hostname}
        </a>
      ) : (
        m.hostname
      ),
  },
  { key: "role", header: t.etcd.colRole, render: (m) => ROLE_BADGE[memberRole(m)] },
  {
    key: "status",
    header: t.etcd.colStatus,
    render: (m) => (
      <span title={m.error}>
        <StatusBadge status={m.error ? "Unreachable" : "Healthy"} />
      </span>
    ),
  },
  {
    key: "dbSize",
    header: t.etcd.colDbSize,
    kind: "num",
    render: (m) => (m.error ? t.common.missing : formatBytes(m.dbSizeBytes)),
  },
];

export function EtcdPage() {
  const { ctx = "" } = useParams();
  const etcd = useEtcd(ctx);

  const crumbs = [{ label: ctx, href: fleetPath(ctx) }, { label: t.etcd.title }];

  return (
    <>
      {/* While loading, or when etcd cannot be queried, the page still says where you are. */}
      {!etcd.data && <PageHeader crumbs={crumbs} title={t.etcd.title} />}
      <QueryState query={etcd}>
      {(data) => {
        const s = etcdSummary(data);
        return (
          <>
            <PageHeader
              crumbs={crumbs}
              title={t.etcd.title}
              status={<StatusBadge status={etcdHealth(data)} />}
              description={[t.etcd.members(s.total), s.leader ? t.etcd.leader(s.leader) : t.etcd.noLeader].join(" · ")}
            />

            {data.alarms.map((alarm, i) => (
              <Alert key={`${i} ${alarm}`} tone="danger" title={t.etcd.alarmTitle(alarm)} />
            ))}
            {data.alarmsError && (
              <Alert tone="warn" title={t.etcd.alarmsUnknown}>
                <code className="sk-inline-code">{data.alarmsError}</code>
              </Alert>
            )}

            <div className="sk-grid sk-grid--3">
              <Metric label={t.etcd.metricMembers} icon={<Database {...ICON} />} value={`${s.reachable}/${s.total}`} />
              <Metric label={t.etcd.metricLeader} value={s.leader ?? t.common.missing} />
              <Metric label={t.etcd.metricDbSize} value={formatBytes(s.dbSizeBytes)} />
            </div>

            <Card flush title={t.etcd.tableTitle} subtitle={<UpdatedAgo at={etcd.dataUpdatedAt} />}>
              <DataTable columns={columns(ctx)} rows={data.members} rowKey={(m) => m.id || m.hostname} />
            </Card>
          </>
        );
      }}
      </QueryState>
    </>
  );
}
