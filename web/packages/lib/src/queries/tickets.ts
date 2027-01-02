import {
  createMutation,
  createQuery,
  useQueryClient,
} from "@tanstack/svelte-query";
import { ApiClient } from "../Api";
import type { CompetitorRegistrationRequest, Ticket } from "../models";
import { ensureRegistrationSession } from "./sessions";

export const getTicketQueryOptions = (code: string) => ({
  queryKey: ["ticket", { code }],
  queryFn: () => ApiClient.getInstance().getTicketByCode(code),
  retry: false,
});

export const getTicketQuery = (code: string | (() => string)) =>
  createQuery(() => {
    const value = typeof code === "function" ? code() : code;
    return getTicketQueryOptions(value);
  });

export const getTicketsByCompetitionQuery = (competitionId: string) =>
  createQuery(() => ({
    queryKey: ["tickets", { competitionId }],
    queryFn: () =>
      ApiClient.getInstance().getTicketsByCompetition(competitionId),
  }));

export const createTicketsMutation = (competitionId: string) => {
  const client = useQueryClient();
  return createMutation(() => ({
    mutationFn: (args: { number: number }) =>
      ApiClient.getInstance().createTickets(competitionId, args),
    onSuccess: (tickets) => {
      client.setQueryData<Ticket[]>(["tickets", { competitionId }], (old) => [
        ...(old ?? []),
        ...tickets,
      ]);
    },
  }));
};

export const claimTicketMutation = (competitionId: string, code: string) => {
  const client = useQueryClient();
  return createMutation(() => ({
    mutationFn: async (request: CompetitorRegistrationRequest) => {
      await ensureRegistrationSession(client);
      return ApiClient.getInstance().claimTicket(competitionId, code, request);
    },
    onSuccess: async (competitor) => {
      client.setQueryData(["competitor", { id: competitor.id }], competitor);
      client.removeQueries({ queryKey: ["ticket", { code }] });
      await client.invalidateQueries({ queryKey: ["my-scorecards"] });
      await client.invalidateQueries({
        queryKey: ["tickets", { competitionId }],
      });
    },
  }));
};
