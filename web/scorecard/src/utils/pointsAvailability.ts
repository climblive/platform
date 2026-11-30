import { formatDistanceStrict, subMinutes } from "date-fns";

export const pointsAvailability = (startTime: Date | undefined, now: Date) => {
  if (startTime === undefined) {
    return "Not available yet";
  }

  const availableAt = subMinutes(startTime, 5);

  if (availableAt <= now) {
    return "Available soon";
  }

  return `Available ${formatDistanceStrict(availableAt, now, {
    addSuffix: true,
    roundingMethod: "ceil",
  })}`;
};
