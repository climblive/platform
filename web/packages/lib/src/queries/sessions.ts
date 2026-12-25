import { MutationObserver, type QueryClient } from "@tanstack/svelte-query";
import { ApiClient } from "../Api";

export const currentIdentityQueryOptions = () => ({
  queryKey: ["identity"],
  queryFn: () => ApiClient.getInstance().getCurrentIdentity(),
  retry: false,
  staleTime: 0,
  gcTime: 0,
});

export const sessionActions = (client: QueryClient) => {
  const signIn = new MutationObserver(client, {
    mutationFn: (token: string) => ApiClient.getInstance().signInCognito(token),
    retry: false,
    gcTime: 0,
  });
  const logout = new MutationObserver(client, {
    mutationFn: () => ApiClient.getInstance().logout(),
    retry: false,
    gcTime: 0,
  });
  return {
    signIn: (token: string) =>
      signIn.mutate(token).finally(() => signIn.reset()),
    logout: () => logout.mutate().finally(() => logout.reset()),
  };
};
