import type { Node } from "../../api/types";

/**
 * The single status word shown for a node. The result is passed to
 * StatusBadge, so every value it can return must be in STATUS_TONE.
 */
export function nodeStatus(n: Node): string {
  if (n.error) return "Unreachable";
  if (!n.ready) return "NotReady";
  if (!n.stage) return "Unknown";
  return n.stage[0].toUpperCase() + n.stage.slice(1);
}

const isRunning = (n: Node) => nodeStatus(n) === "Running";

/** Compares text the way people read it: "worker-2" before "worker-10", "v1.9.5" before "v1.10.0". */
const naturally = new Intl.Collator("en", { numeric: true, sensitivity: "base" });

/** A cluster with no nodes is not healthy: there is nothing to vouch for. */
export function clusterHealth(nodes: Node[]): "Healthy" | "Degraded" {
  return nodes.length > 0 && nodes.every(isRunning) ? "Healthy" : "Degraded";
}

/** The distinct, non-empty values, in natural order. */
function distinct(values: Array<string | undefined>): string[] {
  return [...new Set(values.filter((v): v is string => !!v))].sort(naturally.compare);
}

export type FleetSummary = {
  total: number;
  running: number;
  controlPlanes: number;
  workers: number;
  unreachable: Node[];
  /** Distinct versions among reachable nodes, oldest first. */
  talosVersions: string[];
  kubeletVersions: string[];
  /** Mean of reachable nodes, 0 to 1. */
  cpuUsage: number;
  memoryUsedBytes: number;
  memoryTotalBytes: number;
};

export function summarize(nodes: Node[]): FleetSummary {
  const reachable = nodes.filter((n) => !n.error);
  const sum = (pick: (n: Node) => number) => reachable.reduce((acc, n) => acc + pick(n), 0);
  return {
    total: nodes.length,
    running: nodes.filter(isRunning).length,
    controlPlanes: nodes.filter((n) => n.role === "controlplane").length,
    workers: nodes.filter((n) => n.role === "worker").length,
    unreachable: nodes.filter((n) => !!n.error),
    talosVersions: distinct(reachable.map((n) => n.talosVersion)),
    kubeletVersions: distinct(reachable.map((n) => n.kubeletVersion)),
    cpuUsage: reachable.length ? sum((n) => n.cpuUsage) / reachable.length : 0,
    memoryUsedBytes: sum((n) => n.memoryUsedBytes),
    memoryTotalBytes: sum((n) => n.memoryTotalBytes),
  };
}

export type NodeFilter = {
  /** Substring of hostname or address. */
  q: string;
  /** "" for any role. */
  role: string;
  /** "" for any, "ok" for Running, "problem" for everything else. */
  status: string;
};

export function filterNodes(nodes: Node[], f: NodeFilter): Node[] {
  const q = f.q.trim().toLowerCase();
  return nodes.filter((n) => {
    if (q && !n.hostname.toLowerCase().includes(q) && !n.addresses.some((a) => a.toLowerCase().includes(q))) return false;
    if (f.role && n.role !== f.role) return false;
    if (f.status === "ok" && !isRunning(n)) return false;
    if (f.status === "problem" && isRunning(n)) return false;
    return true;
  });
}

export const SORT_KEYS = ["hostname", "role", "status", "talos", "cpu", "memory", "uptime"] as const;
export type SortKey = (typeof SORT_KEYS)[number];
export type SortDir = "asc" | "desc";

/** The value a node is sorted by. Unreachable nodes have no metrics: null. */
function sortValue(n: Node, key: SortKey): string | number | null {
  switch (key) {
    case "hostname":
      return n.hostname;
    case "role":
      return n.role;
    case "status":
      return nodeStatus(n);
    case "talos":
      return n.talosVersion ?? null;
    case "cpu":
      return n.error ? null : n.cpuUsage;
    case "memory":
      return n.error || !n.memoryTotalBytes ? null : n.memoryUsedBytes / n.memoryTotalBytes;
    case "uptime":
      return n.error ? null : n.uptimeSeconds;
  }
}

/** Returns a sorted copy. Nodes without a value for the key always come last. */
export function sortNodes(nodes: Node[], key: SortKey, dir: SortDir): Node[] {
  const sign = dir === "asc" ? 1 : -1;
  return [...nodes].sort((a, b) => {
    const va = sortValue(a, key);
    const vb = sortValue(b, key);
    const byHostname = naturally.compare(a.hostname, b.hostname);
    if (va === null || vb === null) return va === vb ? byHostname : va === null ? 1 : -1;
    const cmp = typeof va === "number" && typeof vb === "number" ? va - vb : naturally.compare(String(va), String(vb));
    return sign * cmp || byHostname;
  });
}
