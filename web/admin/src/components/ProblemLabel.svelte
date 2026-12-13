<script lang="ts">
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import { FullLogo, ProblemPoints } from "@climblive/lib/components";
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
  <wa-icon name="scissors" label="Cut along the dashed border"></wa-icon>
  <header>
    <svg
      class="hold-color"
      viewBox="0 0 1 2"
      preserveAspectRatio="none"
      role="img"
      aria-label="Hold color"
    >
      <rect width="1" height="2" fill={problem.holdColorPrimary} />
      {#if problem.holdColorSecondary}
        <rect y="1" width="1" height="1" fill={problem.holdColorSecondary} />
      {/if}
    </svg>
    <h1 class:long={problem.label.length > 4}>{renderLabel(problem.label)}</h1>
  </header>
  <div class="details">
    {#if competition.usePoints}
      <ProblemPoints {problem} />
    {:else if problem.zone1Enabled}
      <strong>{problem.zone2Enabled ? "Zone 1 + Zone 2" : "Zone 1"}</strong>
    {/if}
    <QrCode {url} width={112} />
    <div class="logo" role="img" aria-label="ClimbLive"><FullLogo /></div>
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
    border: calc(3 * var(--wa-border-width-s)) dashed
      var(--wa-color-neutral-border-normal);
    border-radius: var(--wa-border-radius-s);
    background: var(--wa-color-surface-default);
    break-inside: avoid;
    print-color-adjust: exact;
    -webkit-print-color-adjust: exact;
  }

  wa-icon {
    position: absolute;
    inset-inline-start: var(--wa-space-l);
    inset-block-end: 0;
    padding-inline: var(--wa-space-2xs);
    background: var(--wa-color-surface-default);
    color: var(--wa-color-text-quiet);
    font-size: var(--wa-font-size-s);
  }

  header {
    display: grid;
    grid-template-columns: var(--wa-space-s) minmax(0, 1fr);
    align-items: stretch;
    gap: var(--wa-space-s);
  }

  .hold-color {
    width: 100%;
    height: 100%;
    border-radius: var(--wa-border-radius-s);
    outline: 1px solid var(--wa-color-neutral-border-normal);
    outline-offset: -1px;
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
    gap: var(--wa-space-xs) var(--wa-space-m);

    :global(& > svg) {
      grid-column: 2;
      grid-row: 1 / span 2;
    }
  }

  .logo {
    grid-column: 1;
    grid-row: 2;
    height: var(--wa-font-size-s);
  }
</style>
