import type { AxiosInstance, RawAxiosRequestHeaders } from "axios";
import axios from "axios";
import { z } from "zod/v4";
import {
  competitionSchema,
  scoreboardEntrySchema,
  scoreEngineDescriptorSchema,
  type CategoryPatch,
  type CategoryTemplate,
  type CompetitorPatch,
  type CompetitorRegistrationRequest,
  type CompetitionID,
  type CompetitionDuplicationRequest,
  type CompetitionPatch,
  type CompetitionTemplate,
  type OrganizerInviteID,
  type OrganizerPatch,
  type OrganizerTemplate,
  type ProblemPatch,
  type ProblemTemplate,
  type ScoreEngineInstanceID,
  type Tick,
} from "./models";
import { categorySchema } from "./models/category";
import { competitorSchema } from "./models/competitor";
import { serviceStatusSchema } from "./models/health";
import { organizerSchema } from "./models/organizer";
import { organizerInviteSchema } from "./models/organizerInvite";
import { pointValueSchema } from "./models/pointValue";
import { problemSchema } from "./models/problem";
import { raffleSchema, raffleWinnerSchema } from "./models/raffle";
import type { StartScoreEngineArguments } from "./models/rest";
import { tickSchema } from "./models/tick";
import { identityProfileSchema } from "./models/identityProfile";
import { ticketSchema } from "./models/ticket";
import { identitySchema } from "./models/identity";

interface ApiCredentialsProvider {
  getAuthHeaders(): RawAxiosRequestHeaders;
}

export class CompetitorCredentialsProvider implements ApiCredentialsProvider {
  private registrationCode: string;

  constructor(registrationCode: string) {
    this.registrationCode = registrationCode;
  }

  getAuthHeaders = (): RawAxiosRequestHeaders => {
    const headers: RawAxiosRequestHeaders = {};

    headers["Authorization"] = `Regcode ${this.registrationCode}`;

    return headers;
  };
}

export class ApiClient {
  private static instance: ApiClient;
  private axiosInstance: AxiosInstance;
  private credentialsProvider: ApiCredentialsProvider | undefined;

  private constructor() {
    this.axiosInstance = axios.create({
      baseURL: "/api",
      timeout: 10_000,
    });
  }

  public static getInstance(): ApiClient {
    if (!ApiClient.instance) {
      ApiClient.instance = new ApiClient();
    }

    return ApiClient.instance;
  }

  setCredentialsProvider = (credentialsProvider: ApiCredentialsProvider) => {
    this.credentialsProvider = credentialsProvider;
  };

  getCurrentIdentity = async () => {
    const result = await this.axiosInstance.get("/auth/identity");
    return identitySchema.parse(result.data);
  };

  signInCognito = async (token: string) => {
    await this.axiosInstance.post("/auth/cognito", undefined, {
      headers: { Authorization: `Bearer ${token}` },
    });
  };

  logout = async () => {
    await this.axiosInstance.post("/auth/logout");
  };

