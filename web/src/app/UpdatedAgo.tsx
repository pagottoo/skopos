import { useEffect, useState } from "react";
import { t } from "../i18n/en";

/** "Updated 4s ago", ticking once a second. `at` is a query's `dataUpdatedAt`. */
export function UpdatedAgo({ at }: { at: number }) {
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    const id = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(id);
  }, []);
  return <span>{t.common.updated(Math.max(0, Math.floor((now - at) / 1000)))}</span>;
}
