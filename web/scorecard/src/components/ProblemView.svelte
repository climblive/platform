<script lang="ts">
  import { getProblemPoints } from "@/utils/problemPoints";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import { HoldColorIndicator, Score } from "@climblive/lib/components";
  import type { PointValue, Problem, Tick } from "@climblive/lib/models";
  import {
    localizedPointsValue,
    pointsNumberFormat,
    renderLabel,
  } from "@climblive/lib/utils";
  import TickDialog from "./TickDialog.svelte";

  type ScorecardProblem = Problem & {
    pointValue?: PointValue;
  };

  interface Props {
    problem: ScorecardProblem;
    tick?: Tick | undefined;
    disabled: boolean;
    counted: boolean;
    enablePoints: boolean;
    enableAttempts: boolean;
    showOriginalPoints: boolean;
  }

  const {
    problem,
    tick,
    disabled,
    counted,
    enablePoints,
    enableAttempts,
    showOriginalPoints,
  }: Props = $props();

  const id = $props.id();
  let expanded = $state(false);
  const points = $derived(getProblemPoints(problem, problem.pointValue));
  const expandable = $derived(enablePoints || !!problem.description);
</script>

{#snippet pointValue(value: number, original: number)}
  {#if showOriginalPoints}
    {pointsNumberFormat(value).format(value)} /
    <span class="original">{localizedPointsValue(original)}</span>
  {:else}
    {localizedPointsValue(value)}
  {/if}
{/snippet}

<section
  data-ticked={!!tick}
  data-flashed={tick?.attemptsTop === 1}
  aria-label={`Problem ${problem.label}`}
>
  <button
    type="button"
    class="summary"
    aria-label={`Details for problem ${problem.label}`}
    aria-describedby={`${id}-points`}
    aria-expanded={expandable ? expanded : undefined}
    aria-controls={expandable ? id : undefined}
    disabled={!expandable}
    onclick={() => (expanded = !expanded)}
  >
    <HoldColorIndicator
      primary={problem.holdColorPrimary}
      secondary={problem.holdColorSecondary}
      --height="1.25rem"
      --width="1.25rem"
    />
    <span class="number">{renderLabel(problem.label)}</span>
    <span
      id={`${id}-points`}
      class="points"
      class:earned={!!tick}
      class:uncounted={!!tick && !counted}
    >
      {#if enablePoints && tick && problem.pointValue?.current !== undefined}
        <Score
          value={problem.pointValue.current + "p"}
          prefix={counted ? "+" : undefined}
          compactThreshold={9_999}
          animate={counted}
        />
      {:else if enablePoints}
        <Score
          value={points.top + "p"}
          compactThreshold={points.flashBonus > 0 ? 999 : 9_999_999}
        />
        {#if points.flashBonus > 0}
          +
          <Score value={points.flashBonus + "p"} compactThreshold={999} />
        {/if}
      {:else if tick?.top}
        +1t
      {:else if tick?.zone2 && problem.zone2Enabled}
        +1z₂
      {:else if tick?.zone1 && problem.zone1Enabled}
        +1z₁
      {/if}
    </span>
    {#if expandable}
      <wa-icon name={expanded ? "chevron-up" : "chevron-down"}></wa-icon>
    {/if}
  </button>

  <TickDialog
    {problem}
    {tick}
    {disabled}
    pointValue={problem.pointValue}
    {enableAttempts}
    {enablePoints}
  />

  <div {id} class="details" hidden={!expanded}>
    {#if enablePoints}
      <dl>
        <dt>Problem points</dt>
        <dd>{@render pointValue(points.top, problem.pointsTop)}</dd>
        {#if (problem.flashBonus ?? 0) > 0}
          <dt>Flash bonus</dt>
          <dd>
            {@render pointValue(points.flashBonus, problem.flashBonus ?? 0)}
          </dd>
        {/if}
        {#if problem.zone2Enabled}
          <dt>Zone 2 points</dt>
          <dd>{@render pointValue(points.zone2, problem.pointsZone2 ?? 0)}</dd>
        {/if}
        {#if problem.zone1Enabled}
          <dt>Zone 1 points</dt>
          <dd>{@render pointValue(points.zone1, problem.pointsZone1 ?? 0)}</dd>
        {/if}
      </dl>
    {/if}
    {#if problem.description}
      <p>{problem.description}</p>
    {/if}
  </div>
</section>

<style>
  section {
    background-color: var(--wa-color-surface-raised);
    border-radius: var(--wa-border-radius-m);
    border: var(--wa-border-width-s) var(--wa-border-style)
      var(--wa-color-surface-border);
    padding-inline-start: var(--wa-space-s);
    padding-inline-end: var(--wa-space-xs);

    display: grid;
    grid-template-columns:
      max-content max-content minmax(0, 1fr)
      max-content 2.5rem;
    grid-column: 1 / -1;
    column-gap: var(--wa-space-xs);
    align-items: center;
  }

  .summary {
    grid-column: 1 / -2;
    display: grid;
    grid-template-columns: max-content max-content minmax(0, 1fr) max-content;
    align-items: center;
    gap: var(--wa-space-xs);
    min-height: 3rem;
    padding: var(--wa-space-xs) 0;
    border: 0;
    background: none;
    color: inherit;
    font: inherit;
    text-align: start;
    cursor: pointer;

    &:disabled {
      cursor: default;
    }

    &:focus-visible {
      outline: var(--wa-focus-ring);
      outline-offset: var(--wa-focus-ring-offset);
      border-radius: var(--wa-border-radius-s);
    }

    wa-icon {
      color: var(--wa-color-text-quiet);
      font-size: var(--wa-font-size-xs);
    }
  }

  @supports (grid-template-columns: subgrid) {
    section,
    .summary {
      grid-template-columns: subgrid;
    }
  }

  .number {
    font-size: var(--wa-font-size-s);
    text-wrap: nowrap;
    justify-self: start;
    font-weight: var(--wa-font-weight-bold);
  }

  .points {
    white-space: nowrap;

    &.earned {
      color: var(--wa-color-success-on-quiet);
      font-weight: var(--wa-font-weight-semibold);
    }

    &.uncounted {
      opacity: 0.3;
      text-decoration: line-through;
    }
  }

  .details {
    grid-column: 1 / -1;
    margin-inline-start: calc(-1 * var(--wa-space-s));
    margin-inline-end: calc(-1 * var(--wa-space-xs));
    border-top: var(--wa-border-width-s) var(--wa-border-style)
      var(--wa-color-surface-border);
    padding: var(--wa-space-m);
    font-size: var(--wa-font-size-s);
    color: var(--wa-color-text-quiet);
  }

  dl {
    display: grid;
    grid-template-columns: 1fr max-content;
    gap: var(--wa-space-s);
    margin: 0;
  }

  dd {
    margin: 0;
    text-align: end;
    color: var(--wa-color-text-normal);
    font-weight: var(--wa-font-weight-semibold);
  }

  .original {
    color: var(--wa-color-text-quiet);
    font-weight: var(--wa-font-weight-normal);
  }

  p {
    margin: 0;
    white-space: pre-line;
    overflow-wrap: anywhere;
    line-height: var(--wa-line-height-normal);
  }

  dl + p {
    margin-block-start: var(--wa-space-m);
    border-top: var(--wa-border-width-s) var(--wa-border-style)
      var(--wa-color-surface-border);
    padding-block-start: var(--wa-space-s);
  }
</style>
