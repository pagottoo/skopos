import { describe, expect, it } from "vitest";
import type { Etcd, EtcdMember } from "../../api/types";
import { etcdHealth, etcdSummary, memberRole } from "./etcd";

const member = (over: Partial<EtcdMember>): EtcdMember => ({
  hostname: "cp",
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

describe("etcdHealth", () => {
  it("is Healthy when every member answers, one leads and there are no alarms", () => {
    expect(etcdHealth(etcd([leader, follower, learner]))).toBe("Healthy");
  });
  it("is Degraded when a member is unreachable", () => {
    expect(etcdHealth(etcd([leader, follower, down]))).toBe("Degraded");
  });
  it("is Degraded when an alarm is active", () => {
    expect(etcdHealth(etcd([leader, follower], ["NOSPACE"]))).toBe("Degraded");
  });
  it("is Failed when no reachable member is the leader", () => {
    expect(etcdHealth(etcd([follower, learner]))).toBe("Failed");
    expect(etcdHealth(etcd([{ ...leader, error: "timeout" }, follower]))).toBe("Failed");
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
