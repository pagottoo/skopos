import { describe, expect, it } from "vitest";
import { formatBytes, formatPercent, formatUptime, formatUsage } from "./format";

describe("formatBytes", () => {
  it("uses GiB with one decimal from 1 GiB up", () => {
    expect(formatBytes(3 * 2 ** 30)).toBe("3.0 GiB");
    expect(formatBytes(1.5 * 2 ** 30)).toBe("1.5 GiB");
  });
  it("uses whole MiB below 1 GiB", () => {
    expect(formatBytes(100 * 2 ** 20)).toBe("100 MiB");
    expect(formatBytes(0)).toBe("0 MiB");
  });
});

describe("formatUsage", () => {
  it("joins used and total, each in its own unit", () => {
    expect(formatUsage(3 * 2 ** 30, 8 * 2 ** 30)).toBe("3.0 GiB / 8.0 GiB");
    expect(formatUsage(12 * 2 ** 20, 2 ** 30)).toBe("12 MiB / 1.0 GiB");
  });
});

describe("formatPercent", () => {
  it("rounds a 0-1 ratio to a whole percentage", () => {
    expect(formatPercent(0.21)).toBe("21%");
    expect(formatPercent(0.625)).toBe("63%");
    expect(formatPercent(0)).toBe("0%");
  });
});

describe("formatUptime", () => {
  it("shows days and hours from one day up", () => {
    expect(formatUptime(1_209_600)).toBe("14d 0h");
    expect(formatUptime(90_000)).toBe("1d 1h");
  });
  it("shows hours and minutes below one day", () => {
    expect(formatUptime(3_660)).toBe("1h 1m");
  });
  it("shows minutes below one hour", () => {
    expect(formatUptime(125)).toBe("2m");
    expect(formatUptime(0)).toBe("0m");
  });
});
