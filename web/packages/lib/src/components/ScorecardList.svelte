<script lang="ts">
  import type { Competitor } from "../models";
  import ScorecardLink from "./ScorecardLink.svelte";

  const {
    scorecards,
    basic = false,
  }: { scorecards: Competitor[]; basic?: boolean } = $props();
</script>

<div class="scorecards">
  {#each scorecards as competitor (competitor.id)}
    <ScorecardLink {competitor} {basic} />
  {/each}
</div>

<style>
  .scorecards {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 20rem), 1fr));
    gap: var(--wa-space-m);
  }
</style>
