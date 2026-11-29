import { Navigate, Route, Routes } from "react-router-dom";
import { useContexts } from "../api/queries";
import { Alert, Button, Card } from "../components";
import { EtcdPage } from "../features/etcd/EtcdPage";
import { FleetPage } from "../features/fleet/FleetPage";
import { t } from "../i18n/en";
import { fleetPath } from "./paths";
import { Shell } from "./Shell";

/** "/" has no context yet: send the user to the default one. */
function DefaultContextRedirect() {
  const contexts = useContexts();
  if (contexts.isPending) {
    return <div className="sk-root sk-main__inner">{t.common.loading}</div>;
  }
  if (contexts.isError) {
    return (
      <div className="sk-root sk-main__inner">
        <Alert
          tone="danger"
          title={t.errors.contextsFailed}
          actions={<Button size="sm" onClick={() => contexts.refetch()}>{t.common.tryAgain}</Button>}
        >
          <code className="sk-inline-code">{contexts.error.message}</code>
        </Alert>
      </div>
    );
  }
  if (!contexts.data.default) {
    return (
      <div className="sk-root sk-main__inner">
        <Alert tone="warn" title={t.errors.noContexts} />
      </div>
    );
  }
  return <Navigate to={fleetPath(contexts.data.default)} replace />;
}

function NotBuiltYet() {
  return <Card>{t.common.notBuiltYet}</Card>;
}

export function AppRoutes() {
  return (
    <Routes>
      <Route path="/" element={<DefaultContextRedirect />} />
      <Route path="/c/:ctx" element={<Shell />}>
        <Route index element={<FleetPage />} />
        <Route path="etcd" element={<EtcdPage />} />
        <Route path="nodes/:node/:tab?" element={<NotBuiltYet />} />
      </Route>
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  );
}
