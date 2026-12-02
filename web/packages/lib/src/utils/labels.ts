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

export const getNextLabel = (label: string, existingLabels: string[]) => {
  let next = label;

  do {
    const incremented = next.replace(/[0-9]+(?=[^0-9]*$)/, (digits) =>
      String(Number(digits) + 1).padStart(digits.length, "0"),
    );
    next = incremented === next ? next + "1" : incremented;

    if ([...next].length > 6) {
      return "";
    }
  } while (
    existingLabels.some(
      (existing) =>
        existing
          .replace(/ +$/, "")
          .localeCompare(next.replace(/ +$/, ""), undefined, {
            sensitivity: "base",
          }) === 0,
    )
  );

  return next;
};
