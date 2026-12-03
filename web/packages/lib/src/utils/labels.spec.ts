import { expect, test } from "vitest";
import { problemLabelSchema } from "../models/problem";
import { getNextLabel } from "./labels";

test.each<[string, string[], string]>([
  ["", [], "1"],
  ["A009", [], "A010"],
  ["1A-2", [], "1A-3"],
  ["Red", [], "Red1"],
  ["🧗", [], "🧗1"],
  ["1A", ["2A", "3a"], "4A"],
  ["Å", ["a1 "], "Å2"],
  ["🧗12345", [], "🧗12346"],
  ["ABCDE9", [], ""],
  ["ABCDEF", [], ""],
  ["999998", ["999999"], ""],
  ["0".repeat(100_000) + "a0", [], ""],
  ["Red", [" ".repeat(100_000) + "x"], "Red1"],
])("suggests the next label after %s", (label, existing, expected) => {
  expect(getNextLabel(label, existing)).toBe(expected);
});

test.each([
  ["Slab", true],
  ["!@#$%^", true],
  ["🧗".repeat(6), true],
  ["", false],
  ["1234567", false],
  ["🧗".repeat(7), false],
])("validates label %s", (label, valid) => {
  expect(problemLabelSchema.safeParse(label).success).toBe(valid);
});
