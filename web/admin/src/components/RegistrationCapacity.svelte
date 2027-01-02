<script lang="ts">
  import "@awesome.me/webawesome/dist/components/progress-bar/progress-bar.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import { getCompetitionQuery } from "@climblive/lib/queries";

  const { competitionId }: { competitionId: string } = $props();
  const competition = $derived(
    getCompetitionQuery(competitionId, { refetchInterval: 10000 }),
  );
  const count = $derived(competition.data?.registeredCompetitors);
</script>

<wa-progress-bar
  value={Math.min(100, (count ?? 0) / 5)}
  indeterminate={competition.isPending}
  label="Registered competitors"
></wa-progress-bar>
{#if count !== undefined}<p class="count">
    {count} of a maximum 500 registered
  </p>
{:else if competition.isError}<wa-callout variant="warning" role="alert">
    Unable to load the registration count.
  </wa-callout>{/if}

<style>
  wa-progress-bar {
    display: block;
    width: 100%;
  }
  .count {
    margin-block-start: var(--wa-space-xs);
    font-size: var(--wa-font-size-s);
    color: var(--wa-color-text-quiet);
  }
</style>
