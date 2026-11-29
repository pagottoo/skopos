import { useEffect } from "react";
import { Outlet, useMatch, useNavigate, useParams } from "react-router-dom";
import { Database, Moon, Server, Sun } from "lucide-react";
import { useCluster, useContexts, useSession } from "../api/queries";
import { AppShell, Badge, Button, Select, StatusBadge, TopbarSpacer } from "../components";
import { clusterHealth, nodeStatus } from "../features/fleet/fleet";
import { t } from "../i18n/en";
import { ErrorBoundary } from "./ErrorBoundary";
import { etcdPath, fleetPath } from "./paths";
import { useMediaQuery, useTheme } from "./hooks";

const ICON = { size: 16, strokeWidth: 1.75, "aria-hidden": true } as const;

/**
 * Design-system components render plain <a href> links (breadcrumbs). This
 * turns a click on any same-origin link into client-side navigation, so they
 * do not reload the page.
 */
function useClientSideLinks() {
  const navigate = useNavigate();
  useEffect(() => {
    const onClick = (e: MouseEvent) => {
      if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
      const link = (e.target as Element).closest?.("a[href]") as HTMLAnchorElement | null;
      if (!link || link.target || link.hasAttribute("download") || link.origin !== window.location.origin) return;
      if (link.pathname.startsWith("/api/")) return;
      e.preventDefault();
      navigate(link.pathname + link.search + link.hash);
    };
    document.addEventListener("click", onClick);
    return () => document.removeEventListener("click", onClick);
  }, [navigate]);
}

/** The single AppShell. Pages render inside it through <Outlet />. */
export function Shell() {
  const { ctx = "", node = "" } = useParams();
  const navigate = useNavigate();
  // Matching the route, not the path text, is correct for context names that need URL encoding.
  const onEtcd = useMatch("/c/:ctx/etcd/*") !== null;
  const session = useSession();
  const contexts = useContexts();
  const cluster = useCluster(ctx);
  const collapsed = useMediaQuery("(max-width: 1100px)");
  const [theme, toggleTheme] = useTheme();
  useClientSideLinks();

  const problems = cluster.data?.nodes.filter((n) => nodeStatus(n) !== "Running").length ?? 0;

  // ponytail: a native select stands in for the design system's ContextSwitcher
  // popover. Build the popover when someone has enough contexts to need search.
  const contextSelect = (
    <Select
      aria-label={t.shell.context}
      value={ctx}
      onChange={(e) => navigate(fleetPath(e.target.value))}
      // The current context is always listed, even one the backend does not know, so the select shows where you are.
      options={[...new Set([...(contexts.data?.contexts ?? []), ctx])].map((c) => ({ value: c, label: c }))}
    />
  );

  return (
    <AppShell
      collapsed={collapsed}
      current={onEtcd ? "etcd" : "fleet"}
      onNavigate={(id) => navigate(id === "etcd" ? etcdPath(ctx) : fleetPath(ctx))}
      nav={[
        {
          id: "fleet",
          label: t.shell.navFleet,
          section: t.shell.sectionCluster,
          icon: <Server {...ICON} />,
          badge: problems > 0 ? <Badge tone="danger">{problems}</Badge> : undefined,
        },
        { id: "etcd", label: t.shell.navEtcd, section: t.shell.sectionCluster, icon: <Database {...ICON} /> },
      ]}
      topbar={
        <>
          {contextSelect}
          {cluster.data && <StatusBadge status={clusterHealth(cluster.data.nodes)} />}
          <TopbarSpacer />
          <Button
            variant="ghost"
            iconOnly
            icon={theme === "dark" ? <Sun {...ICON} /> : <Moon {...ICON} />}
            aria-label={theme === "dark" ? t.shell.useLightTheme : t.shell.useDarkTheme}
            onClick={toggleTheme}
          />
        </>
      }
      footer={
        session.data && (
          <div className="sk-stack">
            <span>{t.shell.version(session.data.version)}</span>
            {/* The span keeps the badge at its own width inside the stretching stack. */}
            {session.data.demo && <span><Badge tone="info">{t.shell.demoMode}</Badge></span>}
          </div>
        )
      }
    >
      {/* Keyed on the page, not the full path: a tab change must not remount the page and drop keyboard focus. */}
      <ErrorBoundary key={`${ctx} ${onEtcd ? "etcd" : node}`}>
        <Outlet />
      </ErrorBoundary>
    </AppShell>
  );
}
