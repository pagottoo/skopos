import * as React from "react";
import { ChevronRight, ChevronsUpDown, AlertTriangle } from "lucide-react";
import { Button, Input, cx } from "./primitives";

/* ---------- AppShell ---------- */
export type NavItem = { id: string; label: string; icon: React.ReactNode; badge?: React.ReactNode; section?: string };
export type AppShellProps = {
  nav: NavItem[];
  current: string;
  onNavigate?: (id: string) => void;
  topbar?: React.ReactNode;
  footer?: React.ReactNode;
  collapsed?: boolean;
  children: React.ReactNode;
};
export function AppShell({ nav, current, onNavigate, topbar, footer, collapsed, children }: AppShellProps) {
  let lastSection: string | undefined;
  return (
    <div className={cx("sk-root", "sk-shell", collapsed && "sk-shell--collapsed")}>
      <aside className="sk-sidebar" aria-label="Main navigation">
        <div className="sk-sidebar__brand">
          <span className="sk-sidebar__brand-mark" aria-hidden="true" />
          <span className="sk-sidebar__brand-name">skopos</span>
        </div>
        <nav className="sk-sidebar__nav">
          {nav.map((n) => {
            const head = n.section && n.section !== lastSection ? <div className="sk-sidebar__section" key={`s-${n.section}`}>{n.section}</div> : null;
            lastSection = n.section ?? lastSection;
            return (
              <React.Fragment key={n.id}>
                {head}
                <button type="button" className="sk-nav-item" aria-current={n.id === current ? "page" : undefined} onClick={() => onNavigate?.(n.id)} title={collapsed ? n.label : undefined}>
                  {n.icon}
                  <span className="sk-nav-item__label">{n.label}</span>
                  {n.badge && <span className="sk-nav-item__badge">{n.badge}</span>}
                </button>
              </React.Fragment>
            );
          })}
        </nav>
        {footer && <div className="sk-sidebar__foot">{footer}</div>}
      </aside>
      <header className="sk-topbar">{topbar}</header>
      <main className="sk-main"><div className="sk-main__inner">{children}</div></main>
    </div>
  );
}

/* ---------- ContextSwitcher (cluster picker) ---------- */
export type ContextSwitcherProps = { kind?: string; name: string; onClick?: () => void };
export function ContextSwitcher({ kind = "Cluster", name, onClick }: ContextSwitcherProps) {
  return (
    <button type="button" className="sk-context sk-focus" onClick={onClick} aria-haspopup="listbox">
      <span className="sk-context__kind">{kind}</span>
      <span>{name}</span>
      <ChevronsUpDown aria-hidden="true" />
    </button>
  );
}

/* ---------- Topbar content helper ---------- */
export function TopbarSpacer() { return <span className="sk-topbar__spacer" />; }

/* ---------- PageHeader ---------- */
export type Crumb = { label: string; href?: string };
export type PageHeaderProps = { title: React.ReactNode; crumbs?: Crumb[]; description?: React.ReactNode; status?: React.ReactNode; actions?: React.ReactNode };
export function PageHeader({ title, crumbs, description, status, actions }: PageHeaderProps) {
  return (
    <div className="sk-page-head">
      <div className="sk-page-head__text">
        {crumbs && crumbs.length > 0 && (
          <nav className="sk-crumbs" aria-label="Breadcrumb">
            {crumbs.map((c, i) => (
              <React.Fragment key={i}>
                {i > 0 && <ChevronRight aria-hidden="true" />}
                {c.href ? <a href={c.href}>{c.label}</a> : <span>{c.label}</span>}
              </React.Fragment>
            ))}
          </nav>
        )}
        <h1 className="sk-page-head__title">{title}{status}</h1>
        {description && <p className="sk-page-head__desc">{description}</p>}
      </div>
      {actions && <div className="sk-page-head__actions">{actions}</div>}
    </div>
  );
}

/* ---------- ConfirmDialog (destructive ops: reboot, reset, upgrade, remove etcd member) ---------- */
export type ConfirmDialogProps = {
  open: boolean;
  title: string;
  description?: React.ReactNode;
  /** When set, the user must type this exact text (usually the node name) to enable confirm. */
  confirmText?: string;
  confirmLabel?: string;
  tone?: "danger" | "primary";
  inline?: boolean;
  children?: React.ReactNode;
  onConfirm?: () => void;
  onCancel?: () => void;
};
export function ConfirmDialog({ open, title, description, confirmText, confirmLabel = "Confirm", tone = "danger", inline, children, onConfirm, onCancel }: ConfirmDialogProps) {
  const [typed, setTyped] = React.useState("");
  if (!open) return null;
  const ok = !confirmText || typed === confirmText;
  return (
    <div className={cx("sk-scrim", inline && "sk-scrim--inline")} onClick={onCancel}>
      <div className="sk-dialog sk-root" role="alertdialog" aria-modal="true" aria-labelledby="sk-dlg-title" onClick={(e) => e.stopPropagation()}>
        <div className="sk-dialog__head">
          <div className="sk-dialog__icon"><AlertTriangle aria-hidden="true" /></div>
          <div>
            <h2 className="sk-dialog__title" id="sk-dlg-title">{title}</h2>
            {description && <p className="sk-dialog__desc">{description}</p>}
          </div>
        </div>
        <div className="sk-dialog__body">
          {children}
          {confirmText && (
            <div className="sk-field">
              <label className="sk-field__label">Type <code className="sk-inline-code">{confirmText}</code> to confirm</label>
              <Input mono value={typed} onChange={(e) => setTyped(e.target.value)} autoFocus />
            </div>
          )}
        </div>
        <div className="sk-dialog__foot">
          <Button variant="ghost" onClick={onCancel}>Cancel</Button>
          <Button variant={tone} disabled={!ok} onClick={onConfirm}>{confirmLabel}</Button>
        </div>
      </div>
    </div>
  );
}
