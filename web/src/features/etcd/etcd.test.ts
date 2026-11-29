import { describe, expect, it } from "vitest";
import type { Etcd, EtcdMember } from "../../api/types";
import { etcdHealth, etcdSummary, memberRole } from "./etcd";

const member = (over: Partial<EtcdMember>): EtcdMember => ({
  hostname: "cp",
  nodeId: "cp",
  id: "1",
  leader: false,
  learner: false,
  dbSizeBytes: 100,
  ...over,
});

const leader = member({ hostname: "cp-1", id: "a", leader: true, dbSizeBytes: 300 });
const follower = member({ hostname: "cp-2", id: "b", dbSizeBytes: 200 });
const learner = member({ hostname: "cp-3", id: "c", learner: true });
const down = member({ hostname: "cp-4", id: "d", dbSizeBytes: 0, error: "connection refused" });

const etcd = (members: EtcdMember[], alarms: string[] = []): Etcd => ({ members, alarms });

const follower2 = member({ hostname: "cp-5", id: "e" });
const down2 = member({ hostname: "cp-6", id: "f", dbSizeBytes: 0, error: "timeout" });

describe("etcdHealth", () => {
  it("is Healthy when every member answers, one leads and there are no alarms", () => {
    expect(etcdHealth(etcd([leader, follower, learner]))).toBe("Healthy");
    expect(etcdHealth(etcd([leader]))).toBe("Healthy");
  });
  it("is Degraded when a member is unreachable but a quorum still answers", () => {
    expect(etcdHealth(etcd([leader, follower, down]))).toBe("Degraded");
  });
  it("is Degraded, not Failed, when the unreachable member is the leader and a quorum answers", () => {
    expect(etcdHealth(etcd([{ ...leader, error: "timeout" }, follower, follower2]))).toBe("Degraded");
  });
  it("is Failed when fewer voting members answer than a quorum, even if one still claims to lead", () => {
    expect(etcdHealth(etcd([leader, down, down2]))).toBe("Failed");
    expect(etcdHealth(etcd([{ ...leader, error: "timeout" }, follower]))).toBe("Failed");
  });
  it("does not count learners toward quorum", () => {
    expect(etcdHealth(etcd([learner]))).toBe("Failed");
    expect(etcdHealth(etcd([leader, down, learner]))).toBe("Failed");
  });
  it("is Failed when an alarm is active, because etcd stops accepting writes", () => {
    expect(etcdHealth(etcd([leader, follower], ["NOSPACE"]))).toBe("Failed");
  });
  it("is Degraded, not Healthy, when the alarms could not be read", () => {
    expect(etcdHealth({ ...etcd([leader, follower, learner]), alarmsError: "timeout" })).toBe("Degraded");
  });
  it("stays Failed without a quorum when the alarms could not be read", () => {
    expect(etcdHealth({ ...etcd([leader, down, down2]), alarmsError: "timeout" })).toBe("Failed");
  });
  it("is Failed for an empty member list", () => {
    expect(etcdHealth(etcd([]))).toBe("Failed");
  });
});

describe("etcdSummary", () => {
  it("counts members, names the leader and reports the largest database", () => {
    expect(etcdSummary(etcd([leader, follower, down]))).toEqual({
      total: 3,
      reachable: 2,
      leader: "cp-1",
      dbSizeBytes: 300,
    });
  });
  it("has no leader and zero size when nothing answers", () => {
    expect(etcdSummary(etcd([down]))).toEqual({ total: 1, reachable: 0, leader: null, dbSizeBytes: 0 });
  });
});

describe("memberRole", () => {
  it("prefers leader, then learner, then follower", () => {
    expect(memberRole(leader)).toBe("leader");
    expect(memberRole(learner)).toBe("learner");
    expect(memberRole(follower)).toBe("follower");
  });
});
