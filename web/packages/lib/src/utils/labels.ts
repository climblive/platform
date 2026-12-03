export const compareLabels = (l1: string, l2: string) => {
  return l1.localeCompare(l2, undefined, {
    numeric: true,
    sensitivity: "base",
  });
};

export const renderLabel = (label: string) => {
  if (label.match(/^[0-9]+$/)) {
    return "#" + label;
  }

  return label;
};

const trimTrailingSpaces = (label: string) => {
  let end = label.length;

  while (end > 0 && label[end - 1] === " ") {
    end--;
  }

  return label.slice(0, end);
};

export const getNextLabel = (label: string, existingLabels: string[]) => {
  if (label.length > 12 || [...label].length > 6) {
    return "";
  }

  let next = label;

  do {
    const parts = next.split(/([0-9]+)/);
    const digits = parts.at(-2);

    if (digits === undefined) {
      next += "1";
    } else {
      parts[parts.length - 2] = String(Number(digits) + 1).padStart(
        digits.length,
        "0",
      );
      next = parts.join("");
    }

    if ([...next].length > 6) {
      return "";
    }
  } while (
    existingLabels.some(
      (existing) =>
        trimTrailingSpaces(existing).localeCompare(
          trimTrailingSpaces(next),
          undefined,
          {
            sensitivity: "base",
          },
        ) === 0,
    )
  );

  return next;
};
