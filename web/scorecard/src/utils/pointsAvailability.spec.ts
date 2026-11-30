import { SyncedTime } from "@climblive/lib/utils";
import { describe, expect, it, vi } from "vitest";
import { pointsAvailability } from "./pointsAvailability";

describe(pointsAvailability.name, () => {
  const startTime = new Date("2026-12-01T12:00:00Z");

  it.each([
    ["2026-12-01T10:55:00Z", "Available in 1 hour"],
    ["2026-12-01T11:50:00Z", "Available in 5 minutes"],
    ["2026-12-01T11:54:58Z", "Available in 2 seconds"],
    ["2026-12-01T11:54:59Z", "Available in 1 second"],
    ["2026-12-01T11:54:59.999Z", "Available in 1 second"],
    ["2026-12-01T11:55:00Z", "Available soon"],
    ["2026-12-01T12:00:00Z", "Available soon"],
  ])("at %s displays %s", (now, expected) => {
    expect(pointsAvailability(startTime, new Date(now))).toBe(expected);
  });

  it("handles competitions without a scheduled start", () => {
    expect(pointsAvailability(undefined, startTime)).toBe("Not available yet");
  });

  it("updates each second until the expected auto-start time", () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date("2026-12-01T11:54:58Z"));
    const time = new SyncedTime(1_000);

    try {
      time.start();
      expect(pointsAvailability(startTime, time.current)).toBe(
        "Available in 2 seconds",
      );

      vi.advanceTimersByTime(1_001);
      expect(pointsAvailability(startTime, time.current)).toBe(
        "Available in 1 second",
      );

      vi.advanceTimersByTime(1_000);
      expect(pointsAvailability(startTime, time.current)).toBe(
        "Available soon",
      );
    } finally {
      time.stop();
      vi.useRealTimers();
    }
  });
});
