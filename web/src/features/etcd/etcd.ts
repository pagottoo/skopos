import type { Etcd, EtcdMember } from "../../api/types";

const reachable = (e: Etcd) => e.members.filter((m) => !m.error);

/**
 * The cluster-level etcd state. The result is passed to StatusBadge, so every
 * value it can return must be in STATUS_TONE.
 *
 * "Reachable" means a member answered Skopos. That is the only evidence there
 * is, so the rules are about what can be vouched for:
 *
 * Failed: fewer voting members answer than a quorum needs, or an alarm is
 *   active (NOSPACE and CORRUPT both stop etcd from accepting writes).
 * Degraded: a quorum answers, but some member does not, or no member that
 *   answers is the leader (the leader may be the one that is unreachable), or
 *   the alarms could not be read (no alarm seen is not "no alarms").
 */
export function etcdHealth(e: Etcd): "Healthy" | "Degraded" | "Failed" {
  const voters = e.members.filter((m) => !m.learner);
  const answering = voters.filter((m) => !m.error);
  const quorum = Math.floor(voters.length / 2) + 1;
  if (answering.length < quorum || e.alarms.length > 0) return "Failed";

  const everyoneAnswers = e.members.every((m) => !m.error);
  return everyoneAnswers && answering.some((m) => m.leader) && !e.alarmsError ? "Healthy" : "Degraded";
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
