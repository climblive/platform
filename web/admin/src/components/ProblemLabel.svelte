<script lang="ts">
  import { HoldColorIndicator, ProblemPoints } from "@climblive/lib/components";
  import type { Competition, Problem } from "@climblive/lib/models";
  import { renderLabel } from "@climblive/lib/utils";
  import QrCode from "./QrCode.svelte";

  const {
    competition,
    problem,
  }: { competition: Competition; problem: Problem } = $props();

  const url = $derived(
    `${location.origin}/?competition=${competition.id}&problem=${problem.id}`,
  );
</script>

<section aria-label={`Problem ${problem.label}`}>
  <div class="details">
    <header>
      <h1>{renderLabel(problem.label)}</h1>
      <HoldColorIndicator
        primary={problem.holdColorPrimary}
        secondary={problem.holdColorSecondary}
        --width="1cm"
        --height="1cm"
      />
    </header>
    {#if competition.usePoints}
      <ProblemPoints {problem} />
    {:else if problem.zone1Enabled}
      <strong>{problem.zone2Enabled ? "Zone 1 + Zone 2" : "Zone 1"}</strong>
    {/if}
  </div>
  <QrCode {url} width={100} />
</section>

<style>
  section {
    display: flex;
    align-items: center;
    gap: var(--wa-space-m);
    width: 9cm;
    min-height: 6cm;
    padding: var(--wa-space-s);
    border: var(--wa-border-width-s) var(--wa-border-style)
      var(--wa-color-brand-border-normal);
    border-radius: var(--wa-border-radius-s);
    break-inside: avoid;
    print-color-adjust: exact;
    -webkit-print-color-adjust: exact;

    :global(& > svg) {
      flex-shrink: 0;
    }
  }

  .details {
    display: flex;
    flex-direction: column;
    flex-grow: 1;
    min-width: 0;
    gap: var(--wa-space-s);
  }

  header {
    display: flex;
    align-items: center;
    gap: var(--wa-space-s);
  }

  h1 {
    margin: 0;
    font-size: var(--wa-font-size-2xl);
    overflow-wrap: anywhere;
  }
</style>
