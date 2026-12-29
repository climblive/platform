import App from "@/App.svelte";
import "@/main.css";
import { Fallback } from "@climblive/lib/components";
import {
  checkCompat,
  prefersDarkColorScheme,
  updateTheme,
  watchColorSchemeChanges,
} from "@climblive/lib/utils";
import * as Sentry from "@sentry/svelte";
import { mount } from "svelte";

if (import.meta.env.PROD) {
  Sentry.init({
    dsn: "https://019099d850441f60cea5d465e217f768@o4509937603641344.ingest.de.sentry.io/4509937616093264",
    dataCollection: {
      userInfo: false,
      cookies: false,
      httpHeaders: {
        request: {
          deny: [
            "authorization",
            "cookie",
            "forwarded",
            "-ip",
            "remote-",
            "via",
            "-user",
          ],
        },
        response: {
          deny: ["set-cookie", "forwarded", "-ip", "remote-", "via", "-user"],
        },
      },
      httpBodies: [],
      urlQueryParams: {
        deny: ["code", "state", "forwarded", "-ip", "remote-", "via", "-user"],
      },
      genAI: { inputs: false, outputs: false },
      databaseQueryData: false,
      graphQL: { document: false, variables: false },
    },
    environment: import.meta.env.VITE_SENTRY_ENVIRONMENT,
    integrations: [Sentry.captureConsoleIntegration({ levels: ["error"] })],
  });
}

const urlParams = new URLSearchParams(window.location.search);
if (urlParams.get("print") === null) {
  watchColorSchemeChanges((prefersDarkColorScheme) =>
    updateTheme(prefersDarkColorScheme),
  );

  updateTheme(prefersDarkColorScheme());
}

const [compatible, missingFeatures] = checkCompat();

const ignoreCompat = sessionStorage.getItem("compat") === "ignore";

if (compatible || ignoreCompat) {
  mount(App, {
    target: document.body,
  });
} else {
  mount(Fallback, {
    target: document.body,
    props: {
      missingFeatures,
    },
  });
}
