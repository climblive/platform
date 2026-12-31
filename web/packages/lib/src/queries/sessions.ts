import { MutationObserver, type QueryClient } from "@tanstack/svelte-query";
import { ApiClient } from "../Api";
import { isAxiosError } from "axios";
import { getCompetitionQueryOptions } from "./competitions";

export const resolveCurrentIdentity = async (client: QueryClient) => {
  try {
    return await client.fetchQuery(currentIdentityQueryOptions());
  } catch (error) {
    if (isAxiosError(error) && error.response?.status === 401) {
      return undefined;
    }
    throw error;
  }
};

export const myScorecardsQueryOptions = (client: QueryClient) => ({
  queryKey: ["my-scorecards"],
  queryFn: async () => {
    const scorecards = await ApiClient.getInstance().getMyScorecards();
    const competitions = await Promise.allSettled(
      [...new Set(scorecards.map(({ competitionId }) => competitionId))].map(
        (id) => client.fetchQuery(getCompetitionQueryOptions(id)),
      ),
    );
    const dates = new Map(
      competitions.flatMap((result) =>
        result.status === "fulfilled"
          ? [
              [
                result.value.id,
                (result.value.timeBegin ?? result.value.created).getTime(),
              ] as const,
            ]
          : [],
      ),
    );
    return [...scorecards].sort(
      (a, b) =>
        (dates.get(b.competitionId) ?? b.entered?.getTime() ?? 0) -
          (dates.get(a.competitionId) ?? a.entered?.getTime() ?? 0) ||
        b.id - a.id,
    );
  },
  staleTime: 0,
  retry: false,
});

export const ensureRegistrationSession = async (client: QueryClient) => {
  const identity = await resolveCurrentIdentity(client);
  if (identity) {
    return identity;
  }
  return sessionActions(client).anonymous();
};

export const currentIdentityQueryOptions = () => ({
  queryKey: ["identity"],
  queryFn: () => ApiClient.getInstance().getCurrentIdentity(),
  retry: false,
  staleTime: 0,
  gcTime: 0,
});

export const sessionActions = (client: QueryClient) => {
  const requestCode = new MutationObserver(client, {
    mutationFn: (email: string) =>
      ApiClient.getInstance().requestEmailCode(email),
    retry: false,
    gcTime: 0,
  });
  const verifyCode = new MutationObserver(client, {
    mutationFn: (input: { email: string; id: string; code: string }) =>
      ApiClient.getInstance().verifyEmailCode(input),
    retry: false,
    gcTime: 0,
  });
  const logout = new MutationObserver(client, {
    mutationFn: () => ApiClient.getInstance().logout(),
    retry: false,
    gcTime: 0,
  });
  const anonymous = new MutationObserver(client, {
    mutationFn: () => ApiClient.getInstance().establishAnonymousSession(),
    retry: false,
    gcTime: 0,
  });
  return {
    anonymous: () => anonymous.mutate().finally(() => anonymous.reset()),
    requestCode: (email: string) =>
      requestCode.mutate(email).finally(() => requestCode.reset()),
    verifyCode: (input: { email: string; id: string; code: string }) =>
      verifyCode.mutate(input).finally(() => verifyCode.reset()),
    logout: () => logout.mutate().finally(() => logout.reset()),
  };
};
