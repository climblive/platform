import { describe, expect, it } from "vitest";
import { scorecardSessionSchema } from "./types";

const session = {
  competitorId: 1,
  competitionId: "bf58a1a0-6c15-4fca-afb8-337e26cb637b",
  registrationCode: "ABCD1234",
  expiryTime: "2026-12-01T12:00:00Z",
};

describe("scorecard sessions", () => {
  it("accepts UUID competition IDs and retains numeric competitor IDs", () => {
    const parsed = scorecardSessionSchema.parse(session);
    expect(parsed.competitionId).toBe(session.competitionId);
    expect(parsed.competitorId).toBe(1);
  });

  it("rejects saved sessions containing legacy numeric competition IDs", () => {
    expect(
      scorecardSessionSchema.safeParse({ ...session, competitionId: 1 })
        .success,
    ).toBe(false);
  });
});
