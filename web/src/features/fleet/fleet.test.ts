import { describe, expect, it } from "vitest";
import type { Node } from "../../api/types";
import { clusterHealth, filterNodes, nodeStatus, sortNodes, summarize } from "./fleet";

function node(over: Partial<Node>): Node {
  return {
    hostname: "n",
    role: "worker",
    addresses: ["10.0.0.1"],
    talosVersion: "v1.9.5",
    kubeletVersion: "v1.32.3",
    stage: "running",
    ready: true,
    cpuUsage: 0.1,
    memoryUsedBytes: 1,
    memoryTotalBytes: 4,
    uptimeSeconds: 100,
    ...over,
  };
}

const cp1 = node({ hostname: "cp-1", role: "controlplane", addresses: ["10.5.0.2"], cpuUsage: 0.2 });
const w1 = node({ hostname: "worker-1", addresses: ["10.5.0.5"], talosVersion: "v1.9.4", cpuUsage: 0.6 });
const w10 = node({ hostname: "worker-10", addresses: ["10.5.0.14"], cpuUsage: 0.4 });
const down: Node = {
  hostname: "worker-2",
  role: "worker",
  addresses: ["10.5.0.6"],
  ready: false,
  cpuUsage: 0,
  memoryUsedBytes: 0,
  memoryTotalBytes: 0,
  uptimeSeconds: 0,
  error: "connection refused",
};
const all = [w10, down, cp1, w1];

describe("nodeStatus", () => {
  it("is Unreachable when the node has an error, whatever else it says", () => {
    expect(nodeStatus(down)).toBe("Unreachable");
    expect(nodeStatus(node({ error: "x", ready: true }))).toBe("Unreachable");
  });
  it("is NotReady when reachable but not ready", () => {
    expect(nodeStatus(node({ ready: false }))).toBe("NotReady");
  });
  it("is the capitalised stage otherwise", () => {
    expect(nodeStatus(node({ stage: "running" }))).toBe("Running");
    expect(nodeStatus(node({ stage: "booting" }))).toBe("Booting");
    expect(nodeStatus(node({ stage: undefined }))).toBe("Unknown");
  });
});

describe("clusterHealth", () => {
  it("is Healthy only when every node is Running", () => {
    expect(clusterHealth([cp1, w1])).toBe("Healthy");
    expect(clusterHealth(all)).toBe("Degraded");
    expect(clusterHealth([node({ stage: "booting" })])).toBe("Degraded");
  });
});

describe("summarize", () => {
  it("counts roles and readiness and lists distinct versions", () => {
    const s = summarize(all);
    expect(s.total).toBe(4);
    expect(s.running).toBe(3);
    expect(s.controlPlanes).toBe(1);
    expect(s.workers).toBe(3);
    expect(s.unreachable).toEqual([down]);
    expect(s.talosVersions).toEqual(["v1.9.4", "v1.9.5"]);
  });
  it("averages CPU and sums memory over reachable nodes only", () => {
    const s = summarize(all);
    expect(s.cpuUsage).toBeCloseTo((0.4 + 0.2 + 0.6) / 3);
    expect(s.memoryUsedBytes).toBe(3);
    expect(s.memoryTotalBytes).toBe(12);
  });
  it("reports zero usage when no node is reachable", () => {
    expect(summarize([down]).cpuUsage).toBe(0);
  });
});

describe("filterNodes", () => {
  it("matches hostname or address, case-insensitively", () => {
    expect(filterNodes(all, { q: "CP-", role: "", status: "" })).toEqual([cp1]);
    expect(filterNodes(all, { q: "10.5.0.6", role: "", status: "" })).toEqual([down]);
  });
  it("filters by role", () => {
    expect(filterNodes(all, { q: "", role: "controlplane", status: "" })).toEqual([cp1]);
  });
  it("filters by status group", () => {
    expect(filterNodes(all, { q: "", role: "", status: "problem" })).toEqual([down]);
    expect(filterNodes(all, { q: "", role: "", status: "ok" })).toEqual([w10, cp1, w1]);
  });
  it("combines filters", () => {
    expect(filterNodes(all, { q: "worker", role: "worker", status: "ok" })).toEqual([w10, w1]);
  });
});

describe("sortNodes", () => {
  it("sorts hostnames naturally, so worker-2 comes before worker-10", () => {
    expect(sortNodes(all, "hostname", "asc").map((n) => n.hostname)).toEqual([
      "cp-1",
      "worker-1",
      "worker-2",
      "worker-10",
    ]);
  });
  it("sorts by CPU descending, with unreachable nodes last", () => {
    expect(sortNodes(all, "cpu", "desc").map((n) => n.hostname)).toEqual([
      "worker-1",
      "worker-10",
      "cp-1",
      "worker-2",
    ]);
  });
  it("keeps unreachable nodes last when ascending too", () => {
    expect(sortNodes(all, "cpu", "asc").map((n) => n.hostname)).toEqual([
      "cp-1",
      "worker-10",
      "worker-1",
      "worker-2",
    ]);
  });
  it("does not mutate its input", () => {
    const input = [...all];
    sortNodes(input, "hostname", "asc");
    expect(input).toEqual(all);
  });
});
