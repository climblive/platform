import { z } from "@climblive/lib/utils";
import type { Problem } from "./generated";

export const problemLabelSchema = z
  .string()
  .min(1)
  .refine((label) => [...label].length <= 6, {
    message: "Label must contain at most 6 characters.",
  });

export const problemValueSchema = z.object({
  pointsZone1: z.number().optional(),
  pointsZone2: z.number().optional(),
  pointsTop: z.number(),
  flashBonus: z.number().optional(),
});

export const problemSchema: z.ZodType<Problem> = problemValueSchema.extend({
  id: z.number(),
  competitionId: z.number(),
  label: problemLabelSchema,
  holdColorPrimary: z.string(),
  holdColorSecondary: z.string().optional(),
  name: z.string().optional(),
  description: z.string().optional(),
  zone1Enabled: z.boolean(),
  zone2Enabled: z.boolean(),
});
