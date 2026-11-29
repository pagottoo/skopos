import { useState, type ReactNode } from "react";
import { Badge, Button, Input, LogViewer, type LogLine } from "../../../components";
import { t } from "../../../i18n/en";
import { useLineStream } from "../useLineStream";

type StreamPanelProps = {
  title: string;
  /** The SSE URL. Give the panel a `key` equal to it, so a new stream starts with an empty view. */
  url: string;
  /** Extra controls shown before the highlight box (the service select). */
  toolbar?: ReactNode;
};

/** A live log view over one SSE stream: follow or pause, highlight text, connection state. */
export function StreamPanel({ title, url, toolbar }: StreamPanelProps) {
  const { lines, state, retry } = useLineStream(url);
  // While paused the view shows the lines it had at that moment, so the text
  // does not move under the reader. The stream keeps filling the buffer behind it.
  const [frozen, setFrozen] = useState<LogLine[] | null>(null);
  const [highlight, setHighlight] = useState("");

  return (
    <LogViewer
      title={title}
      lines={frozen ?? lines}
      height="60vh"
      following={frozen === null}
      onToggleFollow={() => setFrozen(frozen === null ? lines : null)}
      highlight={highlight}
      toolbar={
        <>
          {state === "reconnecting" && <Badge tone="info" dot pulse>{t.node.streamReconnecting}</Badge>}
          {state === "failed" && (
            <>
              <Badge tone="danger" dot>{t.node.streamFailed}</Badge>
              <Button size="sm" variant="ghost" onClick={retry}>{t.common.tryAgain}</Button>
            </>
          )}
          {toolbar}
          <Input
            search
            aria-label={t.node.logsHighlight}
            placeholder={t.node.logsHighlightPlaceholder}
            value={highlight}
            onChange={(e) => setHighlight(e.target.value)}
          />
        </>
      }
    />
  );
}
