<script lang="ts">
  import { ErrorBoundary, FullLogo } from "@climblive/lib/components";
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
    {#if location.pathname === "/failsafe/reset"}<ResetDevice basic />{:else}
      <main>
        <header>
          <a class="logo" href="/failsafe" aria-label="ClimbLive home">
            <FullLogo />
          </a>{#if location.pathname === "/failsafe" || location.pathname === "/failsafe/"}<DeviceAccessButton
              basic
            />{/if}
        </header>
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
  header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-block-end: var(--wa-space-m);
  }
  .logo {
    height: var(--wa-font-size-xl);
    color: inherit;
  }
</style>
