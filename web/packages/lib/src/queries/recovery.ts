import {
  createQuery,
  MutationObserver,
  type QueryClient,
} from "@tanstack/svelte-query";
import { ApiClient } from "../Api";
import { resolveCurrentIdentity } from "./sessions";

export const competitorAssociationsQuery = (id: number) =>
  createQuery(() => ({
    queryKey: ["competitor-associations", { id }],
    queryFn: () => ApiClient.getInstance().getCompetitorAssociations(id),
    staleTime: 0,
  }));

export const recoveryActions = (client: QueryClient) => {
  const issue = new MutationObserver(client, {
    mutationFn: (id: number) => ApiClient.getInstance().issueRecovery(id),
    retry: false,
    gcTime: 0,
  });
  const exchange = new MutationObserver(client, {
    mutationFn: async (token: string) => {
      await resolveCurrentIdentity(client);
      return ApiClient.getInstance().exchangeGrant(token);
    },
    onSuccess: (confirmation) => {
      client.setQueryData(["identity"], confirmation.identity);
    },
    retry: false,
    gcTime: 0,
  });
  const complete = new MutationObserver(client, {
    mutationFn: (token: string) =>
      ApiClient.getInstance().completeRecovery(token),
    onSuccess: async (competitor) => {
      client.setQueryData(["competitor", { id: competitor.id }], competitor);
      await client.invalidateQueries({ queryKey: ["my-scorecards"] });
    },
    retry: false,
    gcTime: 0,
  });
  const revoke = new MutationObserver(client, {
    mutationFn: ({ id, identityId }: { id: number; identityId: string }) =>
      ApiClient.getInstance().revokeCompetitorAssociation(id, identityId),
    onSuccess: async (_, { id }) => {
      await client.invalidateQueries({
        queryKey: ["competitor-associations", { id }],
      });
    },
    retry: false,
    gcTime: 0,
  });
  return {
    issue: (id: number) => issue.mutate(id).finally(() => issue.reset()),
    exchange: (token: string) =>
      exchange.mutate(token).finally(() => exchange.reset()),
    complete: (token: string) =>
      complete.mutate(token).finally(() => complete.reset()),
    revoke: (id: number, identityId: string) =>
      revoke.mutate({ id, identityId }).finally(() => revoke.reset()),
  };
};
