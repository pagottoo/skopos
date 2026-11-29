import { useSearchParams } from "react-router-dom";
import { streamURL, useServices } from "../../../api/queries";
import { Select } from "../../../components";
import { t } from "../../../i18n/en";
import { StreamPanel } from "./StreamPanel";

export function LogsTab({ ctx, node }: { ctx: string; node: string }) {
  const services = useServices(ctx, node);
  const [params, setParams] = useSearchParams();

  const ids = services.data?.map((s) => s.id) ?? [];
  const requested = params.get("service") ?? "";
  // An unknown or missing service in the URL falls back to the first one.
  const service = ids.includes(requested) ? requested : (ids[0] ?? "");

  return (
    <StreamPanel
      title={t.node.streamTitle(node, service || t.common.missing)}
      url={service ? streamURL(ctx, node, { service }) : null}
      toolbar={
        <Select
          aria-label={t.node.logsService}
          value={service}
          onChange={(e) => setParams({ service: e.target.value }, { replace: true })}
          options={ids.map((id) => ({ value: id, label: id }))}
        />
      }
    />
  );
}
