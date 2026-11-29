import { useNavigate } from "react-router-dom";
import { useServices } from "../../../api/queries";
import type { Service } from "../../../api/types";
import { QueryState } from "../../../app/QueryState";
import { nodePath } from "../../../app/paths";
import { Card, DataTable, StatusBadge, type Column } from "../../../components";
import { t } from "../../../i18n/en";

/** The API reports health in lower case; StatusBadge knows the capitalised words. */
const HEALTH_STATUS = { healthy: "Healthy", unhealthy: "Unhealthy", unknown: "Unknown" };

const logsPath = (ctx: string, node: string, service: string) =>
  `${nodePath(ctx, node, "logs")}?service=${encodeURIComponent(service)}`;

const columns = (ctx: string, node: string): Column<Service>[] => [
  {
    key: "id",
    header: t.node.colService,
    kind: "mono",
    // A real link, so a service's logs can be reached by keyboard.
    render: (s) => (
      <a className="sk-link" href={logsPath(ctx, node, s.id)}>
        {s.id}
      </a>
    ),
  },
  { key: "state", header: t.node.colState, render: (s) => <StatusBadge status={s.state} /> },
  { key: "health", header: t.node.colHealth, render: (s) => <StatusBadge status={HEALTH_STATUS[s.health]} /> },
];

export function ServicesTab({ ctx, node }: { ctx: string; node: string }) {
  const navigate = useNavigate();
  const services = useServices(ctx, node);
  return (
    <QueryState query={services}>
      {(rows) => (
        <Card flush>
          <DataTable
            columns={columns(ctx, node)}
            rows={rows}
            rowKey={(s) => s.id}
            empty={t.node.servicesEmpty}
            // A row opens that service's logs.
            onRowClick={(s) => navigate(logsPath(ctx, node, s.id))}
          />
        </Card>
      )}
    </QueryState>
  );
}
