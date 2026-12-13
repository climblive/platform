<script lang="ts">
  import type { Problem } from "../models";
  import { localizedPointsValue } from "../utils";

  const { problem }: { problem: Problem } = $props();
</script>

<dl>
  <div>
    <dt>Top</dt>
    <dd>{localizedPointsValue(problem.pointsTop)}</dd>
  </div>
  {#if problem.zone1Enabled}
    <div>
      <dt>Zone 1</dt>
      <dd>{localizedPointsValue(problem.pointsZone1 ?? 0)}</dd>
    </div>
  {/if}
  {#if problem.zone2Enabled}
    <div>
      <dt>Zone 2</dt>
      <dd>{localizedPointsValue(problem.pointsZone2 ?? 0)}</dd>
    </div>
  {/if}
  {#if problem.flashBonus}
    <div>
      <dt>Flash bonus</dt>
      <dd>+{localizedPointsValue(problem.flashBonus)}</dd>
    </div>
  {/if}
</dl>

<style>
  dl {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: var(--wa-space-xs) var(--wa-space-s);
    margin: 0;
  }

  dt {
    font-size: var(--wa-font-size-s);
    color: var(--wa-color-text-quiet);
  }

  dd {
    margin: 0;
    font-size: var(--wa-font-size-xl);
    font-weight: var(--wa-font-weight-bold);
    font-variant-numeric: tabular-nums;
    overflow-wrap: anywhere;
  }
</style>
