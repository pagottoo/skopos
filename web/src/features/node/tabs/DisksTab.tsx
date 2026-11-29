import { useDisks } from "../../../api/queries";
import type { Disk, Mount } from "../../../api/types";
import { QueryState } from "../../../app/QueryState";
import { Card, DataTable, Meter, type Column } from "../../../components";
import { t } from "../../../i18n/en";
import { formatBytes } from "../../../lib/format";

const diskColumns: Column<Disk>[] = [
  { key: "device", header: t.node.colDevice, kind: "mono" },
  { key: "model", header: t.node.colModel, render: (d) => d.model || t.common.missing },
  { key: "type", header: t.node.colType, render: (d) => d.type || t.common.missing },
  { key: "sizeBytes", header: t.node.colSize, kind: "num", render: (d) => formatBytes(d.sizeBytes) },
];

const mountColumns: Column<Mount>[] = [
  { key: "target", header: t.node.colMountPoint, kind: "mono" },
  { key: "source", header: t.node.colSource, kind: "mono" },
  { key: "filesystem", header: t.node.colFilesystem },
  {
    key: "usage",
    header: t.node.colUsage,
    render: (m) => {
      const used = m.sizeBytes - m.availableBytes;
      return (
        <Meter
          label={t.node.used}
          value={used}
          max={m.sizeBytes || 1}
          display={`${formatBytes(used)} / ${formatBytes(m.sizeBytes)}`}
        />
      );
    },
  },
];

export function DisksTab({ ctx, node }: { ctx: string; node: string }) {
  const disks = useDisks(ctx, node);
  return (
    <QueryState query={disks}>
      {(d) => (
        <>
          <Card flush title={t.node.disks}>
            <DataTable columns={diskColumns} rows={d.disks} rowKey={(x) => x.device} />
          </Card>
          <Card flush title={t.node.mounts}>
            <DataTable columns={mountColumns} rows={d.mounts} rowKey={(m) => m.target} />
          </Card>
        </>
      )}
    </QueryState>
  );
}
