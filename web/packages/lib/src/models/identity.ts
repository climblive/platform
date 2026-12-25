import { z } from "@climblive/lib/utils";

export const identitySchema = z.object({
  id: z.uuid(),
  email: z.string().optional(),
  createdAt: z.coerce.date(),
});
