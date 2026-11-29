import { useSearchParams } from "react-router-dom";
import { streamURL, useServices } from "../../../api/queries";
import { QueryState } from "../../../app/QueryState";
import { Card, Select } from "../../../components";
import { t } from "../../../i18n/en";
import { StreamPanel } from "./StreamPanel";

export function LogsTab({ ctx, node }: { ctx: string; node: string }) {
  const services = useServices(ctx, node);
  const [params, setParams] = useSearchParams();
  const requested = params.get("service") ?? "";

  return (
    <QueryState query={services}>
      {(list) => {
        if (list.length === 0) return <Card>{t.node.servicesEmpty}</Card>;
        const ids = list.map((s) => s.id);
        // An unknown or missing service in the URL falls back to the first one.
        const service = ids.includes(requested) ? requested : ids[0];
        const url = streamURL(ctx, node, { service });
        return (
          <StreamPanel
            key={url}
            title={t.node.streamTitle(node, service)}
            url={url}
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
      }}
    </QueryState>
  );
}
