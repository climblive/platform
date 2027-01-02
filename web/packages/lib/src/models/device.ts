import { z } from "@climblive/lib/utils";

export const registrationDeviceSchema = z.object({
  identityId: z.uuid(),
  competitionId: z.uuid(),
  competitionName: z.string(),
  name: z.string(),
  createdAt: z.coerce.date(),
  expiresAt: z.coerce.date(),
  revokedAt: z.coerce.date().optional(),
  active: z.boolean(),
});

export const pairingCodeSchema = z.object({
  code: z.string(),
  expiresAt: z.coerce.date(),
});

export const pairingStatusSchema = z.object({
  expiresAt: z.coerce.date(),
  device: registrationDeviceSchema.optional(),
});
