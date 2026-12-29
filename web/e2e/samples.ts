import { sampleClock } from "./sample-clock";
import axios from "axios";
import { Agent } from "node:https";
import type {
  Category,
  Competition,
  Competitor,
  Organizer,
  Problem,
  SignedToken,
  Ticket,
} from "../packages/lib/src/models/generated";

export async function createSamples(
  baseURL: string,
  adminSecret: string,
  certificate: string,
) {
  const api = axios.create({
    baseURL: new URL("/api", baseURL).href,
    timeout: 30_000,
    httpsAgent: new Agent({ ca: certificate }),
    headers: { Origin: new URL(baseURL).origin },
  });
  const post = async <T>(endpoint: string, data: unknown): Promise<T> => {
    const response = await api.post<T>(endpoint, data);
    return response.data;
  };
  const participant = async (endpoint: string, data: unknown) => {
    const client = axios.create({
      baseURL: api.defaults.baseURL,
      httpsAgent: api.defaults.httpsAgent,
      headers: { Origin: new URL(baseURL).origin },
    });
    await client.get("/auth/identity", {
      validateStatus: (status) => status === 401,
    });
    const session = await client.post("/auth/anonymous");
    const cookie = session.headers["set-cookie"]
      ?.find((value: string) => value.startsWith("__Host-session="))
      ?.split(";")[0];
    if (!cookie) {
      throw new Error("Anonymous session was not established");
    }
    const response = await client.post<Competitor>(endpoint, data, {
      headers: { Cookie: cookie },
    });
    return {
      competitor: response.data,
      secret: cookie.slice("__Host-session=".length),
    };
  };

  api.defaults.headers.common.Cookie = `__Host-session=${adminSecret}`;
  await api.get("/identities/self");
  const organizer = await post<Organizer>("/organizers", {
    name: "Test Organizer",
  });
  const competitionDefaults = {
    location: "On the web",
    country: "AQ",
    qualifyingProblems: 0,
    finalists: 0,
    usePoints: false,
    pooledPoints: false,
    maxAttempts: 0,
    pointDeduction: 0,
    gracePeriod: 5 * 60 * 1_000_000_000,
    nameRetentionTime: 14 * 24 * 60 * 60 * 1_000_000_000,
  };
  const competition = await post<Competition>(
    `/organizers/${organizer.id}/competitions`,
    {
      ...competitionDefaults,
      name: "World Testing Championships",
      description: "The world's number one competition for testing",
      qualifyingProblems: 10,
      finalists: 7,
      usePoints: true,
      info: "<strong>Lorem ipsum</strong> dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat. Duis aute irure dolor in reprehenderit in voluptate velit esse cillum dolore eu fugiat nulla pariatur. Excepteur sint occaecat cupidatat non proident, sunt in culpa qui officia deserunt mollit anim id est laborum.",
    },
  );
  const categoryDefaults = {
    timeBegin: sampleClock.timeBegin,
    timeEnd: sampleClock.timeEnd,
  };
  const males = await post<Category>(
    `/competitions/${competition.id}/categories`,
    { ...categoryDefaults, name: "Males", description: "16 years and older" },
  );
  const females = await post<Category>(
    `/competitions/${competition.id}/categories`,
    { ...categoryDefaults, name: "Females", description: "16 years and older" },
  );
  const [albertTicket, dwight, michaelTicket, pam, andy] = await post<Ticket[]>(
    `/competitions/${competition.id}/tickets`,
    { number: 5 },
  );
  const albertSession = await participant(
    `/competitions/${competition.id}/tickets/${albertTicket.registrationCode}:claim`,
    {
      name: "Albert Einstein",
      categoryId: males.id,
      withdrawnFromFinals: false,
    },
  );
  const michaelSession = await participant(
    `/competitions/${competition.id}/tickets/${michaelTicket.registrationCode}:claim`,
    {
      name: "Michael Scott",
      categoryId: males.id,
      withdrawnFromFinals: false,
    },
  );

  const colors = ["#ef4444", "#f97316", "#84cc16", "#0ea5e9", "#8b5cf6"];
  const problems: Problem[] = [];
  for (const [index, color] of colors.entries()) {
    problems.push(
      await post<Problem>(`/competitions/${competition.id}/problems`, {
        label: String(index + 1),
        holdColorPrimary: color,
        zone1Enabled: true,
        zone2Enabled: true,
        pointsZone1: (index + 1) * 10,
        pointsZone2: (index + 1) * 20,
        pointsTop: (index + 1) * 100,
        flashBonus: index < 4 ? 10 : 0,
      }),
    );
  }
  await api.put(`/competitors/${albertSession.competitor.id}/ticks`, {
    problemId: problems[0].id,
    revision: 1,
    zone1: true,
    attemptsZone1: 999,
    zone2: true,
    attemptsZone2: 999,
    top: true,
    attemptsTop: 999,
  });

  const attemptsCompetition = await post<Competition>(
    `/organizers/${organizer.id}/competitions`,
    {
      ...competitionDefaults,
      name: "World Attempts Championships",
      description: "A competition scored by tops, zones and attempts",
    },
  );
  const open = await post<Category>(
    `/competitions/${attemptsCompetition.id}/categories`,
    { ...categoryDefaults, name: "Open" },
  );
  const [jimTicket] = await post<Ticket[]>(
    `/competitions/${attemptsCompetition.id}/tickets`,
    { number: 1 },
  );
  const jimSession = await participant(
    `/competitions/${attemptsCompetition.id}/tickets/${jimTicket.registrationCode}:claim`,
    {
      name: "Jim Halpert",
      categoryId: open.id,
      withdrawnFromFinals: false,
    },
  );
  await post(`/competitions/${attemptsCompetition.id}/problems`, {
    label: "1",
    holdColorPrimary: "#ef4444",
    zone1Enabled: true,
    zone2Enabled: true,
    pointsTop: 0,
  });

  for (const id of [competition.id, attemptsCompetition.id]) {
    await post(`/competitions/${id}:start-score-engine`, {
      terminatedBy: new Date(Date.now() + 60 * 60 * 1_000).toISOString(),
    });
  }

  return {
    competitionId: competition.id,
    approveDevice: (code: string, name: string) =>
      post(`/competitions/${competition.id}/devices`, { code, name }),
    revokeDevice: async (name: string) => {
      const { data } = await api.get<{ identityId: string; name: string }[]>(
        `/competitions/${competition.id}/devices`,
      );
      const device = data.find((device) => device.name === name);
      if (!device) {
        throw new Error("Test registration device not found");
      }
      await api.delete(
        `/competitions/${competition.id}/devices/${device.identityId}`,
      );
    },
    issueRegistration: () =>
      post<SignedToken>(
        `/competitions/${competition.id}/registration`,
        undefined,
      ),
    issueRecovery: (id: number) =>
      post<SignedToken>(`/competitors/${id}/recovery`, undefined),
    codes: {
      albert: albertTicket.registrationCode,
      dwight: dwight.registrationCode,
      michael: michaelTicket.registrationCode,
      pam: pam.registrationCode,
      andy: andy.registrationCode,
      jim: jimTicket.registrationCode,
    },
    scorecards: {
      albert: albertSession.competitor.id,
      michael: michaelSession.competitor.id,
      jim: jimSession.competitor.id,
      dwight: 0,
      andy: 0,
    },
    sessions: {
      albert: albertSession.secret,
      michael: michaelSession.secret,
      jim: jimSession.secret,
      dwight: "",
      andy: "",
    },
    categories: { males, females, open },
  };
}
