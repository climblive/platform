export const now = new Date("2026-06-13T12:15:00Z");
const timeBegin = "2026-06-13T11:00:00Z";
const timeEnd = "2026-06-13T14:00:00Z";
const competitionId = "a094e074-f50b-4b39-a96d-433a3a631483";

export const competition = {
  id: competitionId,
  ownership: { organizerId: 1 },
  name: "Summer Boulder Jam",
  location: "Summit Climbing Gym",
  country: "SE",
  qualifyingProblems: 0,
  usePoints: true,
  pooledPoints: false,
  maxAttempts: 0,
  pointDeduction: 0,
  finalists: 6,
  gracePeriod: 300,
  nameRetentionTime: 31536000,
  timeBegin,
  timeEnd,
  created: "2026-05-01T10:00:00Z",
  registeredCompetitors: 24,
};

export const categories = [
  { id: 1, competitionId, name: "Open", timeBegin, timeEnd },
];

const colors = [
  "#e84464",
  "#3b82f6",
  "#f4bb30",
  "#30b887",
  "#a56de2",
  "#f08735",
  "#353945",
  "#e966b2",
];

export const problems = Array.from({ length: 24 }, (_, index) => ({
  id: index + 1,
  competitionId,
  label: String(index + 1),
  holdColorPrimary: colors[index % colors.length],
  pointsTop: 100 + Math.floor(index / 4) * 50,
  flashBonus: 20,
  zone1Enabled: false,
  zone2Enabled: false,
}));

const names = [
  "Maya Lind",
  "Leo Berg",
  "Aisha Khan",
  "Noah Andersson",
  "Sofia Rossi",
  "Oliver Chen",
  "Ella Svensson",
  "Lucas Martin",
  "Amara Okafor",
  "Finn Nielsen",
  "Isla Campbell",
  "Hugo Laurent",
  "Freya Jensen",
  "Oscar Silva",
  "Zara Ahmed",
  "Elias Novak",
  "Lina Park",
  "Theo Eriksson",
  "Nora Costa",
  "Adam Wilson",
  "Ines Moreau",
  "Kai Tanaka",
  "Alma Dahl",
  "Sam Rivera",
];

export const competitors = names.map((name, index) => ({
  id: index + 1,
  competitionId,
  categoryId: 1,
  registrationCode: `DEMO${String(index + 1).padStart(4, "0")}`,
  name,
  entered: timeBegin,
  withdrawnFromFinals: false,
  disqualified: false,
}));

const topsPerProblem = [
  24, 24, 13, 2, 24, 17, 7, 24, 22, 11, 0, 24, 16, 5, 24, 20, 10, 0, 24, 14, 4,
  24, 19, 8,
];

export const ticks = competitors.flatMap((competitor, competitorIndex) =>
  problems.flatMap((problem, problemIndex) => {
    if (competitorIndex >= topsPerProblem[problemIndex]) {
      return [];
    }

    return [
      {
        id: competitor.id * 100 + problem.id,
        competitorId: competitor.id,
        timestamp: "2026-06-13T12:00:00Z",
        problemId: problem.id,
        revision: 1,
        zone1: false,
        attemptsZone1: 0,
        zone2: false,
        attemptsZone2: 0,
        top: true,
        attemptsTop: 1 + ((competitorIndex + problemIndex) % 3),
      },
    ];
  }),
);

const pointsForTick = (tick) => {
  const problem = problems.find(({ id }) => id === tick.problemId);
  return problem.pointsTop + (tick.attemptsTop === 1 ? problem.flashBonus : 0);
};

const ranked = competitors
  .map((competitor) => ({
    competitor,
    points: ticks
      .filter(({ competitorId }) => competitorId === competitor.id)
      .reduce((sum, tick) => sum + pointsForTick(tick), 0),
  }))
  .sort((a, b) => b.points - a.points);

ranked.forEach(({ competitor, points }, index) => {
  competitor.result = {
    competitorId: competitor.id,
    score: `${points}p`,
    placement: ranked.findIndex((entry) => entry.points === points) + 1,
    rankOrder: index,
    finalist: index < competition.finalists,
    timestamp: now.toISOString(),
  };
});

export const scorecardCompetitor = competitors[2];
export const scorecardTicks = ticks.filter(
  ({ competitorId }) => competitorId === scorecardCompetitor.id,
);

export const pointValues = problems.map((problem) => {
  const tick = scorecardTicks.find(({ problemId }) => problemId === problem.id);
  return {
    competitorId: scorecardCompetitor.id,
    problemId: problem.id,
    current: tick ? pointsForTick(tick) : 0,
    zone1: 0,
    zone2: 0,
    top: problem.pointsTop,
    flashBonus: problem.flashBonus,
  };
});

export const scoreboard = ranked.map(({ competitor }) => ({
  competitorId: competitor.id,
  categoryId: competitor.categoryId,
  name: competitor.name,
  withdrawnFromFinals: false,
  disqualified: false,
  result: competitor.result,
}));
