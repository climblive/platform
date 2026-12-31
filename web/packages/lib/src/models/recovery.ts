import { z } from "@climblive/lib/utils";
import { identitySchema } from "./identity";

export const signedTokenSchema = z.object({
  token: z.string(),
  expiresAt: z.coerce.date(),
});

export const recoveryConfirmationSchema = z.object({
  completion: signedTokenSchema,
  competitorId: z.number(),
  competitorName: z.string(),
  competitionId: z.string(),
  competitionName: z.string(),
  identity: identitySchema,
});

export const competitorAssociationSchema = z.object({
  identityId: z.string(),
  email: z.string().optional(),
});

export const registrationConfirmationSchema = recoveryConfirmationSchema.omit({
  competitorId: true,
  competitorName: true,
});
