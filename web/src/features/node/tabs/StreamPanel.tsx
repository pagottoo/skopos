import { useState, type ReactNode } from "react";
import { Badge, Input, LogViewer } from "../../../components";
import { t } from "../../../i18n/en";
import { useLineStream } from "../useLineStream";

type StreamPanelProps = {
  title: string;
  /** The SSE URL, or null while there is nothing to stream yet. */
  url: string | null;
  /** Extra controls shown before the highlight box (the service select). */
  toolbar?: ReactNode;
};

/** A live log view over one SSE stream: follow or pause, highlight text, connection state. */
export function StreamPanel({ title, url, toolbar }: StreamPanelProps) {
  const { lines, state } = useLineStream(url);
  const [following, setFollowing] = useState(true);
  const [highlight, setHighlight] = useState("");

  return (
    <LogViewer
      title={title}
      lines={lines}
      height="60vh"
      following={following}
      onToggleFollow={() => setFollowing((f) => !f)}
      highlight={highlight}
      toolbar={
        <>
          {state === "reconnecting" && <Badge tone="info" dot pulse>{t.node.streamReconnecting}</Badge>}
          {state === "failed" && <Badge tone="danger" dot>{t.node.streamFailed}</Badge>}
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
