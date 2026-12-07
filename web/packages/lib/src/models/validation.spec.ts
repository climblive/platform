import { describe, expect, test } from "vitest";
import { problemLabelSchema } from "./problem";
import {
  categoryTimestampSchema,
  longTextSchema,
  nameRetentionTimeSchema,
  shortTextSchema,
} from "./validation";

describe("text limits", () => {
  test.each([32, 45, 64, 255, 1024])(
    "counts Unicode characters for a limit of %i",
    (limit) => {
      expect(shortTextSchema(limit).safeParse("🧗".repeat(limit)).success).toBe(
        true,
      );
      expect(
        shortTextSchema(limit).safeParse("🧗".repeat(limit + 1)).success,
      ).toBe(false);
    },
  );

  test("trims before checking length and required values", () => {
    expect(shortTextSchema(3).parse(" abc ")).toBe("abc");
    expect(shortTextSchema(3).min(1).safeParse("   ").success).toBe(false);
  });

  test("measures TEXT capacity in UTF-8 bytes", () => {
    expect(longTextSchema.safeParse("a".repeat(65_535)).success).toBe(true);
    expect(longTextSchema.safeParse("a".repeat(65_536)).success).toBe(false);
    expect(longTextSchema.safeParse("🧗".repeat(16_383) + "abc").success).toBe(
      true,
    );
    expect(longTextSchema.safeParse("🧗".repeat(16_384)).success).toBe(false);
  });

  test("accepts six Unicode label characters, not seven", () => {
    expect(problemLabelSchema.safeParse("🧗".repeat(6)).success).toBe(true);
    expect(problemLabelSchema.safeParse("🧗".repeat(7)).success).toBe(false);
    expect(problemLabelSchema.safeParse("").success).toBe(false);
  });
});

test("category dates stay in the SQL timestamp range with room for retention", () => {
  const lastEnd = (2_147_483_647 - 90 * 24 * 60 * 60) * 1_000;
  expect(categoryTimestampSchema.safeParse(new Date(1_000)).success).toBe(true);
  expect(categoryTimestampSchema.safeParse(new Date(0)).success).toBe(false);
  expect(categoryTimestampSchema.safeParse(new Date(lastEnd)).success).toBe(
    true,
  );
  expect(categoryTimestampSchema.safeParse(new Date(lastEnd + 1)).success).toBe(
    false,
  );
  expect(categoryTimestampSchema.safeParse("9999-01-01").success).toBe(false);
  expect(categoryTimestampSchema.safeParse("").success).toBe(false);
});

test("retention durations must be whole minutes within 14 to 90 days", () => {
  const minute = 60 * 1_000_000_000;
  const day = 24 * 60 * minute;
  expect(nameRetentionTimeSchema.safeParse(14 * day).success).toBe(true);
  expect(nameRetentionTimeSchema.safeParse(90 * day).success).toBe(true);
  expect(nameRetentionTimeSchema.safeParse(14 * day + minute).success).toBe(
    true,
  );
  expect(
    nameRetentionTimeSchema.safeParse(14 * day + 30_000_000_000).success,
  ).toBe(false);
  expect(nameRetentionTimeSchema.safeParse(14 * day - minute).success).toBe(
    false,
  );
  expect(nameRetentionTimeSchema.safeParse(90 * day + minute).success).toBe(
    false,
  );
});
