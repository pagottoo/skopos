import { useNavigate, useParams } from "react-router-dom";
import { useDisks, useNode, useServices } from "../../api/queries";
import type { Mount } from "../../api/types";
import { QueryState } from "../../app/QueryState";
import { fleetPath, nodePath } from "../../app/paths";
import { Card, Meter, PageHeader, StatusBadge, Tabs } from "../../components";
import { t } from "../../i18n/en";
import { formatBytes } from "../../lib/format";
import { nodeStatus } from "../fleet/fleet";
import { DisksTab } from "./tabs/DisksTab";
import { DmesgTab } from "./tabs/DmesgTab";
import { LogsTab } from "./tabs/LogsTab";
import { NetworkTab } from "./tabs/NetworkTab";
import { OverviewTab } from "./tabs/OverviewTab";
import { ServicesTab } from "./tabs/ServicesTab";

const TABS = ["overview", "services", "logs", "dmesg", "network", "disks"] as const;
type TabId = (typeof TABS)[number];

/** Talos partitions shown as meters, by mount point. */
const PARTITIONS = [
  { target: "/var", label: t.node.meterEphemeral },
  { target: "/system/state", label: t.node.meterState },
];

const usage = (used: number, total: number) => `${formatBytes(used)} / ${formatBytes(total)}`;

function PartitionMeter({ label, mount }: { label: string; mount: Mount }) {
  const used = mount.sizeBytes - mount.availableBytes;
  return (
    <Card>
      {/* max must not be zero: Meter divides by it. */}
      <Meter label={label} value={used} max={mount.sizeBytes || 1} display={usage(used, mount.sizeBytes)} />
    </Card>
  );
}

export function NodePage() {
  const { ctx = "", node = "", tab = "" } = useParams();
  const navigate = useNavigate();
  const overview = useNode(ctx, node);
  const services = useServices(ctx, node);
  const disks = useDisks(ctx, node);

  const active: TabId = (TABS as readonly string[]).includes(tab) ? (tab as TabId) : "overview";
  const crumbs = [{ label: ctx }, { label: t.shell.navFleet, href: fleetPath(ctx) }, { label: node }];

  return (
    <>
      {/* While loading, or when the node cannot be reached, the page still says where you are. */}
      {!overview.data && <PageHeader crumbs={crumbs} title={node} />}

      <QueryState query={overview} errorTitle={t.node.unreachableTitle(node)}>
        {(n) => (
          <>
            <PageHeader
              crumbs={crumbs}
              title={n.hostname}
              status={<StatusBadge status={nodeStatus(n)} />}
              description={[
                n.role === "controlplane" ? t.fleet.roleControlPlane : t.fleet.roleWorker,
                n.addresses[0],
                n.talosVersion ? t.fleet.talos(n.talosVersion) : "",
              ]
                .filter(Boolean)
                .join(" · ")}
            />

            <div className="sk-grid sk-grid--4">
              <Card>
                <Meter label={t.node.meterCpu} value={n.cpuUsage * 100} />
              </Card>
              <Card>
                <Meter
                  label={t.node.meterMemory}
                  value={n.memoryUsedBytes}
                  max={n.memoryTotalBytes || 1}
                  display={usage(n.memoryUsedBytes, n.memoryTotalBytes)}
                />
              </Card>
              {PARTITIONS.map(({ target, label }) => {
                const mount = disks.data?.mounts.find((m) => m.target === target);
                return mount ? <PartitionMeter key={target} label={label} mount={mount} /> : null;
              })}
            </div>

            <Tabs
              value={active}
              onChange={(id) => navigate(nodePath(ctx, node, id === "overview" ? undefined : id))}
              items={[
                { id: "overview", label: t.node.tabOverview },
                { id: "services", label: t.node.tabServices, count: services.data?.length },
                { id: "logs", label: t.node.tabLogs },
                { id: "dmesg", label: t.node.tabDmesg },
                { id: "network", label: t.node.tabNetwork },
                { id: "disks", label: t.node.tabDisks },
              ]}
            />

            {active === "overview" && <OverviewTab node={n} />}
            {active === "services" && <ServicesTab ctx={ctx} node={node} />}
            {active === "logs" && <LogsTab ctx={ctx} node={node} />}
            {active === "dmesg" && <DmesgTab ctx={ctx} node={node} />}
            {active === "network" && <NetworkTab ctx={ctx} node={node} />}
            {active === "disks" && <DisksTab ctx={ctx} node={node} />}
          </>
        )}
      </QueryState>
    </>
  );
}
