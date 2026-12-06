import { expect, test } from "vitest";
import { getNextLabel } from "./labels";

test.each([
  ["", "1"],
  ["A009", "A010"],
  ["1A-2", "1A-3"],
  ["Red", "Red1"],
  ["🧗", "🧗1"],
  ["1A", "2A"],
  ["Å", "Å1"],
  ["🧗12345", "🧗12346"],
  ["ABCDE9", ""],
  ["ABCDEF", ""],
  ["999998", "999999"],
  ["0".repeat(100_000) + "a0", ""],
])("suggests the next label after %s", (label, expected) => {
  expect(getNextLabel(label)).toBe(expected);
});
