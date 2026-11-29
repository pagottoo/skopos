import { useEffect, useState } from "react";
import type { LogLine } from "../../components";
import { MAX_LINES, appendLines, decodeEvent, formatClock } from "../../lib/lineStream";

/**
 * connecting: first connection in progress.
 * open: receiving.
 * reconnecting: the connection dropped; the browser is retrying by itself.
 * failed: the stream ended with an error or the server refused it; no automatic
 *   retry. `retry` starts it again.
 */
export type StreamState = "connecting" | "open" | "reconnecting" | "failed";

/** How often received lines are moved into React state. */
const FLUSH_MS = 100;

/** Reads a Server-Sent Events stream of text lines. Pass null to stay idle. */
export function useLineStream(url: string | null): { lines: LogLine[]; state: StreamState; retry: () => void } {
  const [lines, setLines] = useState<LogLine[]>([]);
  const [state, setState] = useState<StreamState>("connecting");
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    setLines([]);
    setState("connecting");
    if (!url) return;

    const source = new EventSource(url);
    let dropped = false;
    let nextId = 0;
    let pending: LogLine[] = [];
    let timer: ReturnType<typeof setTimeout> | undefined;

    // Lines are collected and added in batches. One state update per line
    // re-renders the whole buffer, which freezes the page on a busy stream.
    const flush = () => {
      timer = undefined;
      const added = pending;
      pending = [];
      setLines((prev) => appendLines(prev, added));
    };
    // The timestamp is when the line arrived; Talos log lines carry no uniform
    // one. The id gives LogViewer a stable key as old lines are dropped.
    const add = (msg: string, level?: LogLine["level"]) => {
      pending.push({ id: nextId++, ts: formatClock(new Date()), level, msg });
      if (pending.length > MAX_LINES) pending = pending.slice(-MAX_LINES);
      timer ??= setTimeout(flush, FLUSH_MS);
    };

    source.onopen = () => {
      // ponytail: the backend replays a stream from its start on every
      // connection, so after a reconnect the buffer is cleared instead of
      // duplicated. Keep the buffer once the API accepts a "since" position.
      if (dropped) {
        pending = [];
        setLines([]);
      }
      dropped = false;
      setState("open");
    };
    source.onmessage = (e: MessageEvent<string>) => add(decodeEvent(e.data));
    // The backend reports a failure mid-stream and then ends the response.
    // Letting the browser reconnect would replay the stream, erase this error
    // and probably fail again, so stop and keep what was received.
    source.addEventListener("stream-error", (e) => {
      add(decodeEvent((e as MessageEvent<string>).data), "error");
      source.close();
      setState("failed");
    });
    source.onerror = () => {
      dropped = true;
      setState(source.readyState === EventSource.CLOSED ? "failed" : "reconnecting");
    };

    return () => {
      source.close();
      clearTimeout(timer);
    };
  }, [url, attempt]);

  return { lines, state, retry: () => setAttempt((n) => n + 1) };
}
