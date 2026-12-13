<script lang="ts">
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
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

<section class="wa-light" aria-label={`Problem ${problem.label}`}>
  <wa-icon name="scissors" label="Cut along the dashed border" rotate="90"
  ></wa-icon>
  <header>
    <h1 class:long={problem.label.length > 4}>{renderLabel(problem.label)}</h1>
    <HoldColorIndicator
      primary={problem.holdColorPrimary}
      secondary={problem.holdColorSecondary}
      --width="0.6cm"
      --height="0.6cm"
    />
  </header>
  <div class="details">
    {#if competition.usePoints}
      <ProblemPoints {problem} />
    {:else if problem.zone1Enabled}
      <strong>{problem.zone2Enabled ? "Zone 1 + Zone 2" : "Zone 1"}</strong>
    {/if}
    <QrCode {url} width={112} />
  </div>
</section>

<style>
  section {
    position: relative;
    display: grid;
    align-content: center;
    gap: var(--wa-space-m);
    width: 9cm;
    min-height: 6cm;
    padding: var(--wa-space-m);
    border: var(--wa-border-width-s) dashed var(--wa-color-neutral-border-loud);
    border-radius: var(--wa-border-radius-s);
    background: var(--wa-color-surface-default);
    break-inside: avoid;
    print-color-adjust: exact;
    -webkit-print-color-adjust: exact;
  }

  wa-icon {
    position: absolute;
    inset-inline-start: -0.625em;
    inset-block-start: var(--wa-space-l);
    padding-block: var(--wa-space-2xs);
    background: var(--wa-color-surface-default);
    color: var(--wa-color-text-quiet);
    font-size: var(--wa-font-size-s);
  }

  header {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 0.6cm;
    align-items: center;
    gap: var(--wa-space-s);
  }

  h1 {
    margin: 0;
    font-size: var(--wa-font-size-4xl);
    line-height: 1;
    letter-spacing: -0.03em;
    overflow-wrap: anywhere;

    &.long {
      font-size: var(--wa-font-size-3xl);
    }
  }

  .details {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 112px;
    align-items: start;
    gap: var(--wa-space-m);

    :global(& > svg) {
      grid-column: 2;
    }
  }
</style>
