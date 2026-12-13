<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import "@awesome.me/webawesome/dist/components/spinner/spinner.js";
  import { HoldColorIndicator, ProblemPoints } from "@climblive/lib/components";
  import { getProblemsQuery } from "@climblive/lib/queries";
  import { renderLabel } from "@climblive/lib/utils";

  const {
    competitionId,
    problemId,
    usePoints,
    onClose,
  }: {
    competitionId: number;
    problemId: number;
    usePoints: boolean;
    onClose: () => void;
  } = $props();

  const problemsQuery = $derived(getProblemsQuery(competitionId));
  const problem = $derived(
    problemsQuery.data?.find(({ id }) => id === problemId),
  );
</script>

<wa-dialog
  open
  label={problem ? `Problem ${renderLabel(problem.label)}` : "Problem"}
  onwa-after-hide={onClose}
>
  {#if problemsQuery.isError}
    <p>Unable to load this problem. Please reload the page to try again.</p>
  {:else if problemsQuery.isPending}
    <wa-spinner label="Loading problem"></wa-spinner>
  {:else if problem}
    <div class="details">
      <HoldColorIndicator
        primary={problem.holdColorPrimary}
        secondary={problem.holdColorSecondary}
        --width="4rem"
        --height="4rem"
      />
      {#if usePoints}
        <ProblemPoints {problem} />
      {:else if problem.zone1Enabled}
        <strong>{problem.zone2Enabled ? "Z1 + Z2" : "Z1"}</strong>
      {/if}
    </div>
    {#if problem.description}
      <p class="description">{problem.description}</p>
    {/if}
  {:else}
    <p>This problem is no longer available.</p>
  {/if}
  <wa-button slot="footer" data-dialog="close" variant="brand">
    View scoreboard
  </wa-button>
</wa-dialog>

<style>
  .details {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-xl);
    font-size: var(--wa-font-size-l);
  }

  .description {
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
</style>
