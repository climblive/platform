<script lang="ts">
  import Loader from "@/components/Loader.svelte";
  import ProblemLabel from "@/components/ProblemLabel.svelte";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import { EmptyState } from "@climblive/lib/components";
  import {
    getCompetitionQuery,
    getProblemsQuery,
  } from "@climblive/lib/queries";
  import { compareLabels } from "@climblive/lib/utils";

  const { competitionId }: { competitionId: number } = $props();
  const problemId = Number(new URLSearchParams(location.search).get("problem"));

  const competitionQuery = $derived(getCompetitionQuery(competitionId));
  const problemsQuery = $derived(getProblemsQuery(competitionId));
  const competition = $derived(competitionQuery.data);
  const problems = $derived(
    problemsQuery.data
      ?.filter(({ id }) => !problemId || id === problemId)
      .toSorted((a, b) => compareLabels(a.label, b.label)),
  );
</script>

{#if competitionQuery.isError || problemsQuery.isError}
  <EmptyState
    title="Unable to load problem labels"
    description="Please reload the page to try again."
  />
{:else if !competition || !problems}
  <Loader />
{:else if problems.length === 0}
  <EmptyState
    title="No problems to print"
    description="Create problems in your competition before printing labels."
  />
{:else}
  <section class="print-prompt">
    <h1>Your problem labels are ready</h1>
    <p>Print the labels, then close this tab to return to your competition.</p>
    <wa-button variant="brand" onclick={() => window.print()} size="s">
      <wa-icon slot="start" name="print"></wa-icon>
      Print labels
    </wa-button>
  </section>
  <div class="labels">
    {#each problems as problem (problem.id)}
      <ProblemLabel {competition} {problem} />
    {/each}
  </div>
{/if}

<style>
  .print-prompt {
    text-align: center;
    margin-block-end: var(--wa-space-l);

    & p {
      color: var(--wa-color-text-quiet);
    }
  }

  .labels {
    display: grid;
    justify-content: safe center;
    gap: 5mm;
    padding-inline: var(--wa-space-xs);
    overflow-x: auto;
  }

  @media print {
    .print-prompt {
      display: none;
    }

    .labels {
      display: block;
      overflow: visible;

      & :global(> section + section) {
        margin-block-start: 5mm;
      }
    }
  }

  @page {
    size: a4 portrait;
    margin: 2cm;
  }
</style>
