import { describe, expect, it } from "vitest";
import { formatDuration, shortRevision, timeAgo, timeLeft } from "./time";

const t = Date.parse("2026-12-19T10:00:00Z");

describe("formatDuration", () => {
  it("rounds down to minutes, hours and days", () => {
    expect(formatDuration(30_000)).toBe("under a minute");
    expect(formatDuration(45 * 60_000)).toBe("45m");
    expect(formatDuration(2 * 3_600_000)).toBe("2h");
    expect(formatDuration(2 * 3_600_000 + 5 * 60_000)).toBe("2h 5m");
    expect(formatDuration(26 * 3_600_000)).toBe("1d 2h");
    expect(formatDuration(48 * 3_600_000)).toBe("2d");
  });
});

describe("timeLeft", () => {
  it("reports the share of the lifetime left", () => {
    const r = timeLeft("2026-12-19T08:00:00Z", "2026-12-19T12:00:00Z", t);
    expect(r.fraction).toBeCloseTo(0.5);
    expect(r.label).toBe("2h left");
    expect(r.urgency).toBe("plenty");
  });
  it("flags the last hour", () => {
    expect(timeLeft("2026-12-19T08:00:00Z", "2026-12-19T10:30:00Z", t).urgency).toBe("soon");
  });
  it("handles previews past their expiry", () => {
    const r = timeLeft("2026-12-19T08:00:00Z", "2026-12-19T09:00:00Z", t);
    expect(r).toEqual({ fraction: 0, label: "Expired, removal pending", urgency: "expired" });
  });
  it("never goes above 1 when the clock is behind", () => {
    expect(timeLeft("2026-12-19T11:00:00Z", "2026-12-19T12:00:00Z", t).fraction).toBe(1);
  });
});

describe("timeAgo and shortRevision", () => {
  it("formats", () => {
    expect(timeAgo("2026-12-19T09:59:30Z", t)).toBe("just now");
    expect(timeAgo("2026-12-19T07:00:00Z", t)).toBe("3h ago");
    expect(shortRevision("9f3c2a1b7d4e5f60718293a4b5c6d7e8f9a0b1c2")).toBe("9f3c2a1");
    expect(shortRevision("main")).toBe("main");
  });
});
