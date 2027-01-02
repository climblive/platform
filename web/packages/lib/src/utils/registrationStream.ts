import type { SignedToken } from "../models";

export type RegistrationConnection =
  "connecting" | "connected" | "reconnecting" | "paused" | "stopped";

export function registrationStream(
  competitionId: string,
  update: (
    connection: RegistrationConnection,
    grant: SignedToken | undefined,
  ) => void,
) {
  let source: EventSource | undefined;
  let grant: SignedToken | undefined;
  let receivedAt = 0;
  let connection: RegistrationConnection = "connecting";
  let disposed = false;
  let stopped = false;
  let suspended = false;
  let retryAt = 0;

  const clear = (state: RegistrationConnection) => {
    grant = undefined;
    connection = state;
    update(state, undefined);
  };
  const close = () => {
    source?.close();
    source = undefined;
  };
  const connect = () => {
    close();
    if (
      disposed ||
      stopped ||
      suspended ||
      document.hidden ||
      !navigator.onLine
    ) {
      clear(stopped ? "stopped" : "paused");
      return;
    }
    clear("connecting");
    const stream = new EventSource(
      `/api/competitions/${encodeURIComponent(competitionId)}/registration/stream`,
    );
    source = stream;
    stream.addEventListener("grant", (event) => {
      if (source !== stream) {
        return;
      }
      try {
        const data = JSON.parse((event as MessageEvent).data);
        const expiresAt = new Date(data.expiresAt);
        if (
          typeof data.token !== "string" ||
          !data.token ||
          !Number.isFinite(expiresAt.getTime()) ||
          expiresAt.getTime() <= Date.now()
        ) {
          throw new Error("Invalid registration event");
        }
        grant = { token: data.token, expiresAt };
        receivedAt = performance.now();
        connection = "connected";
        update(connection, grant);
      } catch {
        close();
        clear("reconnecting");
        retryAt = performance.now() + 3000;
      }
    });
    stream.addEventListener("stopped", () => {
      if (source !== stream) {
        return;
      }
      stopped = true;
      close();
      clear("stopped");
    });
    stream.onerror = () => {
      if (source !== stream) {
        return;
      }
      clear("reconnecting");
      if (stream.readyState === EventSource.CLOSED) {
        close();
        retryAt = performance.now() + 3000;
      }
    };
    receivedAt = performance.now();
  };
  const resume = () => {
    suspended = false;
    if (document.hidden || !navigator.onLine) {
      close();
      clear("paused");
    } else {
      connect();
    }
  };
  const pause = () => {
    suspended = true;
    close();
    clear("paused");
  };
  const timer = setInterval(() => {
    if (
      grant &&
      (Date.now() >= grant.expiresAt.getTime() ||
        performance.now() - receivedAt >= 10000)
    ) {
      close();
      clear("reconnecting");
      retryAt = performance.now() + 3000;
    }
    if (
      source &&
      connection === "connecting" &&
      performance.now() - receivedAt >= 10000
    ) {
      close();
      clear("reconnecting");
      retryAt = performance.now() + 3000;
    }
    if (
      !source &&
      !stopped &&
      !suspended &&
      !document.hidden &&
      navigator.onLine &&
      performance.now() >= retryAt
    ) {
      connect();
    }
  }, 250);
  document.addEventListener("visibilitychange", resume);
  window.addEventListener("pageshow", resume);
  window.addEventListener("pagehide", pause);
  window.addEventListener("online", resume);
  window.addEventListener("offline", resume);
  connect();
  return () => {
    disposed = true;
    close();
    clearInterval(timer);
    document.removeEventListener("visibilitychange", resume);
    window.removeEventListener("pageshow", resume);
    window.removeEventListener("pagehide", pause);
    window.removeEventListener("online", resume);
    window.removeEventListener("offline", resume);
    clear("paused");
  };
}
