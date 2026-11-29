import { describe, expect, it } from "vitest";
import { appendLine, decodeEvent, formatClock } from "./lineStream";

describe("appendLine", () => {
  it("appends without mutating the input", () => {
    const before = ["a"];
    expect(appendLine(before, "b", 10)).toEqual(["a", "b"]);
    expect(before).toEqual(["a"]);
  });
  it("drops the oldest lines once the cap is reached", () => {
    expect(appendLine(["a", "b", "c"], "d", 3)).toEqual(["b", "c", "d"]);
    expect(appendLine(["a", "b", "c", "d", "e"], "f", 3)).toEqual(["d", "e", "f"]);
  });
});

describe("decodeEvent", () => {
  it("decodes the JSON string the backend sends", () => {
    expect(decodeEvent('"kubelet: started"')).toBe("kubelet: started");
    expect(decodeEvent('"a\\rb"')).toBe("a\rb");
  });
  it("returns the raw data when it is not a JSON string", () => {
    expect(decodeEvent("plain text")).toBe("plain text");
    expect(decodeEvent("42")).toBe("42");
    expect(decodeEvent("")).toBe("");
  });
});

describe("formatClock", () => {
  it("formats local time with zero-padded milliseconds", () => {
    expect(formatClock(new Date(2026, 0, 2, 3, 4, 5, 6))).toBe("03:04:05.006");
    expect(formatClock(new Date(2026, 0, 2, 23, 59, 59, 999))).toBe("23:59:59.999");
  });
});
