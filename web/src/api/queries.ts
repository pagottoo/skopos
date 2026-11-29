import { useQuery } from "@tanstack/react-query";
import { getJSON } from "./client";
import type { Cluster, ContextList, Disks, Etcd, Network, NodeOverview, Service, Session } from "./types";

/** How often live data is refetched. */
const REFRESH_MS = 5000;

const enc = encodeURIComponent;
const contextBase = (ctx: string) => `/contexts/${enc(ctx)}`;
const nodeBase = (ctx: string, node: string) => `${contextBase(ctx)}/nodes/${enc(node)}`;

/** A query for live data: refetched on an interval, skipped until its path parameters exist. */
function useLive<T>(key: string[], path: string) {
  return useQuery({
    queryKey: key,
    queryFn: () => getJSON<T>(path),
    refetchInterval: REFRESH_MS,
    enabled: key.every((part) => part !== ""),
  });
}

export function useSession() {
  return useQuery({ queryKey: ["session"], queryFn: () => getJSON<Session>("/session"), staleTime: Infinity });
}

export function useContexts() {
  return useQuery({ queryKey: ["contexts"], queryFn: () => getJSON<ContextList>("/contexts"), staleTime: Infinity });
}

export const useCluster = (ctx: string) => useLive<Cluster>(["cluster", ctx], `${contextBase(ctx)}/cluster`);
export const useEtcd = (ctx: string) => useLive<Etcd>(["etcd", ctx], `${contextBase(ctx)}/etcd`);
export const useNode = (ctx: string, node: string) => useLive<NodeOverview>(["node", ctx, node], nodeBase(ctx, node));
export const useServices = (ctx: string, node: string) =>
  useLive<Service[]>(["services", ctx, node], `${nodeBase(ctx, node)}/services`);
export const useNetwork = (ctx: string, node: string) =>
  useLive<Network>(["network", ctx, node], `${nodeBase(ctx, node)}/network`);
export const useDisks = (ctx: string, node: string) =>
  useLive<Disks>(["disks", ctx, node], `${nodeBase(ctx, node)}/disks`);

/** The Server-Sent Events URL for a node's kernel log or one of its services' logs. */
export function streamURL(ctx: string, node: string, source: "dmesg" | { service: string }): string {
  const tail = source === "dmesg" ? "dmesg" : `logs/${enc(source.service)}`;
  return `/api/v1${nodeBase(ctx, node)}/${tail}`;
}
