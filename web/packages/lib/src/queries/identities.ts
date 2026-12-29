import { createQuery } from "@tanstack/svelte-query";
import { ApiClient } from "../Api";
import type { IdentityProfile } from "../models";

export const getSelfQuery = () =>
  createQuery(() => ({
    queryKey: ["self"],
    queryFn: async () => ApiClient.getInstance().getSelf(),
  }));

export const getIdentityProfilesByOrganizerQuery = (
  organizerId: number,
  options?: Partial<Parameters<typeof createQuery<IdentityProfile[]>>[0]>,
) =>
  createQuery(() => ({
    ...options,
    queryKey: ["identities", { organizerId }],
    queryFn: async () =>
      ApiClient.getInstance().getIdentityProfilesByOrganizer(organizerId),
  }));
