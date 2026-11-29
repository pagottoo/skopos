import { Component, type ReactNode } from "react";
import { Alert, Button } from "../components";
import { t } from "../i18n/en";

/**
 * Catches a render error in a page (for example an API response with an
 * unexpected shape) and shows it, instead of leaving the whole app blank.
 * The shell stays usable. Give it a `key` that changes on navigation so the
 * next page starts clean.
 */
export class ErrorBoundary extends Component<{ children: ReactNode }, { error: Error | null }> {
  state: { error: Error | null } = { error: null };

  static getDerivedStateFromError(error: Error) {
    return { error };
  }

  render() {
    if (!this.state.error) return this.props.children;
    return (
      <Alert
        tone="danger"
        title={t.errors.pageCrashed}
        actions={<Button size="sm" onClick={() => window.location.reload()}>{t.common.reload}</Button>}
      >
        <code className="sk-inline-code">{this.state.error.message}</code>
      </Alert>
    );
  }
}
