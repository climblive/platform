import { describe, expect, it } from "vitest";
import { z } from "@climblive/lib/utils";
import { categorySchema } from "./category";
import { competitionSchema } from "./competition";
import { competitorSchema } from "./competitor";
import { rulesUpdatedEventSchema } from "./event";
import { problemSchema } from "./problem";
import { raffleSchema } from "./raffle";
import { scoreEngineDescriptorSchema } from "./scoreEngine";

const competitionId = "bf58a1a0-6c15-4fca-afb8-337e26cb637b";

const rules = {
  qualifyingProblems: 10,
  finalists: 7,
  usePoints: true,
  pooledPoints: false,
  maxAttempts: 0,
  pointDeduction: 0,
};

const cases: {
  name: string;
  schema: z.ZodType;
  data: Record<string, unknown>;
  field: string;
}[] = [
  {
    name: "competition",
    schema: competitionSchema,
    data: {
      ...rules,
      id: competitionId,
      duplicatedFrom: competitionId,
      ownership: { organizerId: 1 },
      country: "SE",
      name: "Competition",
      gracePeriod: 300,
      nameRetentionTime: 20160,
      created: "2026-01-01T00:00:00Z",
      registeredCompetitors: 0,
    },
    field: "id",
  },
  {
    name: "category",
    schema: categorySchema,
    data: {
      id: 1,
      competitionId,
      name: "Open",
      timeBegin: "2026-01-01T00:00:00Z",
      timeEnd: "2026-01-01T01:00:00Z",
    },
    field: "competitionId",
  },
  {
    name: "competitor",
    schema: competitorSchema,
    data: {
      id: 1,
      competitionId,
      registrationCode: "ABCD1234",
      withdrawnFromFinals: false,
      disqualified: false,
    },
    field: "competitionId",
  },
  {
    name: "problem",
    schema: problemSchema,
    data: {
      id: 1,
      competitionId,
      label: "1",
      holdColorPrimary: "#ffffff",
      zone1Enabled: false,
      zone2Enabled: false,
      pointsTop: 100,
    },
    field: "competitionId",
  },
  {
    name: "raffle",
    schema: raffleSchema,
    data: { id: 1, competitionId },
    field: "competitionId",
  },
  {
    name: "rules event",
    schema: rulesUpdatedEventSchema,
    data: { ...rules, competitionId },
    field: "competitionId",
  },
  {
    name: "score engine",
    schema: scoreEngineDescriptorSchema,
    data: { competitionId, instanceId: competitionId },
    field: "competitionId",
  },
];

describe("competition UUIDs", () => {
  it("rejects numeric duplication provenance", () => {
    const data = cases[0].data;
    expect(
      competitionSchema.safeParse({ ...data, duplicatedFrom: 1 }).success,
    ).toBe(false);
    expect(
      competitionSchema.safeParse({ ...data, duplicatedFrom: "1" }).success,
    ).toBe(false);
  });
  for (const { name, schema, data, field } of cases) {
    it(`${name} accepts UUIDs and rejects numeric IDs`, () => {
      expect(schema.safeParse(data).success).toBe(true);
      for (const invalid of [1, "1", "invalid"]) {
        expect(schema.safeParse({ ...data, [field]: invalid }).success).toBe(
          false,
        );
      }
    });
  }
});
