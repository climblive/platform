<script lang="ts">
  import "@awesome.me/webawesome/dist/components/toast/toast.js";
  import {
    AppHeader,
    ErrorBoundary,
    EventsProvider,
  } from "@climblive/lib/components";
  import { HOUR, MINUTE } from "@climblive/lib/queries";
  import {
    QueryCache,
    QueryClient,
    QueryClientProvider,
  } from "@tanstack/svelte-query";
  import { SvelteQueryDevtools } from "@tanstack/svelte-query-devtools";
  import { isAxiosError } from "axios";
  import { Route, Router } from "svelte-routing";
  import Scoreboard from "./pages/Scoreboard.svelte";

  const isInvalidCompetitionError = (error: Error) =>
    isAxiosError(error) &&
    (error.response?.status === 400 || error.response?.status === 404);

  const queryClient = new QueryClient({
    queryCache: new QueryCache({
      onError: (error, query) => {
        if (
          query.queryKey[0] === "competition" &&
          isInvalidCompetitionError(error)
        ) {
          window.location.replace("/");
        }
      },
    }),
    defaultOptions: {
      queries: {
        notifyOnChangeProps: "all",
        retry: (failureCount, error) =>
          !isInvalidCompetitionError(error) && failureCount < 3,
        staleTime: 5 * MINUTE,
        gcTime: 12 * HOUR,
        refetchOnWindowFocus: true,
      },
    },
  });
</script>

<ErrorBoundary>
  <AppHeader />
  <wa-toast placement="bottom-end"></wa-toast>

  <QueryClientProvider client={queryClient}>
    <EventsProvider>
      <Router>
        <Route path="/scoreboard/:competitionId">
          {#snippet children({ params }: { params: { competitionId: string } })}
            <Scoreboard competitionId={params.competitionId} />
          {/snippet}
        </Route>
      </Router>
    </EventsProvider>
    {#if import.meta.env.DEV}
      <SvelteQueryDevtools />
    {/if}
  </QueryClientProvider>
</ErrorBoundary>
