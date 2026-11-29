import * as React from "react";
import { Copy, Check, Pause, Play, Download } from "lucide-react";
import { Button, cx } from "./primitives";

/* ---------- DataTable ---------- */
export type Column<T> = {
  key: string;
  header: string;
  /** "primary" = the row's identity (node name); "mono" = IPs, versions, hashes; "num" = right-aligned numbers */
  kind?: "primary" | "mono" | "num";
  width?: number | string;
  /** The header becomes a button that calls onSort with this column's key. */
  sortable?: boolean;
  render?: (row: T) => React.ReactNode;
};
export type TableSort = { key: string; dir: "asc" | "desc" };
export type DataTableProps<T> = {
  columns: Column<T>[];
  rows: T[];
  rowKey: (row: T) => string;
  selectedKey?: string;
  onRowClick?: (row: T) => void;
  /** The current sort, shown as an arrow on its column. The caller sorts the rows. */
  sort?: TableSort;
  onSort?: (key: string) => void;
  empty?: React.ReactNode;
  maxHeight?: number | string;
};
export function DataTable<T extends Record<string, any>>({ columns, rows, rowKey, selectedKey, onRowClick, sort, onSort, empty = "Nothing here yet.", maxHeight }: DataTableProps<T>) {
  return (
    <div className="sk-table-wrap" style={{ maxHeight }}>
      <table className="sk-table">
        <thead>
          <tr>
            {columns.map((c) => {
              const active = sort?.key === c.key ? sort : undefined;
              return (
                <th key={c.key} className={cx(c.kind === "num" && "sk-td--num")} style={{ width: c.width }} aria-sort={active ? (active.dir === "asc" ? "ascending" : "descending") : undefined}>
                  {c.sortable && onSort ? (
                    <button type="button" className="sk-table__sort" onClick={() => onSort(c.key)}>
                      {c.header}
                      {active && <span className="sk-table__sort-dir" aria-hidden="true">{active.dir === "asc" ? "↑" : "↓"}</span>}
                    </button>
                  ) : c.header}
                </th>
              );
            })}
          </tr>
        </thead>
        <tbody>
          {rows.length === 0 ? (
            <tr><td colSpan={columns.length} className="sk-table__empty">{empty}</td></tr>
          ) : rows.map((r) => {
            const k = rowKey(r);
            return (
              <tr key={k} aria-selected={selectedKey === k || undefined} onClick={onRowClick ? (e) => { if (!(e.target as Element).closest("a, button")) onRowClick(r); } : undefined} style={onRowClick ? { cursor: "pointer" } : undefined}>
                {columns.map((c) => (
                  <td key={c.key} className={cx(c.kind && `sk-td--${c.kind}`)}>{c.render ? c.render(r) : String(r[c.key] ?? "—")}</td>
                ))}
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}

/* ---------- KeyValue ---------- */
export type KeyValueItem = { label: string; value: React.ReactNode; mono?: boolean };
export function KeyValue({ items }: { items: KeyValueItem[] }) {
  return (
    <dl className="sk-kv">
      {items.map((i) => (
        <React.Fragment key={i.label}>
          <dt>{i.label}</dt>
          <dd className={i.mono ? "sk-kv--mono" : undefined}>{i.value}</dd>
        </React.Fragment>
      ))}
    </dl>
  );
}

/* ---------- Sparkline + Metric ---------- */
export function Sparkline({ data }: { data: number[] }) {
  if (data.length < 2) return null;
  const w = 100, h = 28, max = Math.max(...data), min = Math.min(...data), span = max - min || 1;
  const pts = data.map((v, i) => [(i / (data.length - 1)) * w, h - 2 - ((v - min) / span) * (h - 4)]);
  const d = pts.map((p, i) => `${i ? "L" : "M"}${p[0].toFixed(2)} ${p[1].toFixed(2)}`).join(" ");
  return (
    <svg className="sk-spark" viewBox={`0 0 ${w} ${h}`} preserveAspectRatio="none" aria-hidden="true">
      <path className="area" d={`${d} L${w} ${h} L0 ${h} Z`} />
      <path className="line" d={d} vectorEffect="non-scaling-stroke" />
    </svg>
  );
}
export type MetricProps = { label: string; value: React.ReactNode; unit?: string; icon?: React.ReactNode; foot?: React.ReactNode; trend?: number[] };
export function Metric({ label, value, unit, icon, foot, trend }: MetricProps) {
  return (
    <div className="sk-metric">
      <div className="sk-metric__label">{icon}{label}</div>
      <div className="sk-metric__value">{value}{unit && <span className="sk-metric__unit">{unit}</span>}</div>
      {trend && <Sparkline data={trend} />}
      {foot && <div className="sk-metric__foot">{foot}</div>}
    </div>
  );
}

/* ---------- Meter ---------- */
export type MeterProps = { label: string; value: number; max?: number; display?: string; thresholds?: { warn: number; danger: number } };
export function Meter({ label, value, max = 100, display, thresholds = { warn: 75, danger: 90 } }: MeterProps) {
  const pct = Math.max(0, Math.min(100, (value / max) * 100));
  const tone = pct >= thresholds.danger ? "danger" : pct >= thresholds.warn ? "warn" : "ok";
  return (
    <div className={cx("sk-meter", `sk-meter--${tone}`)}>
      <div className="sk-meter__row"><span>{label}</span><span className="sk-meter__value">{display ?? `${Math.round(pct)}%`}</span></div>
      <div className="sk-meter__track" role="meter" aria-label={label} aria-valuenow={value} aria-valuemin={0} aria-valuemax={max}>
        <div className="sk-meter__fill" style={{ width: `${pct}%` }} />
      </div>
    </div>
  );
}

/* ---------- LogViewer ---------- */
/** `id` is a stable key for a line; set it when lines are dropped from the front of a streaming buffer. */
export type LogLine = { id?: number; ts: string; level?: "info" | "warn" | "error" | "debug"; msg: string };
export type LogViewerProps = { title: string; lines: LogLine[]; height?: number | string; following?: boolean; onToggleFollow?: () => void; onDownload?: () => void; highlight?: string; toolbar?: React.ReactNode };
function mark(msg: string, q?: string) {
  if (!q) return msg;
  const i = msg.toLowerCase().indexOf(q.toLowerCase());
  if (i < 0) return msg;
  return <>{msg.slice(0, i)}<mark className="sk-log__mark">{msg.slice(i, i + q.length)}</mark>{msg.slice(i + q.length)}</>;
}
export function LogViewer({ title, lines, height = 320, following = true, onToggleFollow, onDownload, highlight, toolbar }: LogViewerProps) {
  const ref = React.useRef<HTMLDivElement>(null);
  React.useEffect(() => { if (following && ref.current) ref.current.scrollTop = ref.current.scrollHeight; }, [lines, following]);
  return (
    <div className="sk-log">
      <div className="sk-log__bar">
        <span className="sk-log__title">{title}</span>
        <span style={{ flex: 1 }} />
        {toolbar}
        <Button size="sm" variant="ghost" icon={following ? <Pause /> : <Play />} onClick={onToggleFollow}>{following ? "Pause" : "Follow"}</Button>
        {onDownload && <Button size="sm" variant="ghost" iconOnly icon={<Download />} aria-label="Download logs" onClick={onDownload} />}
      </div>
      <div className="sk-log__body" ref={ref} style={{ height }} role="log" aria-live={following ? "polite" : "off"}>
        {lines.map((l, i) => (
          <div className="sk-log__line" key={l.id ?? i}>
            <span className="sk-log__ts">{l.ts}</span>
            <span className={cx("sk-log__lvl", l.level && `sk-log__lvl--${l.level}`)}>{(l.level ?? "").toUpperCase()}</span>
            <span className="sk-log__msg">{mark(l.msg, highlight)}</span>
          </div>
        ))}
      </div>
    </div>
  );
}

/* ---------- CodeBlock (YAML-aware, minimal) ---------- */
function yamlLine(line: string): React.ReactNode {
  const com = line.indexOf("#");
  if (/^\s*#/.test(line)) return <span className="tk-com">{line}</span>;
  const m = /^(\s*-?\s*)([A-Za-z0-9_.\/-]+)(:)(.*)$/.exec(com > 0 ? line.slice(0, com) : line);
  const tail = com > 0 ? <span className="tk-com">{line.slice(com)}</span> : null;
  if (!m) return <>{line}</>;
  const v = m[4];
  const val = /^\s*(".*"|'.*')\s*$/.test(v) ? <span className="tk-str">{v}</span> : /^\s*-?\d+(\.\d+)?\s*$|^\s*(true|false)\s*$/.test(v) ? <span className="tk-num">{v}</span> : v;
  return <>{m[1]}<span className="tk-key">{m[2]}</span>{m[3]}{val}{tail}</>;
}
export type CodeBlockProps = { code: string; filename?: string; language?: "yaml" | "text"; maxHeight?: number | string };
export function CodeBlock({ code, filename, language = "yaml", maxHeight }: CodeBlockProps) {
  const [copied, setCopied] = React.useState(false);
  const copy = () => { navigator.clipboard?.writeText(code); setCopied(true); setTimeout(() => setCopied(false), 1200); };
  return (
    <div className="sk-code">
      <div className="sk-code__bar">
        <span>{filename ?? language}</span>
        <Button size="sm" variant="ghost" icon={copied ? <Check /> : <Copy />} onClick={copy}>{copied ? "Copied" : "Copy"}</Button>
      </div>
      <pre style={{ maxHeight }}>
        {code.split("\n").map((l, i) => <span className="sk-code__ln" key={i}>{language === "yaml" ? yamlLine(l) : l || " "}</span>)}
      </pre>
    </div>
  );
}
