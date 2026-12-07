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

  const lastNumber = label.match(/[0-9]+/g)?.at(-1);
  let next = label + "1";

  if (lastNumber !== undefined) {
    const start = label.lastIndexOf(lastNumber);
    const nextNumber = String(Number(lastNumber) + 1).padStart(
      lastNumber.length,
      "0",
    );
    next =
      label.slice(0, start) +
      nextNumber +
      label.slice(start + lastNumber.length);
  }

  return [...next].length <= 6 ? next : "";
};
