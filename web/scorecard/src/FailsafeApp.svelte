<script lang="ts">
  import { ErrorBoundary } from "@climblive/lib/components";
  import { HOUR, MINUTE } from "@climblive/lib/queries";
  import { QueryClient, QueryClientProvider } from "@tanstack/svelte-query";
  import Start from "./failsafe/Start.svelte";
  import Recovery from "./pages/Recovery.svelte";
  import DynamicRegistration from "./pages/DynamicRegistration.svelte";

  const queryClient = new QueryClient({
    defaultOptions: {
      queries: {
        staleTime: 5 * MINUTE,
        gcTime: 12 * HOUR,
        refetchOnWindowFocus: true,
      },
    },
  });
</script>

<ErrorBoundary>
  <QueryClientProvider client={queryClient}>
    <main>
      {#if location.pathname === "/failsafe/recover"}<Recovery
          basic
        />{:else if location.pathname === "/failsafe/register"}<DynamicRegistration
          basic
        />{:else}<Start />{/if}
    </main>
  </QueryClientProvider>
</ErrorBoundary>

<style>
  main {
    padding: var(--wa-space-m);
  }
</style>