  getSelf = async () => {
    const endpoint = "/identities/self";

    const result = await this.axiosInstance.get(endpoint, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return identityProfileSchema.parse(result.data);
  };

  findCompetitor = async (registrationCode: string) => {
    const endpoint = `/codes/${registrationCode}/competitor`;

    const result = await this.axiosInstance.get(endpoint);

    return competitorSchema.parse(result.data);
  };

  getCompetitor = async (id: number) => {
    const endpoint = `/competitors/${id}`;

    const result = await this.axiosInstance.get(endpoint, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return competitorSchema.parse(result.data);
  };

  getPointValuesByCompetitor = async (id: number) => {
    const endpoint = `/competitors/${id}/points`;

    const result = await this.axiosInstance.get(endpoint, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return z.array(pointValueSchema).parse(result.data);
  };

  getCompetitorsByCompetition = async (competitionId: string) => {
    const endpoint = `/competitions/${competitionId}/competitors`;

    const result = await this.axiosInstance.get(endpoint, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return z.array(competitorSchema).parse(result.data);
  };

  registerCompetitor = async (
    id: number,
    request: CompetitorRegistrationRequest,
  ) => {
    const endpoint = `/competitors/${id}:register`;

    const result = await this.axiosInstance.post(endpoint, request, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return competitorSchema.parse(result.data);
  };

  patchCompetitor = async (id: number, patch: CompetitorPatch) => {
    const endpoint = `/competitors/${id}`;

    const result = await this.axiosInstance.patch(endpoint, patch, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return competitorSchema.parse(result.data);
  };

  scrubCompetitor = async (id: number) => {
    const endpoint = `/competitors/${id}/scrub`;

    const result = await this.axiosInstance.post(endpoint, null, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return competitorSchema.parse(result.data);
  };

  getCompetition = async (id: string) => {
    const endpoint = `/competitions/${id}`;

    const result = await this.axiosInstance.get(endpoint);

    return competitionSchema.parse(result.data);
  };

  getTicketByCode = async (code: string) => {
    const result = await this.axiosInstance.get(`/codes/${code}/ticket`);
    return ticketSchema.parse(result.data);
  };

  getTicketsByCompetition = async (competitionId: string) => {
    const result = await this.axiosInstance.get(
      `/competitions/${competitionId}/tickets`,
      {
        headers: this.credentialsProvider?.getAuthHeaders(),
      },
    );
    return z.array(ticketSchema).parse(result.data);
  };

  createTickets = async (competitionId: string, args: { number: number }) => {
    const result = await this.axiosInstance.post(
      `/competitions/${competitionId}/tickets`,
      args,
      {
        headers: this.credentialsProvider?.getAuthHeaders(),
      },
    );
    return z.array(ticketSchema).parse(result.data);
  };

  claimTicket = async (
    competitionId: string,
    code: string,
    request: CompetitorRegistrationRequest,
  ) => {
    const result = await this.axiosInstance.post(
      `/competitions/${competitionId}/tickets/${code}:claim`,
      request,
      {
        headers: this.credentialsProvider?.getAuthHeaders(),
      },
    );
    return competitorSchema.parse(result.data);
  };

  getCompetitionsByIdentity = async (identityId: string) => {
    const endpoint = `/identities/${identityId}/competitions`;

    const result = await this.axiosInstance.get(endpoint, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return z.array(competitionSchema).parse(result.data);
  };

  createCompetition = async (
    organizerId: number,
    template: CompetitionTemplate,
  ) => {
    const endpoint = `/organizers/${organizerId}/competitions`;

    const result = await this.axiosInstance.post(endpoint, template, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return competitionSchema.parse(result.data);
  };

  patchCompetition = async (id: string, patch: CompetitionPatch) => {
    const endpoint = `/competitions/${id}`;

    const result = await this.axiosInstance.patch(endpoint, patch, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return competitionSchema.parse(result.data);
  };

  duplicateCompetition = async (
    competitionId: string,
    request: CompetitionDuplicationRequest,
  ) => {
    const endpoint = `/competitions/${competitionId}:duplicate`;

    const result = await this.axiosInstance.post(endpoint, request, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return competitionSchema.parse(result.data);
  };

  archiveCompetition = async (competitionId: string) => {
    const endpoint = `/competitions/${competitionId}:archive`;

    const result = await this.axiosInstance.post(endpoint, undefined, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return competitionSchema.parse(result.data);
  };

  restoreCompetition = async (competitionId: string) => {
    const endpoint = `/competitions/${competitionId}:restore`;

    const result = await this.axiosInstance.post(endpoint, undefined, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return competitionSchema.parse(result.data);
  };

  transferCompetition = async (
    competitionId: string,
    newOrganizerId: number,
  ) => {
    const endpoint = `/competitions/${competitionId}:transfer`;

    const result = await this.axiosInstance.post(
      endpoint,
      { newOrganizerId },
      {
        headers: this.credentialsProvider?.getAuthHeaders(),
      },
    );

    return competitionSchema.parse(result.data);
  };

  getProblem = async (problemId: number) => {
    const endpoint = `/problems/${problemId}`;

    const result = await this.axiosInstance.get(endpoint, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return problemSchema.parse(result.data);
  };

  getProblemsByCompetition = async (competitionId: string) => {
    const endpoint = `/competitions/${competitionId}/problems`;

    const result = await this.axiosInstance.get(endpoint);

    return z.array(problemSchema).parse(result.data);
  };

  createProblem = async (competitionId: string, template: ProblemTemplate) => {
    const endpoint = `/competitions/${competitionId}/problems`;

    const result = await this.axiosInstance.post(endpoint, template, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return problemSchema.parse(result.data);
  };

  patchProblem = async (id: number, patch: ProblemPatch) => {
    const endpoint = `/problems/${id}`;

    const result = await this.axiosInstance.patch(endpoint, patch, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return problemSchema.parse(result.data);
  };

  deleteProblem = async (id: number) => {
    const endpoint = `/problems/${id}`;

    await this.axiosInstance.delete(endpoint, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });
  };

  getCategory = async (categoryId: number) => {
    const endpoint = `/categories/${categoryId}`;

    const result = await this.axiosInstance.get(endpoint, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return categorySchema.parse(result.data);
  };

  getCategories = async (competitionId: string) => {
    const endpoint = `/competitions/${competitionId}/categories`;

    const result = await this.axiosInstance.get(endpoint);

    return z.array(categorySchema).parse(result.data);
  };

  createCategory = async (
    competitionId: string,
    template: CategoryTemplate,
  ) => {
    const endpoint = `/competitions/${competitionId}/categories`;

    const result = await this.axiosInstance.post(endpoint, template, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return categorySchema.parse(result.data);
  };

  deleteCategory = async (id: number) => {
    const endpoint = `/categories/${id}`;

    await this.axiosInstance.delete(endpoint, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });
  };

  patchCategory = async (id: number, patch: CategoryPatch) => {
    const endpoint = `/categories/${id}`;

    const result = await this.axiosInstance.patch(endpoint, patch, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return categorySchema.parse(result.data);
  };

  getTicksByCompetitor = async (competitorId: number) => {
    const endpoint = `/competitors/${competitorId}/ticks`;

    const result = await this.axiosInstance.get(endpoint, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return z.array(tickSchema).parse(result.data);
  };

  getTicksByCompetition = async (competitionId: string) => {
    const endpoint = `/competitions/${competitionId}/ticks`;

    const result = await this.axiosInstance.get(endpoint, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return z.array(tickSchema).parse(result.data);
  };

  putTick = async (
    competitorId: number,
    tick: Omit<Tick, "id" | "timestamp">,
  ) => {
    const endpoint = `/competitors/${competitorId}/ticks`;

    const result = await this.axiosInstance.put(endpoint, tick, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return tickSchema.parse(result.data);
  };

  deleteTick = async (tickId: number) => {
    const endpoint = `/ticks/${tickId}`;

    await this.axiosInstance.delete(endpoint, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });
  };

  getScoreboard = async (competitionId: string) => {
    const endpoint = `/competitions/${competitionId}/scoreboard`;

    const result = await this.axiosInstance.get(endpoint);

    return z.array(scoreboardEntrySchema).parse(result.data);
  };

  getScoreEnginesByCompetition = async (competitionId: CompetitionID) => {
    const endpoint = `/competitions/${competitionId}/score-engines`;

    const result = await this.axiosInstance.get(endpoint, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return z.array(scoreEngineDescriptorSchema).parse(result.data);
  };

  getScoreEngines = async () => {
    const endpoint = "/score-engines";

    const result = await this.axiosInstance.get(endpoint, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return z.array(scoreEngineDescriptorSchema).parse(result.data);
  };

  startScoreEngine = async (
    competitionId: CompetitionID,
    args: StartScoreEngineArguments,
  ) => {
    const endpoint = `/competitions/${competitionId}:start-score-engine`;

    const result = await this.axiosInstance.post(endpoint, args, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return z.string().uuid().parse(result.data);
  };

  stopScoreEngine = async (instanceId: ScoreEngineInstanceID) => {
    const endpoint = `/score-engines/${instanceId}:stop`;

    await this.axiosInstance.post(endpoint, undefined, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });
  };

  getRaffle = async (raffleId: number) => {
    const endpoint = `/raffles/${raffleId}`;

    const result = await this.axiosInstance.get(endpoint, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return raffleSchema.parse(result.data);
  };

  getRaffles = async (competitionId: string) => {
    const endpoint = `/competitions/${competitionId}/raffles`;

    const result = await this.axiosInstance.get(endpoint, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return z.array(raffleSchema).parse(result.data);
  };

  createRaffle = async (competitionId: string) => {
    const endpoint = `/competitions/${competitionId}/raffles`;

    const result = await this.axiosInstance.post(endpoint, undefined, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return raffleSchema.parse(result.data);
  };

  deleteRaffle = async (raffleId: number) => {
    const endpoint = `/raffles/${raffleId}`;

    await this.axiosInstance.delete(endpoint, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });
  };

  drawRaffleWinner = async (raffleId: number) => {
    const endpoint = `/raffles/${raffleId}:draw-winner`;

    const result = await this.axiosInstance.post(endpoint, undefined, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return raffleWinnerSchema.parse(result.data);
  };

  getRaffleWinners = async (raffleId: number) => {
    const endpoint = `/raffles/${raffleId}/winners`;

    const result = await this.axiosInstance.get(endpoint, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return z.array(raffleWinnerSchema).parse(result.data);
  };

  createOrganizer = async (template: OrganizerTemplate) => {
    const endpoint = "/organizers";

    const result = await this.axiosInstance.post(endpoint, template, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return organizerSchema.parse(result.data);
  };

  getOrganizer = async (organizerId: number) => {
    const endpoint = `/organizers/${organizerId}`;

    const result = await this.axiosInstance.get(endpoint, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return organizerSchema.parse(result.data);
  };

  patchOrganizer = async (organizerId: number, patch: OrganizerPatch) => {
    const endpoint = `/organizers/${organizerId}`;

    const result = await this.axiosInstance.patch(endpoint, patch, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return organizerSchema.parse(result.data);
  };

  getOrganizerInvites = async (organizerId: number) => {
    const endpoint = `/organizers/${organizerId}/invites`;

    const result = await this.axiosInstance.get(endpoint, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return z.array(organizerInviteSchema).parse(result.data);
  };

  getOrganizerInvite = async (inviteId: OrganizerInviteID) => {
    const endpoint = `/invites/${inviteId}`;

    const result = await this.axiosInstance.get(endpoint, {});

    return organizerInviteSchema.parse(result.data);
  };

  deleteOrganizerInvite = async (inviteId: OrganizerInviteID) => {
    const endpoint = `/invites/${inviteId}`;

    await this.axiosInstance.delete(endpoint, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });
  };

  acceptOrganizerInvite = async (inviteId: OrganizerInviteID) => {
    const endpoint = `/invites/${inviteId}:accept`;

    await this.axiosInstance.post(endpoint, undefined, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });
  };

  createOrganizerInvite = async (organizerId: number) => {
    const endpoint = `/organizers/${organizerId}/invites`;

    const result = await this.axiosInstance.post(endpoint, undefined, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return organizerInviteSchema.parse(result.data);
  };

  getIdentityProfilesByOrganizer = async (organizerId: number) => {
    const endpoint = `/organizers/${organizerId}/identities`;

    const result = await this.axiosInstance.get(endpoint, {
      headers: this.credentialsProvider?.getAuthHeaders(),
    });

    return z.array(identityProfileSchema).parse(result.data);
  };

  downloadResults = async (competitionId: string) => {
    const endpoint = `/competitions/${competitionId}/results`;

    const result = await this.axiosInstance.get(endpoint, {
      headers: this.credentialsProvider?.getAuthHeaders(),
      responseType: "blob",
    });

    return result.data;
  };

  getHealth = async () => {
    const endpoint = "/health";

    const result = await this.axiosInstance.get(endpoint, {});

    return z.array(serviceStatusSchema).parse(result.data);
  };

  getVersion = async () => {
    const endpoint = "/version";

    const result = await this.axiosInstance.get(endpoint, {});

    return z.string().parse(result.data);
  };
}
