import { z } from "@climblive/lib/utils";
import type { IdentityProfile } from "./generated";
import { organizerSchema } from "./organizer";

export const identityProfileSchema: z.ZodType<IdentityProfile> = z.object({
  id: z.uuid(),
  username: z.string(),
  email: z.string().optional(),
  admin: z.boolean(),
  organizers: z.array(organizerSchema),
});
