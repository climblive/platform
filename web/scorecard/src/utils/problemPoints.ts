import type { PointValue, Problem } from "@climblive/lib/models";

export type ProblemPoints = Pick<
  PointValue,
  "zone1" | "zone2" | "top" | "flashBonus"
>;

export const getProblemPoints = (
  problem: Problem,
  pointValue?: PointValue,
): ProblemPoints =>
  pointValue ?? {
    zone1: problem.pointsZone1 ?? 0,
    zone2: problem.pointsZone2 ?? 0,
    top: problem.pointsTop,
    flashBonus: problem.flashBonus ?? 0,
  };
