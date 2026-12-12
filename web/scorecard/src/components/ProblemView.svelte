<script lang="ts">
  import { getProblemPoints } from "@/utils/problemPoints";
  import { HoldColorIndicator, Score } from "@climblive/lib/components";
  import type { PointValue, Problem, Tick } from "@climblive/lib/models";
  import { renderLabel } from "@climblive/lib/utils";
  import { link } from "svelte-routing";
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
    href: string;
  }

  const {
    problem,
    tick,
    disabled,
    counted,
    enablePoints,
    enableAttempts,
    href,
  }: Props = $props();

  const points = $derived(getProblemPoints(problem, problem.pointValue));
</script>

<section
  data-ticked={!!tick}
  data-flashed={tick?.attemptsTop === 1}
  aria-label={`Problem ${problem.label}`}
>
  <a
    class="problem-link"
    {href}
    use:link
    aria-label={`View problem ${renderLabel(problem.label)}`}
  >
    <HoldColorIndicator
      primary={problem.holdColorPrimary}
      secondary={problem.holdColorSecondary}
      --height="1.25rem"
      --width="1.25rem"
    />
    <span class="number">{renderLabel(problem.label)}</span>
    <span class="points">
      {#if enablePoints}
        <span class="top">
          <Score
            value={points.top + "p"}
            compactThreshold={points.flashBonus > 0 ? 999 : 9_999_999}
          />
          {#if points.flashBonus > 0}
            <span class="flash">
              +
              <Score value={points.flashBonus + "p"} compactThreshold={999} />
            </span>
          {/if}
        </span>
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
  </a>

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

  .problem-link {
    display: grid;
    grid-template-columns: max-content max-content 1fr 1fr;
    grid-column: 1 / -2;
    gap: var(--wa-space-xs);
    align-items: center;
    height: 100%;
    width: 100%;
    color: inherit;
  }

  @supports (grid-template-columns: subgrid) {
    section,
    .problem-link {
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
