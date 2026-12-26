let grant: string | undefined;
const capture = () => {
  if (/^\/(?:failsafe\/)?recover\/?$/.test(location.pathname)) {
    grant =
      new URLSearchParams(location.hash.slice(1)).get("grant") ?? undefined;
    history.replaceState(history.state, "", location.pathname);
  }
};
capture();
window.addEventListener("hashchange", () => {
  capture();
  if (grant) {
    window.dispatchEvent(new Event("recovery-grant"));
  }
});

export const takeRecoveryGrant = () => {
  const token = grant;
  grant = undefined;
  return token;
};

export const basicRecoveryLink = () =>
  grant
    ? `/failsafe/recover#grant=${encodeURIComponent(grant)}`
    : "/failsafe/recover";
