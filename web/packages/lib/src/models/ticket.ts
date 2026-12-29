import { z } from "@climblive/lib/utils";
import type { Ticket } from "./generated";

export const ticketSchema: z.ZodType<Ticket> = z.object({
  id: z.uuid(),
  number: z.number(),
  competitionId: z.uuid(),
  registrationCode: z.string(),
  competitorId: z.number().optional(),
  createdAt: z.coerce.date(),
  claimedAt: z.coerce.date().optional(),
});
