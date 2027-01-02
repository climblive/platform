<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/spinner/spinner.js";
  import "@awesome.me/webawesome/dist/components/toast/toast.js";
  import "@awesome.me/webawesome/dist/components/card/card.js";
  import {
    ErrorBoundary,
    EventsProvider,
    AppHeader,
  } from "@climblive/lib/components";
  import { QueryClient, QueryClientProvider } from "@tanstack/svelte-query";
  import { SvelteQueryDevtools } from "@tanstack/svelte-query-devtools";
  import { onDestroy, onMount, setContext } from "svelte";
  import { navigate } from "svelte-routing";
  import { writable } from "svelte/store";
  import { Authenticator } from "./authenticator.svelte";
  import Main from "./Main.svelte";
  import EmailSignIn from "./components/EmailSignIn.svelte";

  const selectedOrganizer = writable<number | undefined>();

  const organizerId = localStorage.getItem("organizerId");
  if (organizerId !== null) {
    $selectedOrganizer = Number(organizerId);
  }

  $effect(() => {
    if ($selectedOrganizer !== undefined) {
      localStorage.setItem("organizerId", $selectedOrganizer.toString());
    }
  });

  const handleStorageEvent = (e: StorageEvent) => {
    if (e.key !== "organizerId") {
      return;
    }

    $selectedOrganizer = Number(e.newValue);
    navigate(`/admin/organizers/${e.newValue}`);
  };

  setContext("selectedOrganizer", selectedOrganizer);

  const queryClient = new QueryClient({
    defaultOptions: {
      queries: {
        notifyOnChangeProps: "all",
        refetchOnWindowFocus: true,
      },
    },
  });
  const authenticator = new Authenticator(queryClient);
  setContext("authenticator", authenticator);

  const handleVisibilityChange = () => {
    if (document.visibilityState === "visible") {
      authenticator.startKeepAlive();
    } else {
      authenticator.stopKeepAlive();
    }
  };

  onMount(() => {
    const regex = /^\/admin\/organizers\/(\d+)$/;

    const match = window.location.pathname.match(regex);

    if (match) {
      const organizerId = Number(match[1]);
      $selectedOrganizer = organizerId;
    }
  });

  onMount(authenticator.startKeepAlive);

  onDestroy(authenticator.stopKeepAlive);
</script>

<svelte:window
  onstorage={handleStorageEvent}
  onvisibilitychange={handleVisibilityChange}
/>

<ErrorBoundary>
  <wa-toast placement="bottom-end"></wa-toast>

  {#await authenticator.authenticate()}
    <AppHeader href="/admin/" />
    <div class="loading">
      <wa-spinner></wa-spinner>
    </div>
  {:then}
    <QueryClientProvider client={queryClient}>
      {#if !authenticator.isAuthenticated()}
        <AppHeader href="/admin/" />
        <main>
          <wa-card>
            <EmailSignIn />
          </wa-card>
        </main>
      {:else}
        <EventsProvider><Main /></EventsProvider>
      {/if}
      {#if import.meta.env.DEV}
        <SvelteQueryDevtools buttonPosition="bottom-right" />
      {/if}
    </QueryClientProvider>
  {/await}
</ErrorBoundary>

<style>
  .loading {
    width: 100%;
    height: calc(100dvh - 3.5rem);
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .loading wa-spinner {
    font-size: 5rem;
  }

  main {
    display: grid;
    place-items: center;
    min-height: calc(100dvh - 3.5rem);
    box-sizing: border-box;
    padding: var(--wa-space-l);
  }

  wa-card {
    width: min(100%, 28rem);
    min-width: 0;
    box-shadow: none;
  }
</style>
