import { useNetwork } from "../../../api/queries";
import type { Address, Link, Route } from "../../../api/types";
import { QueryState } from "../../../app/QueryState";
import { Card, DataTable, StatusBadge, type Column } from "../../../components";
import { t } from "../../../i18n/en";

const addressColumns: Column<Address>[] = [
  { key: "interface", header: t.node.colInterface, kind: "primary" },
  { key: "address", header: t.node.colAddress, kind: "mono" },
];

const linkColumns: Column<Link>[] = [
  { key: "name", header: t.node.colLink, kind: "primary" },
  { key: "up", header: t.node.colState, render: (l) => <StatusBadge status={l.up ? "Up" : "Down"} /> },
  { key: "mac", header: t.node.colMac, kind: "mono" },
  { key: "mtu", header: t.node.colMtu, kind: "num" },
];

const routeColumns: Column<Route>[] = [
  { key: "destination", header: t.node.colDestination, kind: "mono" },
  { key: "gateway", header: t.node.colGateway, kind: "mono", render: (r) => r.gateway || t.common.missing },
  { key: "interface", header: t.node.colInterface },
  { key: "metric", header: t.node.colMetric, kind: "num" },
];

export function NetworkTab({ ctx, node }: { ctx: string; node: string }) {
  const network = useNetwork(ctx, node);
  return (
    <QueryState query={network}>
      {(n) => (
        <>
          <Card flush title={t.node.addresses}>
            <DataTable columns={addressColumns} rows={n.addresses} rowKey={(a) => `${a.interface} ${a.address}`} />
          </Card>
          <Card flush title={t.node.links}>
            <DataTable columns={linkColumns} rows={n.links} rowKey={(l) => l.name} />
          </Card>
          <Card flush title={t.node.routes}>
            <DataTable
              columns={routeColumns}
              rows={n.routes}
              rowKey={(r) => `${r.destination} ${r.gateway} ${r.interface} ${r.metric}`}
            />
          </Card>
        </>
      )}
    </QueryState>
  );
}
