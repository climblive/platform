import { MutationObserver, type QueryClient } from "@tanstack/svelte-query";
import { ApiClient } from "../Api";
import { isAxiosError } from "axios";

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

export const myScorecardsQueryOptions = () => ({
  queryKey: ["my-scorecards"],
  queryFn: () => ApiClient.getInstance().getMyScorecards(),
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
