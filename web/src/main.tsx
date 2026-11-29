import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import "./styles/tokens.css";
import "./styles/skopos.css";
import { Card, StatusBadge } from "./components";

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <div className="sk-root">
      <Card title="Skopos">
        <StatusBadge status="Running" />
      </Card>
    </div>
  </StrictMode>,
);
