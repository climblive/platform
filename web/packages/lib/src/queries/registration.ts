import { MutationObserver, type QueryClient } from "@tanstack/svelte-query";
import { ApiClient } from "../Api";
import type { CompetitorRegistrationRequest } from "../models";
import { resolveCurrentIdentity } from "./sessions";

export const registrationActions = (client: QueryClient) => {
  const issue = new MutationObserver(client, {
    mutationFn: (id: string) => ApiClient.getInstance().issueRegistration(id),
    retry: false,
    gcTime: 0,
  });
  const exchange = new MutationObserver(client, {
    mutationFn: async (token: string) => {
      await resolveCurrentIdentity(client);
      return ApiClient.getInstance().exchangeRegistration(token);
    },
    retry: false,
    gcTime: 0,
  });
  const complete = new MutationObserver(client, {
    mutationFn: ({
      token,
      registration,
    }: {
      token: string;
      registration: CompetitorRegistrationRequest;
    }) => ApiClient.getInstance().completeRegistration(token, registration),
    onSuccess: async (competitor) => {
      client.setQueryData(["competitor", { id: competitor.id }], competitor);
      await client.invalidateQueries({ queryKey: ["my-scorecards"] });
    },
    retry: false,
    gcTime: 0,
  });
  return {
    issue: (id: string) => issue.mutate(id).finally(() => issue.reset()),
    exchange: (token: string) =>
      exchange.mutate(token).finally(() => exchange.reset()),
    complete: (token: string, registration: CompetitorRegistrationRequest) =>
      complete.mutate({ token, registration }).finally(() => complete.reset()),
  };
};
