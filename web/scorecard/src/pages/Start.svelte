<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import { FullLogo, SplashScreen } from "@climblive/lib/components";
  import { myScorecardsQueryOptions } from "@climblive/lib/queries";
  import { createQuery } from "@tanstack/svelte-query";
  import ResetDevice from "@/components/ResetDevice.svelte";
  import ScorecardLink from "@/components/ScorecardLink.svelte";

  let showSplash = $state(true);
  const scorecards = createQuery(myScorecardsQueryOptions);
</script>

{#if showSplash}<SplashScreen onComplete={() => (showSplash = false)} />
{:else}
  <main>
    <header><FullLogo /></header>
    {#if scorecards.data?.length}
      <h1>Your scorecards</h1>
      <div class="scorecards">
        {#each scorecards.data as scorecard (scorecard.id)}
          <ScorecardLink competitor={scorecard} />
        {/each}
      </div>
    {/if}
    <wa-button href="/enter" variant="brand">
      Register for a competition
    </wa-button>
    <ResetDevice />
    <p>Looking for the <a href="/admin">admin</a> page?</p>
  </main>
{/if}

<style>
  main {
    display: flex;
    flex-direction: column;
    padding: var(--wa-space-l);
    gap: var(--wa-space-m);
    max-width: 52rem;
    margin-inline: auto;
    min-height: 100vh;
  }
  header {
    margin-block-start: 10vh;
    height: var(--wa-font-size-xl);
    margin-block-end: var(--wa-space-m);
  }
  h1 {
    font-size: var(--wa-font-size-l);
  }
  .scorecards {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 20rem), 1fr));
    gap: var(--wa-space-m);
  }
  p {
    font-size: var(--wa-font-size-s);
    color: var(--wa-color-text-quiet);
  }
</style>
