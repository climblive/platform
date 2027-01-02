<script lang="ts">
  import Loading from "@/pages/Loading.svelte";
  import DevicePairing from "@/pages/DevicePairing.svelte";
  import Recovery from "@/pages/Recovery.svelte";
  import DynamicRegistration from "@/pages/DynamicRegistration.svelte";
  import Start from "@/pages/Start.svelte";
  import EnterRegistrationCode from "@/pages/EnterRegistrationCode.svelte";
  import OpenScorecard from "@/pages/OpenScorecard.svelte";
  import TicketRegistration from "@/pages/TicketRegistration.svelte";
  import ResetDevice from "@/pages/ResetDevice.svelte";
  import type { ScorecardSession } from "@/types";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import "@awesome.me/webawesome/dist/components/toast/toast.js";
  import {
    AppHeader,
    ErrorBoundary,
    EventsProvider,
  } from "@climblive/lib/components";
  import DeviceAccessButton from "@/components/DeviceAccessButton.svelte";
  import { HOUR, MINUTE, resolveCurrentIdentity } from "@climblive/lib/queries";
  import { QueryClient, QueryClientProvider } from "@tanstack/svelte-query";
  import { SvelteQueryDevtools } from "@tanstack/svelte-query-devtools";
  import { onMount, setContext, type Snippet } from "svelte";
  import { Route, Router } from "svelte-routing";
  import { writable } from "svelte/store";

  const session = writable<ScorecardSession>({
    competitorId: NaN,
    competitionId: "",
  });
  setContext("scorecardSession", session);
  const headerActions = writable<Snippet | undefined>();
  setContext("scorecardHeaderActions", headerActions);
  const queryClient = new QueryClient({
    defaultOptions: {
      queries: {
        notifyOnChangeProps: "all",
        staleTime: 5 * MINUTE,
        gcTime: 12 * HOUR,
        refetchOnWindowFocus: true,
      },
    },
  });
  let ready = $state(false);
  let error = $state(false);
  const basicPath = `/failsafe${location.pathname === "/" ? "" : location.pathname}`;
  const compatibilityIgnored = sessionStorage.getItem("compat") === "ignore";
  onMount(() => {
    resolveCurrentIdentity(queryClient)
      .then(() => {
        ready = true;
      })
      .catch(() => {
        error = true;
      });
  });
</script>

<ErrorBoundary>
  <wa-toast placement="bottom-end"></wa-toast>
  <QueryClientProvider client={queryClient}>
    <AppHeader>
      {#if $headerActions}{@render $headerActions()}{:else}<DeviceAccessButton
        />{/if}
    </AppHeader>
    {#if compatibilityIgnored && location.pathname !== "/reset"}
      <wa-callout variant="neutral" appearance="outlined filled">
        <wa-icon slot="icon" name="life-ring"></wa-icon>
        If you experience issues with the app you can
        <a href={basicPath}>try a basic version</a> instead.
      </wa-callout>
    {/if}
    {#if error}
      <wa-callout variant="warning" role="alert">
        Unable to check this device’s session. <a href={location.href}>
          Try again
        </a>.
      </wa-callout>
    {:else if !ready}
      <Loading />
    {:else}
      <EventsProvider>
        <Router>
          <Route path="/kiosk"><DevicePairing /></Route>
          <Route path="/enter"><EnterRegistrationCode /></Route>
          <Route path="/recover"><Recovery /></Route>
          <Route path="/register"><DynamicRegistration /></Route>
          <Route path="/reset"><ResetDevice /></Route>
          <Route path="/scorecards/:competitorId/edit">
            {#snippet children({
              params,
            }: {
              params: { competitorId: string };
            })}
              {#key params.competitorId}<OpenScorecard
                  competitorId={Number(params.competitorId)}
                  edit
                />{/key}
            {/snippet}
          </Route>
          <Route path="/scorecards/:competitorId">
            {#snippet children({
              params,
            }: {
              params: { competitorId: string };
            })}
              {#key params.competitorId}<OpenScorecard
                  competitorId={Number(params.competitorId)}
                />{/key}
            {/snippet}
          </Route>
          <Route path="/:code/register">
            {#snippet children({
              params,
            }: {
              params: { code: string };
            })}<TicketRegistration code={params.code} />{/snippet}
          </Route>
          <Route path="/:code">
            {#snippet children({
              params,
            }: {
              params: { code: string };
            })}<TicketRegistration code={params.code} />{/snippet}
          </Route>
          <Route path="/"><Start /></Route>
        </Router>
      </EventsProvider>
    {/if}
    {#if import.meta.env.DEV && location.pathname !== "/reset"}<SvelteQueryDevtools
        buttonPosition="bottom-right"
      />{/if}
  </QueryClientProvider>
</ErrorBoundary>

<style>
  wa-callout {
    margin: var(--wa-space-s);
    margin-block-end: 0;
  }
</style>
