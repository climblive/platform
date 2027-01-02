<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import { SplashScreen, ScorecardList } from "@climblive/lib/components";
  import { myScorecardsQueryOptions } from "@climblive/lib/queries";
  import { createQuery, useQueryClient } from "@tanstack/svelte-query";
  import { isAxiosError } from "axios";

  let showSplash = $state(true);
  const client = useQueryClient();
  const scorecards = createQuery(() => myScorecardsQueryOptions(client));
</script>

{#if showSplash}<SplashScreen onComplete={() => (showSplash = false)} />
{:else}
  <main>
    <h2>Scorecards</h2>
    <wa-button href="/enter" variant="brand">
      Register for a competition
      <wa-icon slot="end" name="arrow-right"></wa-icon>
    </wa-button>
    {#if scorecards.data?.length}
      <ScorecardList scorecards={scorecards.data} />
    {:else if scorecards.isPending}
      <p role="status">Loading scorecards…</p>
    {:else if scorecards.isError && !(isAxiosError(scorecards.error) && scorecards.error.response?.status === 401)}
      <p role="alert">
        Unable to load your scorecards. Please reload to try again.
      </p>
    {:else}
      <p>No scorecards yet. Register for a competition to get started.</p>
    {/if}
    <p class="admin">Looking for the <a href="/admin">admin</a> page?</p>
  </main>
{/if}

<style>
  main {
    display: flex;
    flex-direction: column;
    padding: var(--wa-space-l);
    padding-block-end: var(--wa-space-s);
    gap: var(--wa-space-m);
    max-width: 52rem;
    margin-inline: auto;
    min-height: calc(100dvh - 3.5rem);
    box-sizing: border-box;
  }
  h2 {
    margin: 0;
    font-size: var(--wa-font-size-xl);
  }
  p {
    font-size: var(--wa-font-size-s);
    color: var(--wa-color-text-quiet);
  }
  .admin {
    text-align: center;
    margin-block-start: auto;
    margin-block-end: 0;
    padding-block-start: var(--wa-space-l);
  }
</style>
