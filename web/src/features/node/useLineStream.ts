import { useEffect, useState } from "react";
import type { LogLine } from "../../components";
import { appendLine, decodeEvent, formatClock } from "../../lib/lineStream";

/**
 * connecting: first connection in progress.
 * open: receiving.
 * reconnecting: the connection dropped; the browser is retrying by itself.
 * failed: the server refused the stream (for example an unknown service); no retry.
 */
export type StreamState = "connecting" | "open" | "reconnecting" | "failed";

/** Reads a Server-Sent Events stream of text lines. Pass null to stay idle. */
export function useLineStream(url: string | null): { lines: LogLine[]; state: StreamState } {
  const [lines, setLines] = useState<LogLine[]>([]);
  const [state, setState] = useState<StreamState>("connecting");

  useEffect(() => {
    setLines([]);
    setState("connecting");
    if (!url) return;

    const source = new EventSource(url);
    let dropped = false;
    // The timestamp is when the line arrived; Talos log lines carry no uniform one.
    const add = (msg: string, level?: LogLine["level"]) =>
      setLines((prev) => appendLine(prev, { ts: formatClock(new Date()), level, msg }));

    source.onopen = () => {
      // ponytail: the backend replays a stream from its start on every
      // connection, so after a reconnect the buffer is cleared instead of
      // duplicated. Keep the buffer once the API accepts a "since" position.
      if (dropped) setLines([]);
      dropped = false;
      setState("open");
    };
    source.onmessage = (e: MessageEvent<string>) => add(decodeEvent(e.data));
    source.addEventListener("stream-error", (e) => add(decodeEvent((e as MessageEvent<string>).data), "error"));
    source.onerror = () => {
      dropped = true;
      setState(source.readyState === EventSource.CLOSED ? "failed" : "reconnecting");
    };

    return () => source.close();
  }, [url]);

  return { lines, state };
}
