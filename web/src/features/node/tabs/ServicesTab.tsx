import { useNavigate } from "react-router-dom";
import { useServices } from "../../../api/queries";
import type { Service } from "../../../api/types";
import { QueryState } from "../../../app/QueryState";
import { nodePath } from "../../../app/paths";
import { Card, DataTable, StatusBadge, type Column } from "../../../components";
import { t } from "../../../i18n/en";

/** The API reports health in lower case; StatusBadge knows the capitalised words. */
const HEALTH_STATUS = { healthy: "Healthy", unhealthy: "Unhealthy", unknown: "Unknown" };

const columns: Column<Service>[] = [
  { key: "id", header: t.node.colService, kind: "mono" },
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
            columns={columns}
            rows={rows}
            rowKey={(s) => s.id}
            empty={t.node.servicesEmpty}
            // A row opens that service's logs.
            onRowClick={(s) => navigate(`${nodePath(ctx, node, "logs")}?service=${encodeURIComponent(s.id)}`)}
          />
        </Card>
      )}
    </QueryState>
  );
}
