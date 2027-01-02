<script lang="ts">
  import { AppHeader, ErrorBoundary } from "@climblive/lib/components";
  import "@awesome.me/webawesome/dist/components/toast/toast.js";
  import { HOUR, MINUTE } from "@climblive/lib/queries";
  import { QueryClient, QueryClientProvider } from "@tanstack/svelte-query";
  import Start from "./failsafe/Start.svelte";
  import Recovery from "./pages/Recovery.svelte";
  import DynamicRegistration from "./pages/DynamicRegistration.svelte";
  import ResetDevice from "./pages/ResetDevice.svelte";
  import DeviceAccessButton from "./components/DeviceAccessButton.svelte";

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
</script>

<ErrorBoundary>
  <QueryClientProvider client={queryClient}>
    <AppHeader href="/failsafe">
      {#if !/^\/failsafe\/scorecards\/[1-9][0-9]*\/?$/.test(location.pathname)}<DeviceAccessButton
          basic
        />{/if}
    </AppHeader>
    <wa-toast placement="bottom-end"></wa-toast>
    {#if location.pathname === "/failsafe/reset"}<ResetDevice basic />{:else}
      <main>
        {#if location.pathname === "/failsafe/recover"}<Recovery
            basic
          />{:else if location.pathname === "/failsafe/register"}<DynamicRegistration
            basic
          />{:else}<Start />{/if}
      </main>
    {/if}
  </QueryClientProvider>
</ErrorBoundary>

<style>
  main {
    padding: var(--wa-space-m);
  }
</style>
