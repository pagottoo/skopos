import type { NodeOverview } from "../../../api/types";
import { Alert, Card, KeyValue } from "../../../components";
import { t } from "../../../i18n/en";
import { formatBytes, formatUptime } from "../../../lib/format";

export function OverviewTab({ node }: { node: NodeOverview }) {
  const { hardware } = node;
  return (
    <div className="sk-grid sk-grid--main-aside">
      <div className="sk-stack">
        <Card title={t.node.system}>
          <KeyValue
            items={[
              { label: t.node.kvHostname, value: node.hostname, mono: true },
              { label: t.node.kvRole, value: node.role === "controlplane" ? t.fleet.roleControlPlane : t.fleet.roleWorker },
              { label: t.node.kvStage, value: node.stage ?? t.common.missing },
              { label: t.node.kvTalos, value: node.talosVersion ?? t.common.missing, mono: true },
              { label: t.node.kvKubelet, value: node.kubeletVersion ?? t.common.missing, mono: true },
              { label: t.node.kvAddresses, value: node.addresses.join(", ") || t.common.missing, mono: true },
              { label: t.node.kvUptime, value: formatUptime(node.uptimeSeconds) },
            ]}
          />
        </Card>
        <Card title={t.node.hardware}>
          <KeyValue
            items={[
              { label: t.node.kvManufacturer, value: hardware.manufacturer || t.common.missing },
              { label: t.node.kvProduct, value: hardware.productName || t.common.missing },
              { label: t.node.kvCpu, value: hardware.cpuModel || t.common.missing },
              { label: t.node.kvCores, value: String(hardware.cpuCores) },
              { label: t.node.kvMemory, value: formatBytes(node.memoryTotalBytes) },
            ]}
          />
        </Card>
      </div>
      <Card title={t.node.conditions}>
        {node.unmetConditions.length === 0 ? (
          t.node.conditionsMet
        ) : (
          <div className="sk-stack">
            {node.unmetConditions.map((c) => (
              <Alert key={c.name} tone="warn" title={c.name}>
                {c.reason}
              </Alert>
            ))}
          </div>
        )}
      </Card>
    </div>
  );
}
