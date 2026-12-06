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

export const getNextLabel = (label: string) => {
  if (label.length > 12) {
    return "";
  }

  const parts = label.split(/([0-9]+)/);
  const digits = parts.at(-2);
  let next = label + "1";

  if (digits !== undefined) {
    parts[parts.length - 2] = String(Number(digits) + 1).padStart(
      digits.length,
      "0",
    );
    next = parts.join("");
  }

  return [...next].length <= 6 ? next : "";
};
