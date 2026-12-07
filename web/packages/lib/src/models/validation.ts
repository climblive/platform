import { z } from "@climblive/lib/utils";

export const maxTextBytes = 65_535;

export const shortTextSchema = (maxCharacters: number) =>
  z
    .string()
    .trim()
    .refine((value) => Array.from(value).length <= maxCharacters, {
      message: `Must contain at most ${maxCharacters} characters`,
    });

export const longTextSchema = z
  .string()
  .trim()
  .refine((value) => new TextEncoder().encode(value).length <= maxTextBytes, {
    message: `Must contain at most ${maxTextBytes} UTF-8 bytes`,
  });

export const categoryTimestampSchema = z.coerce
  .date()
  .min(new Date(1_000))
  .max(new Date((2_147_483_647 - 90 * 24 * 60 * 60) * 1_000));

const nanosecondsInMinute = 60 * 1_000_000_000;
const nanosecondsInDay = 24 * 60 * nanosecondsInMinute;

export const nameRetentionTimeSchema = z.coerce
  .number()
  .int()
  .min(14 * nanosecondsInDay)
  .max(90 * nanosecondsInDay)
  .refine((value) => value % nanosecondsInMinute === 0, {
    message: "Must be a whole number of minutes",
  });
