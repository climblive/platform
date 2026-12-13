<script lang="ts">
  import type { Problem } from "../models";
  import { localizedPointsValue } from "../utils";

  const { problem }: { problem: Problem } = $props();
</script>

<dl>
  <dt>Top</dt>
  <dd>{localizedPointsValue(problem.pointsTop)}</dd>
  {#if problem.zone2Enabled}
    <dt>Z2</dt>
    <dd>{localizedPointsValue(problem.pointsZone2 ?? 0)}</dd>
  {/if}
  {#if problem.zone1Enabled}
    <dt>Z1</dt>
    <dd>{localizedPointsValue(problem.pointsZone1 ?? 0)}</dd>
  {/if}
  {#if problem.flashBonus}
    <dt>Flash bonus</dt>
    <dd>+{localizedPointsValue(problem.flashBonus)}</dd>
  {/if}
</dl>

<style>
  dl {
    display: grid;
    grid-template-columns: max-content max-content;
    gap: var(--wa-space-2xs) var(--wa-space-m);
    margin: 0;
  }

  dd {
    margin: 0;
    text-align: right;
    font-weight: var(--wa-font-weight-bold);
  }
</style>
