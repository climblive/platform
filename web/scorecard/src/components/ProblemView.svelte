<script lang="ts">
  import {
    HoldColorIndicator,
    ProblemDescription,
    Score,
  } from "@climblive/lib/components";
  import type { PointValue, Problem, Tick } from "@climblive/lib/models";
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
    pointsUnavailableLabel: string;
    enableAttempts: boolean;
  }

  const {
    problem,
    tick,
    disabled,
    counted,
    enablePoints,
    pointsUnavailableLabel,
    enableAttempts,
  }: Props = $props();
</script>

<section
  data-ticked={!!tick}
  data-flashed={tick?.attemptsTop === 1}
  aria-label={`Problem ${problem.number}`}
>
  <HoldColorIndicator
    primary={problem.holdColorPrimary}
    secondary={problem.holdColorSecondary}
    --height="1.25rem"
    --width="1.25rem"
  />
  <span class="number">#{problem.number}</span>
  <span class="points">
    {#if enablePoints && problem.pointValue}
      <span class="top">
        <Score
          value={problem.pointValue.top + "p"}
          compactThreshold={problem.pointValue.flashBonus > 0 ? 999 : 9_999_999}
          animate
        />
        {#if problem.pointValue.flashBonus > 0}
          <span class="flash">
            +
            <Score
              value={problem.pointValue.flashBonus + "p"}
              compactThreshold={999}
              animate
            />
          </span>
        {/if}
      </span>
    {:else if enablePoints}
      <span class="points-pending">{pointsUnavailableLabel}</span>
    {/if}

    {#if problem.description}
      <ProblemDescription
        description={problem.description}
        number={problem.number}
      />
    {/if}
  </span>
  <div class="score" class:uncounted={!counted}>
    {#if enablePoints && tick && problem.pointValue?.current !== undefined}
      <Score
        value={problem.pointValue.current + "p"}
        prefix={counted ? "+" : undefined}
        compactThreshold={9_999}
        animate={counted}
      />
    {:else if !enablePoints && tick?.top}
      +1t
    {:else if !enablePoints && tick?.zone2 && problem.zone2Enabled}
      +1z₂
    {:else if !enablePoints && tick?.zone1 && problem.zone1Enabled}
      +1z₁
    {/if}
  </div>

  <TickDialog
    {problem}
    {tick}
    {disabled}
    pointValue={problem.pointValue}
    {enableAttempts}
    {enablePoints}
  />
</section>

<style>
  section {
    height: 3rem;
    background-color: var(--wa-color-surface-raised);
    border-radius: var(--wa-border-radius-m);
    border: var(--wa-border-width-s) var(--wa-border-style)
      var(--wa-color-surface-border);
    padding-inline-start: var(--wa-space-s);
    padding-inline-end: var(--wa-space-xs);

    display: grid;
    grid-template-columns: max-content max-content 1fr 1fr 2.5rem;
    grid-column: 1 / -1;
    gap: var(--wa-space-xs);
    align-items: center;
    justify-items: end;
  }

  @supports (grid-template-columns: subgrid) {
    section {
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
    margin-right: auto;
    white-space: nowrap;
    display: flex;
    align-items: center;
    gap: var(--wa-space-2xs);

    & .top {
      white-space: nowrap;
    }

    & .flash {
      font-size: var(--wa-font-size-s);
    }

    & .points-pending {
      max-inline-size: 8rem;
      white-space: normal;
      font-size: var(--wa-font-size-2xs);
      line-height: var(--wa-line-height-condensed);
      color: var(--wa-color-text-quiet);
    }
  }

  .score {
    text-align: right;
    white-space: nowrap;
    font-weight: var(--wa-font-weight-semibold);

    &.uncounted {
      opacity: 0.3;
      text-decoration: line-through;
    }
  }
</style>
