<script lang="ts">
  import EditProfile from "@/pages/EditProfile.svelte";
  import Loading from "@/pages/Loading.svelte";
  import Register from "@/pages/Register.svelte";
  import Scorecard from "@/pages/Scorecard.svelte";
  import Start from "@/pages/Start.svelte";
  import { type ScorecardSession } from "@/types";
  import { authenticateCompetitor, readStoredSessions } from "@/utils/auth";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import "@awesome.me/webawesome/dist/components/toast/toast.js";
  import { ErrorBoundary, EventsProvider } from "@climblive/lib/components";
  import { HOUR, MINUTE } from "@climblive/lib/queries";
  import { extractCodeFromPath } from "@climblive/lib/utils";
  import { QueryClient, QueryClientProvider } from "@tanstack/svelte-query";
  import { SvelteQueryDevtools } from "@tanstack/svelte-query-devtools";
  import { onMount, setContext } from "svelte";
  import { Route, Router, navigate } from "svelte-routing";
  import { writable } from "svelte/store";
  import { ZodError } from "zod/v4";

  let authenticating = $state(true);

  const session = writable<ScorecardSession>({
    competitorId: NaN,
    competitionId: NaN,
    registrationCode: "",
    expiryTime: new Date(0),
  });

  setContext("scorecardSession", session);

  const queryClient = new QueryClient({
    defaultOptions: {
      queries: {
        staleTime: 5 * MINUTE,
        gcTime: 12 * HOUR,
        refetchOnWindowFocus: true,
      },
    },
  });

  const authenticate = async (code: string) => {
    try {
      const competitor = await authenticateCompetitor(
        code,
        queryClient,
        session,
      );

      if (!competitor.entered) {
        navigate(`/${code}/register${location.search}`);
      }
    } catch (e) {
      if (e instanceof ZodError) {
        // eslint-disable-next-line no-console
        console.error(e);
      }

      navigate(`/${location.search}`);
    } finally {
      authenticating = false;
    }
  };

  const parseCodeFromUrl = () => {
    const result = window.location.pathname.match(
      /^\/([0-9a-zA-Z]{8})(\/.*)?$/,
    );

    if (result) {
      authenticate(result[1]);
    } else {
      const params = new URLSearchParams(location.search);
      const competitionId = Number(params.get("competition"));
      const problemId = Number(params.get("problem"));
      const sessions =
        Number.isSafeInteger(competitionId) &&
        competitionId > 0 &&
        Number.isSafeInteger(problemId) &&
        problemId > 0
          ? readStoredSessions().filter(
              (session) => session.competitionId === competitionId,
            )
          : [];

      if (sessions.length === 1) {
        const code = sessions[0].registrationCode;
        navigate(`/${code}${location.search}`, { replace: true });
        authenticate(code);
        return;
      }

      authenticating = false;
      navigate(`/${location.search}`);
    }
  };

  parseCodeFromUrl();

  let compatibilityIgnored = $state(false);
  let code = $state<string>();

  onMount(() => {
    compatibilityIgnored = sessionStorage.getItem("compat") === "ignore";

    const extractedCode = extractCodeFromPath();

    if (extractedCode) {
      code = extractedCode;
    }
  });
</script>

<ErrorBoundary>
  <wa-toast placement="bottom-end"></wa-toast>

  <QueryClientProvider client={queryClient}>
    {#if compatibilityIgnored}
      <wa-callout variant="neutral" appearance="outlined filled">
        <wa-icon slot="icon" name="life-ring"></wa-icon>
        If you experience issues with the app you can
        <a href={code ? `/failsafe/${code}` : "/failsafe"}>
          try a basic version
        </a> instead.
      </wa-callout>
    {/if}
    {#if authenticating}
      <Loading />
    {:else}
      <EventsProvider>
        <Router>
          <Route path="/:code/register"><Register /></Route>
          <Route path="/:code/edit"><EditProfile /></Route>
          <Route path="/:code"><Scorecard /></Route>
          <Route path="/"><Start /></Route>
        </Router>
      </EventsProvider>
    {/if}
    {#if import.meta.env.DEV}
      <SvelteQueryDevtools buttonPosition="bottom-right" />
    {/if}
  </QueryClientProvider>
</ErrorBoundary>

<style>
  wa-callout {
    margin: var(--wa-space-s);
    margin-block-end: 0;
  }
</style>
