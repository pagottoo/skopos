import { streamURL } from "../../../api/queries";
import { t } from "../../../i18n/en";
import { StreamPanel } from "./StreamPanel";

export function DmesgTab({ ctx, node }: { ctx: string; node: string }) {
  return <StreamPanel title={t.node.streamTitle(node, t.node.dmesg)} url={streamURL(ctx, node, "dmesg")} />;
}
