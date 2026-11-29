// ponytail: LogViewer renders every line, so the buffer is capped rather than
// virtualized. Raise the cap together with adding TanStack Virtual to LogViewer.
export const MAX_LINES = 2000;

/** Returns a new array with the lines appended, keeping at most the newest `max`. */
export function appendLines<T>(lines: T[], added: T[], max = MAX_LINES): T[] {
  const all = [...lines, ...added];
  return all.length > max ? all.slice(all.length - max) : all;
}

/**
 * The backend sends every event's data as a JSON string, so that log content
 * cannot break the event framing. Anything else is shown as it came.
 */
export function decodeEvent(data: string): string {
  try {
    const value: unknown = JSON.parse(data);
    return typeof value === "string" ? value : data;
  } catch {
    return data;
  }
}

const pad = (n: number, width: number) => String(n).padStart(width, "0");

/** Local time as HH:MM:SS.mmm. */
export function formatClock(d: Date): string {
  return `${pad(d.getHours(), 2)}:${pad(d.getMinutes(), 2)}:${pad(d.getSeconds(), 2)}.${pad(d.getMilliseconds(), 3)}`;
}
