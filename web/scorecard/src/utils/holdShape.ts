import type { HoldShape } from "@climblive/lib/components";

const shapes: HoldShape[] = [
  "crimp",
  "hold",
  "pinch",
  "pocket",
  "sloper",
  "volume",
];

export function getHoldShape(problemId: number): HoldShape {
  let seed = problemId | 0;
  seed = Math.imul(seed ^ (seed >>> 16), 0x45d9f3b);
  seed = Math.imul(seed ^ (seed >>> 16), 0x45d9f3b);
  seed = (seed ^ (seed >>> 16)) >>> 0;
  return shapes[seed % shapes.length];
}
