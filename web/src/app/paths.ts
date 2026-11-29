/** The one place that builds UI paths, so route shapes are not repeated across screens. */
const enc = encodeURIComponent;

export const fleetPath = (ctx: string) => `/c/${enc(ctx)}`;
export const etcdPath = (ctx: string) => `${fleetPath(ctx)}/etcd`;
export const nodePath = (ctx: string, hostname: string, tab?: string) =>
  `${fleetPath(ctx)}/nodes/${enc(hostname)}${tab ? `/${tab}` : ""}`;
