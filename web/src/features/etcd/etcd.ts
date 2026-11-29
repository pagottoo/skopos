import type { Etcd, EtcdMember } from "../../api/types";

const reachable = (e: Etcd) => e.members.filter((m) => !m.error);

/**
 * The cluster-level etcd state. The result is passed to StatusBadge, so every
 * value it can return must be in STATUS_TONE.
 *
 * Failed: no reachable member is the leader, so the cluster cannot commit writes.
 * Degraded: it works, but a member is unreachable or an alarm is active.
 */
export function etcdHealth(e: Etcd): "Healthy" | "Degraded" | "Failed" {
  const up = reachable(e);
  if (!up.some((m) => m.leader)) return "Failed";
  if (up.length < e.members.length || e.alarms.length > 0) return "Degraded";
  return "Healthy";
}

export type EtcdSummary = {
  total: number;
  reachable: number;
  /** Hostname of the leader, or null when no reachable member leads. */
  leader: string | null;
  /** The largest database among reachable members. */
  dbSizeBytes: number;
};

export function etcdSummary(e: Etcd): EtcdSummary {
  const up = reachable(e);
  return {
    total: e.members.length,
    reachable: up.length,
    leader: up.find((m) => m.leader)?.hostname ?? null,
    dbSizeBytes: Math.max(0, ...up.map((m) => m.dbSizeBytes)),
  };
}

export function memberRole(m: EtcdMember): "leader" | "learner" | "follower" {
  if (m.leader) return "leader";
  return m.learner ? "learner" : "follower";
}
