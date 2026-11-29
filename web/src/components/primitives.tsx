import * as React from "react";
import { ChevronDown, Search, CheckCircle2, AlertTriangle, XCircle, Info } from "lucide-react";

const cx = (...c: Array<string | false | null | undefined>) => c.filter(Boolean).join(" ");

/* ---------- Button ---------- */
export type ButtonProps = React.ButtonHTMLAttributes<HTMLButtonElement> & {
  variant?: "primary" | "secondary" | "ghost" | "danger";
  size?: "sm" | "md";
  icon?: React.ReactNode;
  iconOnly?: boolean;
};
export function Button({ variant = "secondary", size = "md", icon, iconOnly, className, children, ...rest }: ButtonProps) {
  return (
    <button
      type="button"
      {...rest}
      className={cx("sk-btn", `sk-btn--${variant}`, size === "sm" && "sk-btn--sm", iconOnly && "sk-btn--icon", className)}
    >
      {icon}
      {!iconOnly && children}
    </button>
  );
}

/* ---------- Badge / StatusBadge ---------- */
export type Tone = "neutral" | "ok" | "warn" | "danger" | "info" | "beacon" | "outline";
export type BadgeProps = { tone?: Tone; dot?: boolean; pulse?: boolean; icon?: React.ReactNode; children: React.ReactNode };
export function Badge({ tone = "neutral", dot, pulse, icon, children }: BadgeProps) {
  return (
    <span className={cx("sk-badge", tone !== "neutral" && `sk-badge--${tone}`, pulse && "sk-badge--pulse")}>
      {dot && <span className="sk-badge__dot" aria-hidden="true" />}
      {icon}
      {children}
    </span>
  );
}

/** Maps Talos / Kubernetes states to a tone. Extend here, never pick colors in screens. */
export const STATUS_TONE: Record<string, Tone> = {
  Running: "ok", Ready: "ok", Healthy: "ok", Finished: "ok", Up: "ok",
  Booting: "info", Installing: "info", Maintenance: "info", Waiting: "info", Preparing: "info", Starting: "info",
  Upgrading: "warn", Rebooting: "warn", Degraded: "warn", Pending: "warn", Stopping: "warn",
  Failed: "danger", NotReady: "danger", Unhealthy: "danger", Stopped: "danger", Unreachable: "danger", Down: "danger", Unknown: "neutral", Skipped: "neutral",
};
export type StatusBadgeProps = { status: string; label?: string };
export function StatusBadge({ status, label }: StatusBadgeProps) {
  const tone = STATUS_TONE[status] ?? "neutral";
  const pulse = tone === "info" || status === "Upgrading" || status === "Rebooting";
  return <Badge tone={tone} dot pulse={pulse}>{label ?? status}</Badge>;
}

/* ---------- Field / Input / Select ---------- */
export type FieldProps = { label: string; hint?: string; error?: string; htmlFor?: string; children: React.ReactNode };
export function Field({ label, hint, error, htmlFor, children }: FieldProps) {
  return (
    <div className="sk-field">
      <label className="sk-field__label" htmlFor={htmlFor}>{label}</label>
      {children}
      {error ? <span className="sk-field__error">{error}</span> : hint ? <span className="sk-field__hint">{hint}</span> : null}
    </div>
  );
}

export type InputProps = React.InputHTMLAttributes<HTMLInputElement> & { mono?: boolean; search?: boolean; invalid?: boolean };
export function Input({ mono, search, invalid, className, ...rest }: InputProps) {
  const el = <input {...rest} aria-invalid={invalid || undefined} className={cx("sk-input", mono && "sk-input--mono", className)} />;
  return search ? <span className="sk-input-wrap"><Search aria-hidden="true" />{el}</span> : el;
}

export type SelectProps = React.SelectHTMLAttributes<HTMLSelectElement> & { options: Array<{ value: string; label: string }> };
export function Select({ options, className, ...rest }: SelectProps) {
  return (
    <span className="sk-select-wrap">
      <select {...rest} className={cx("sk-select", className)}>
        {options.map((o) => <option key={o.value} value={o.value}>{o.label}</option>)}
      </select>
      <ChevronDown aria-hidden="true" />
    </span>
  );
}

/* ---------- Card ---------- */
export type CardProps = { title?: React.ReactNode; subtitle?: React.ReactNode; actions?: React.ReactNode; flush?: boolean; children: React.ReactNode; className?: string };
export function Card({ title, subtitle, actions, flush, children, className }: CardProps) {
  return (
    <section className={cx("sk-card", className)}>
      {(title || actions) && (
        <header className="sk-card__head">
          <div>
            {title && <h3 className="sk-card__title">{title}</h3>}
            {subtitle && <div className="sk-card__sub">{subtitle}</div>}
          </div>
          {actions && <div className="sk-card__actions">{actions}</div>}
        </header>
      )}
      <div className={cx("sk-card__body", flush && "sk-card__body--flush")}>{children}</div>
    </section>
  );
}

/* ---------- Alert ---------- */
export type AlertProps = { tone?: "info" | "ok" | "warn" | "danger"; title?: string; actions?: React.ReactNode; children?: React.ReactNode };
const ALERT_ICON = { info: Info, ok: CheckCircle2, warn: AlertTriangle, danger: XCircle };
export function Alert({ tone = "info", title, actions, children }: AlertProps) {
  const Icon = ALERT_ICON[tone];
  return (
    <div className={cx("sk-alert", `sk-alert--${tone}`)} role={tone === "danger" ? "alert" : "status"}>
      <Icon aria-hidden="true" />
      <div>
        {title && <p className="sk-alert__title">{title}</p>}
        {children && <div className="sk-alert__body">{children}</div>}
      </div>
      {actions && <div className="sk-alert__actions">{actions}</div>}
    </div>
  );
}

/* ---------- Tabs ---------- */
export type TabItem = { id: string; label: string; icon?: React.ReactNode; count?: number };
export type TabsProps = { items: TabItem[]; value: string; onChange?: (id: string) => void };
export function Tabs({ items, value, onChange }: TabsProps) {
  return (
    <div className="sk-tabs" role="tablist">
      {items.map((t) => (
        <button key={t.id} type="button" role="tab" className="sk-tab" aria-selected={t.id === value} onClick={() => onChange?.(t.id)}>
          {t.icon}
          {t.label}
          {t.count !== undefined && <span className="sk-tab__count">{t.count}</span>}
        </button>
      ))}
    </div>
  );
}

/* ---------- Skeleton ---------- */
/** Placeholder blocks shown while content loads for the first time. */
export function Skeleton({ rows = 3 }: { rows?: number }) {
  return (
    <div className="sk-stack" aria-busy="true" aria-label="Loading">
      {Array.from({ length: rows }, (_, i) => <div key={i} className="sk-skeleton" />)}
    </div>
  );
}

export { cx };
