let grant: string | undefined;
const capture = () => {
  if (/^\/(?:failsafe\/)?register\/?$/.test(location.pathname)) {
    grant =
      new URLSearchParams(location.hash.slice(1)).get("grant") ?? undefined;
    history.replaceState(history.state, "", location.pathname);
  }
};
capture();
window.addEventListener("hashchange", () => {
  capture();
  if (grant) {
    window.dispatchEvent(new Event("registration-grant"));
  }
});

export const takeRegistrationGrant = () => {
  const token = grant;
  grant = undefined;
  return token;
};

export const basicRegistrationLink = () =>
  grant
    ? `/failsafe/register#grant=${encodeURIComponent(grant)}`
    : "/failsafe/register";
