import type { ReactNode } from "react";
import type { UseQueryResult } from "@tanstack/react-query";
import { Alert, Button, Skeleton } from "../components";
import { t } from "../i18n/en";

type QueryStateProps<T> = {
  query: UseQueryResult<T, Error>;
  /** Title of the error shown when the first load fails. */
  errorTitle?: string;
  children: (data: T) => ReactNode;
};

/**
 * Renders a query's three states the same way everywhere:
 * - first load: skeleton;
 * - first load failed: the error, with a retry;
 * - loaded: the content. If a later refresh fails, the content stays, under an
 *   alert, because stale data with a warning beats an empty screen.
 */
export function QueryState<T>({ query, errorTitle = t.errors.loadFailed, children }: QueryStateProps<T>) {
  const retry = <Button size="sm" onClick={() => query.refetch()}>{t.common.tryAgain}</Button>;
  const cause = query.error ? <code className="sk-inline-code">{query.error.message}</code> : null;

  if (query.data === undefined) {
    if (!query.isError) return <Skeleton />;
    return <Alert tone="danger" title={errorTitle} actions={retry}>{cause}</Alert>;
  }
  return (
    <>
      {query.isError && <Alert tone="danger" title={t.errors.refreshFailed} actions={retry}>{cause}</Alert>}
      {children(query.data)}
    </>
  );
}
