const now = Math.floor(Date.now() / 1000) * 1000;

export const sampleClock = {
  timeBegin: new Date(now - 60 * 60 * 1000).toISOString(),
  timeEnd: new Date(now + 24 * 60 * 60 * 1000).toISOString(),
};
