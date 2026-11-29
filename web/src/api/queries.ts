import { useQuery } from "@tanstack/react-query";
import { getJSON } from "./client";
import type { Cluster, ContextList, Session } from "./types";

/** How often live data is refetched. */
const REFRESH_MS = 5000;

const enc = encodeURIComponent;

export function useSession() {
  return useQuery({ queryKey: ["session"], queryFn: () => getJSON<Session>("/session"), staleTime: Infinity });
}

export function useContexts() {
  return useQuery({ queryKey: ["contexts"], queryFn: () => getJSON<ContextList>("/contexts"), staleTime: Infinity });
}

export function useCluster(ctx: string) {
  return useQuery({
    queryKey: ["cluster", ctx],
    queryFn: () => getJSON<Cluster>(`/contexts/${enc(ctx)}/cluster`),
    refetchInterval: REFRESH_MS,
    enabled: ctx !== "",
  });
}
