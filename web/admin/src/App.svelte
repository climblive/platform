<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/spinner/spinner.js";
  import "@awesome.me/webawesome/dist/components/toast/toast.js";
  import {
    ErrorBoundary,
    EventsProvider,
    FullLogo,
  } from "@climblive/lib/components";
  import { QueryClient, QueryClientProvider } from "@tanstack/svelte-query";
  import { SvelteQueryDevtools } from "@tanstack/svelte-query-devtools";
  import { onDestroy, onMount, setContext } from "svelte";
  import { navigate } from "svelte-routing";
  import { writable } from "svelte/store";
  import { Authenticator } from "./authenticator.svelte";
  import Main from "./Main.svelte";

  const selectedOrganizer = writable<number | undefined>();
  const authenticator = new Authenticator();
  setContext("authenticator", authenticator);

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
        refetchOnWindowFocus: true,
      },
    },
  });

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
    <div class="loading">
      <wa-spinner></wa-spinner>
    </div>
  {:then}
    <QueryClientProvider client={queryClient}>
      {#if !authenticator.isAuthenticated()}
        <main>
          <section>
            <div class="logo">
              <FullLogo />
            </div>
            <p>Sign in to manage your competition on ClimbLive.</p>
            <wa-button variant="neutral" onclick={authenticator.redirectLogin}>
              Sign in
            </wa-button>
            <wa-button
              variant="neutral"
              appearance="outlined"
              onclick={authenticator.redirectSignup}
            >
              Sign up
            </wa-button>
          </section>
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
    height: 100vh;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .loading wa-spinner {
    font-size: 5rem;
  }

  main {
    display: flex;
    min-height: 100vh;
    padding-inline: var(--wa-space-l);
  }

  section {
    margin-block-start: 25vh;
    margin-inline: auto;

    & p {
      margin-block-start: 0;
    }
  }

  wa-button:last-of-type {
    margin-left: var(--wa-space-xs);
  }

  .logo {
    height: var(--wa-font-size-xl);
    color: var(--wa-color-text-normal);
    margin-bottom: var(--wa-space-s);
  }
</style>
