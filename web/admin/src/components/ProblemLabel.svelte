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
    `${location.origin}/scoreboard/${competition.id}?problem=${problem.id}`,
  );
</script>

<section aria-label={`Problem ${problem.label}`}>
  <header>{competition.name}</header>
  <div class="details">
    <h1>{renderLabel(problem.label)}</h1>
    <HoldColorIndicator
      primary={problem.holdColorPrimary}
      secondary={problem.holdColorSecondary}
      --width="2cm"
      --height="2cm"
    />
    {#if competition.usePoints}
      <ProblemPoints {problem} />
    {:else if problem.zone1Enabled}
      <strong>{problem.zone2Enabled ? "Z1 + Z2" : "Z1"}</strong>
    {/if}
  </div>
  <aside>
    <QrCode {url} width={144} />
    <span>Scan to view problem</span>
  </aside>
</section>

<style>
  section {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 5cm;
    grid-template-rows: auto 1fr;
    width: 16cm;
    min-height: 12cm;
    border: 1px solid #222;
    border-radius: var(--wa-border-radius-m);
    overflow: hidden;
    background: white;
    color: #222;
    break-inside: avoid;
    print-color-adjust: exact;
    -webkit-print-color-adjust: exact;
  }

  header {
    grid-column: 1 / -1;
    padding: var(--wa-space-s) var(--wa-space-m);
    background: var(--wa-color-brand-30);
    color: white;
    border-block-end: 1px solid #222;
    font-size: var(--wa-font-size-l);
    font-weight: var(--wa-font-weight-bold);
    overflow-wrap: anywhere;
  }

  .details {
    display: flex;
    flex-direction: column;
    align-items: start;
    justify-content: center;
    gap: var(--wa-space-m);
    padding: var(--wa-space-m);
    font-size: var(--wa-font-size-l);
  }

  h1 {
    margin: 0;
    font-size: var(--wa-font-size-4xl);
    overflow-wrap: anywhere;
  }

  aside {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: var(--wa-space-m);
    padding: var(--wa-space-s);
    border-inline-start: 1px dashed #777;
    font-size: var(--wa-font-size-xs);
    text-align: center;
  }
</style>
