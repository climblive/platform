import {
  createMutation,
  createQuery,
  QueryClient,
  skipToken,
  useQueryClient,
  type QueryKey,
} from "@tanstack/svelte-query";
import { ApiClient } from "../Api";
import {
  type Competition,
  type CompetitionDuplicationRequest,
  type CompetitionPatch,
  type CompetitionTemplate,
} from "../models";

export const getCompetitionQueryOptions = (competitionId: string) => ({
  queryKey: ["competition", { id: competitionId }],
  queryFn: () => ApiClient.getInstance().getCompetition(competitionId),
});

export const getCompetitionQuery = (
  competitionId: string | (() => string),
  options?: Partial<Parameters<typeof createQuery<Competition>>[0]>,
) =>
  createQuery(() => ({
    ...options,
    ...getCompetitionQueryOptions(
      typeof competitionId === "function" ? competitionId() : competitionId,
    ),
  }));

export const getCompetitionsByIdentityQuery = (
  identityId: string | undefined,
) =>
  createQuery(() => ({
    queryKey: ["competitions", { identityId }],
    queryFn:
      identityId === undefined
        ? skipToken
        : async () =>
            ApiClient.getInstance().getCompetitionsByIdentity(identityId),
  }));

export const createCompetitionMutation = (organizerId: number) => {
  const client = useQueryClient();

  return createMutation(() => ({
    mutationFn: (template: CompetitionTemplate) =>
      ApiClient.getInstance().createCompetition(organizerId, template),
    onSuccess: (newCompetition) => {
      client.setQueryData<Competition>(
        ["competition", { id: newCompetition.id }],
        newCompetition,
      );
      client.invalidateQueries({ queryKey: ["competitions"] });
    },
  }));
};

export const patchCompetitionMutation = (competitionId: string) => {
  const client = useQueryClient();

  return createMutation(() => ({
    mutationFn: (patch: CompetitionPatch) =>
      ApiClient.getInstance().patchCompetition(competitionId, patch),
    onSuccess: (patchedCompetition) => {
      let queryKey: QueryKey = ["competitions"];

      client.setQueriesData<Competition[]>({ queryKey }, (oldCompetitions) => {
        if (oldCompetitions === undefined) {
          return undefined;
        }

        return oldCompetitions.map((competition) => {
          if (competition.id === patchedCompetition.id) {
            return patchedCompetition;
          }

          return competition;
        });
      });

      queryKey = ["competition", { id: competitionId }];

      client.setQueryData<Competition>(queryKey, patchedCompetition);
    },
  }));
};

export const duplicateCompetitionMutation = (competitionId: string) => {
  const client = useQueryClient();

  return createMutation(() => ({
    mutationFn: (request: CompetitionDuplicationRequest) =>
      ApiClient.getInstance().duplicateCompetition(competitionId, request),
    onSuccess: (duplicatedCompetition) => {
      client.setQueryData<Competition>(
        ["competition", { id: duplicatedCompetition.id }],
        duplicatedCompetition,
      );
      client.invalidateQueries({ queryKey: ["competitions"] });
    },
  }));
};

export const archiveCompetitionMutation = (competitionId: string) => {
  const client = useQueryClient();

  return createMutation(() => ({
    mutationFn: () => ApiClient.getInstance().archiveCompetition(competitionId),
    onSuccess: (archivedCompetition) => {
      let queryKey: QueryKey = ["competitions"];

      client.setQueriesData<Competition[]>(
        { queryKey, exact: false },
        (oldCompetitions) => {
          if (oldCompetitions === undefined) {
            return undefined;
          }

          return oldCompetitions.map((competition) => {
            if (competition.id === archivedCompetition.id) {
              return archivedCompetition;
            }

            return competition;
          });
        },
      );

      queryKey = ["competition", { id: competitionId }];

      client.setQueryData<Competition>(queryKey, archivedCompetition);
    },
  }));
};

export const restoreCompetitionMutation = (competitionId: string) => {
  const client = useQueryClient();

  return createMutation(() => ({
    mutationFn: () => ApiClient.getInstance().restoreCompetition(competitionId),
    onSuccess: (restoredCompetition) => {
      let queryKey: QueryKey = ["competitions"];

      client.setQueriesData<Competition[]>(
        { queryKey, exact: false },
        (oldCompetitions) => {
          if (oldCompetitions === undefined) {
            return undefined;
          }

          return oldCompetitions.map((competition) => {
            if (competition.id === restoredCompetition.id) {
              return restoredCompetition;
            }

            return competition;
          });
        },
      );

      queryKey = ["competition", { id: competitionId }];

      client.setQueryData<Competition>(queryKey, restoredCompetition);
    },
  }));
};

export const transferCompetitionMutation = (competitionId: string) => {
  const client = useQueryClient();

  return createMutation(() => ({
    mutationFn: (newOrganizerId: number) =>
      ApiClient.getInstance().transferCompetition(
        competitionId,
        newOrganizerId,
      ),
    onSuccess: (transferredCompetition) => {
      client.setQueryData<Competition>(
        ["competition", { id: competitionId }],
        transferredCompetition,
      );

      client.invalidateQueries({ queryKey: ["competitions"] });
    },
  }));
};

export const updateRulesInQueryCache = (
  queryClient: QueryClient,
  competitionId: string,
  updatedRules: Pick<
    Competition,
    | "qualifyingProblems"
    | "finalists"
    | "usePoints"
    | "pooledPoints"
    | "maxAttempts"
    | "pointDeduction"
  >,
) => {
  let queryKey: QueryKey = ["competitions"];

  queryClient.setQueriesData<Competition[]>(
    { queryKey, exact: false },
    (oldCompetitions) => {
      if (oldCompetitions === undefined) {
        return undefined;
      }

      return oldCompetitions.map((competition) => {
        if (competition.id === competitionId) {
          return { ...competition, ...updatedRules };
        }

        return competition;
      });
    },
  );

  queryKey = ["competition", { id: competitionId }];

  queryClient.setQueryData<Competition>(queryKey, (oldCompetition) => {
    if (!oldCompetition) {
      return undefined;
    }

    return { ...oldCompetition, ...updatedRules };
  });
};
