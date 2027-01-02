import {
  createQuery,
  MutationObserver,
  type QueryClient,
} from "@tanstack/svelte-query";
import { isAxiosError } from "axios";
import { ApiClient } from "../Api";

export const devicePairingQuery = () =>
  createQuery(() => ({
    queryKey: ["device-pairing"],
    queryFn: async () => {
      try {
        return await ApiClient.getInstance().getDevicePairing();
      } catch (error) {
        if (
          isAxiosError(error) &&
          [401, 403, 404].includes(error.response?.status ?? 0)
        ) {
          return null;
        }
        throw error;
      }
    },
    retry: false,
    staleTime: 0,
    gcTime: 0,
    refetchInterval: 3000,
  }));

export const registrationDevicesQuery = (id: string) =>
  createQuery(() => ({
    queryKey: ["registration-devices", { id }],
    queryFn: () => ApiClient.getInstance().getRegistrationDevices(id),
    staleTime: 0,
    refetchInterval: 10000,
  }));

export const deviceActions = (client: QueryClient) => {
  const stop = new MutationObserver(client, {
    mutationFn: () => ApiClient.getInstance().stopDevicePairing(),
    retry: false,
    gcTime: 0,
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: ["device-pairing"] });
    },
  });
  const start = new MutationObserver(client, {
    mutationFn: () => ApiClient.getInstance().startDevicePairing(),
    retry: false,
    gcTime: 0,
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: ["device-pairing"] });
    },
  });
  const approve = new MutationObserver(client, {
    mutationFn: ({
      id,
      code,
      name,
    }: {
      id: string;
      code: string;
      name: string;
    }) => ApiClient.getInstance().approveDevicePairing(id, code, name),
    retry: false,
    gcTime: 0,
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: ["registration-devices"] });
    },
  });
  const rename = new MutationObserver(client, {
    mutationFn: ({
      id,
      identityId,
      name,
    }: {
      id: string;
      identityId: string;
      name: string;
    }) =>
      ApiClient.getInstance().renameRegistrationDevice(id, identityId, name),
    retry: false,
    gcTime: 0,
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: ["registration-devices"] });
    },
  });
  const revoke = new MutationObserver(client, {
    mutationFn: ({ id, identityId }: { id: string; identityId: string }) =>
      ApiClient.getInstance().revokeRegistrationDevice(id, identityId),
    retry: false,
    gcTime: 0,
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: ["registration-devices"] });
    },
  });
  return {
    stop: () => stop.mutate().finally(() => stop.reset()),
    start: () => start.mutate().finally(() => start.reset()),
    approve: (id: string, code: string, name: string) =>
      approve.mutate({ id, code, name }).finally(() => approve.reset()),
    rename: (id: string, identityId: string, name: string) =>
      rename.mutate({ id, identityId, name }).finally(() => rename.reset()),
    revoke: (id: string, identityId: string) =>
      revoke.mutate({ id, identityId }).finally(() => revoke.reset()),
  };
};
