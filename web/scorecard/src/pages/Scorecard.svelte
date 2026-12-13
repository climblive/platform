<script lang="ts">
  import CompetitionInfo from "@/components/CompetitionInfo.svelte";
  import GracePeriodCallout from "@/components/GracePeriodCallout.svelte";
  import Header from "@/components/Header.svelte";
  import ProblemView from "@/components/ProblemView.svelte";
  import Summary from "@/components/Summary.svelte";
  import type { ScorecardSession } from "@/types";
  import { getProblemPoints } from "@/utils/problemPoints";
  import type { WaTabShowEvent } from "@awesome.me/webawesome";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import type WaDialog from "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import "@awesome.me/webawesome/dist/components/tab-group/tab-group.js";
  import type WaTabGroup from "@awesome.me/webawesome/dist/components/tab-group/tab-group.js";
  import "@awesome.me/webawesome/dist/components/tab-panel/tab-panel.js";
  import "@awesome.me/webawesome/dist/components/tab/tab.js";
  import {
    CompetitionStateProvider,
    EmptyState,
    ResultList,
    ScoreboardProvider,
    SplashScreen,
    useEvents,
  } from "@climblive/lib/components";
  import {
    ascentDeregisteredEventSchema,
    ascentRegisteredEventSchema,
    competitorPublicInfoUpdatedEventSchema,
    competitorResultUpdatedEventSchema,
    NO_SCORE,
    pointValueUpdatedEventSchema,
    raffleWinnerDrawnEventSchema,
    rulesUpdatedEventSchema,
    type EventFilter,
    type PointValue,
    type Problem,
    type Tick,
    type TickID,
  } from "@climblive/lib/models";
  import {
    getCategoriesQuery,
    getCompetitorQuery,
    getCompetitionQuery,
    getPointValuesByCompetitorQuery,
    getProblemsQuery,
    getTicksByCompetitorQuery,
    refetchProblems,
    removeTickFromQueryCache,
    updateCompetitorPublicInfoInQueryCache,
    updateCompetitorResultInQueryCache,
    updatePointValueInQueryCache,
    updateRulesInQueryCache,
    updateTickInQueryCache,
  } from "@climblive/lib/queries";
  import { compareLabels, roundPoints } from "@climblive/lib/utils";
  import { useQueryClient } from "@tanstack/svelte-query";
  import { getContext, onDestroy, onMount } from "svelte";
  import { type Readable } from "svelte/store";

  const session = getContext<Readable<ScorecardSession>>("scorecardSession");

  const queryClient = useQueryClient();
  const { subscribeEvents, unsubscribeEvents } = useEvents();

  const competitorQuery = $derived(getCompetitorQuery($session.competitorId));
  const competitionQuery = $derived(
    getCompetitionQuery($session.competitionId),
  );
  const categoriesQuery = $derived(getCategoriesQuery($session.competitionId));
  const ticksQuery = $derived(getTicksByCompetitorQuery($session.competitorId));
  const pointValuesQuery = $derived(
    getPointValuesByCompetitorQuery($session.competitorId),
  );

  let resultsConnected = $state(false);
  let tabGroup: WaTabGroup | undefined = $state();
  let raffleWinnerDialog: WaDialog | undefined = $state();
  let subscriptionId: symbol | undefined;

  let competitor = $derived(competitorQuery.data);
  const score = $derived(competitor?.result?.score ?? NO_SCORE);
  const placement = $derived(competitor?.result?.placement);
  const finalist = $derived(competitor?.result?.finalist ?? false);
  let competition = $derived(competitionQuery.data);
  let categories = $derived(categoriesQuery.data);
  let ticks = $derived(ticksQuery.data);
  let selectedCategory = $derived(
    categories?.find(({ id }) => id === competitor?.categoryId),
  );
  let startTime = $derived(
    selectedCategory?.timeBegin ?? new Date(8640000000000000),
  );
  let endTime = $derived(
    selectedCategory?.timeEnd ?? new Date(-8640000000000000),
  );

  const problemsQuery = $derived(getProblemsQuery($session.competitionId));

  let problems = $derived(problemsQuery?.data);
  let pointValues = $derived(pointValuesQuery.data);

  const pointValueByProblemId = $derived(
    new Map(
      (pointValues ?? []).map((pointValue) => [
        pointValue.problemId,
        pointValue,
      ]),
    ),
  );

  type ScorecardProblem = Problem & {
    pointValue?: PointValue;
  };

  let orderProblemsBy = $state<"number" | "points">("number");
  let sortDirection = $state<"asc" | "desc">("asc");
  let pointValueSnapshot = $state(new Map<number, number>());

  const getMaxProblemPoints = (problem: Problem, pointValue?: PointValue) => {
    const points = getProblemPoints(problem, pointValue);

    return Math.max(
      points.zone1,
      points.zone2,
      roundPoints(points.top + points.flashBonus),
    );
  };

  const createPointValueSnapshot = () =>
    new Map(
      (problems ?? []).map((problem) => [
        problem.id,
        getMaxProblemPoints(problem, pointValueByProblemId.get(problem.id)),
      ]),
    );

  const problemsInOrder = $derived.by(() => {
    const clonedProblems = [...(problems ?? [])];

    switch (orderProblemsBy) {
      case "number":
        clonedProblems.sort((p1, p2) => compareLabels(p1.label, p2.label));

        break;
      case "points":
        clonedProblems.sort((p1, p2) => {
          const p1Max =
            pointValueSnapshot.get(p1.id) ?? getMaxProblemPoints(p1);
          const p2Max =
            pointValueSnapshot.get(p2.id) ?? getMaxProblemPoints(p2);

          if (p1Max === p2Max) {
            return compareLabels(p1.label, p2.label);
          }

          return p1Max - p2Max;
        });

        break;
    }

    if (sortDirection === "desc") {
      clonedProblems.reverse();
    }

    return clonedProblems;
  });

  const sortedProblems = $derived<ScorecardProblem[]>(
    problemsInOrder.map((problem) => ({
      ...problem,
      pointValue: pointValueByProblemId.get(problem.id),
    })),
  );

  let numberSortIcon = $derived(
    orderProblemsBy === "number" && sortDirection === "desc"
      ? "arrow-up-9-1"
      : "arrow-down-1-9",
  );

  let numberSortLabel = $derived(
    orderProblemsBy === "number" && sortDirection === "desc"
      ? "Sort by number descending"
      : "Sort by number ascending",
  );

  let pointsSortIcon = $derived(
    orderProblemsBy === "points" && sortDirection === "desc"
      ? "arrow-down-wide-short"
      : "arrow-up-short-wide",
  );

  let pointsSortLabel = $derived(
    orderProblemsBy === "points" && sortDirection === "desc"
      ? "Sort by points descending"
      : "Sort by points ascending",
  );

  const countedTickIds = $derived.by<Set<TickID>>(() => {
    const limit = competition?.qualifyingProblems;

    if (!limit || !ticks || !problems) {
      return new Set<TickID>();
    }

    const ticksWithScore = ticks.map((tick) => {
      return {
        tick,
        pointValue: pointValueByProblemId.get(tick.problemId)?.current ?? 0,
      };
    });

    ticksWithScore.sort((a, b) => {
      if (b.pointValue !== a.pointValue) {
        return b.pointValue - a.pointValue;
      }

      return a.tick.timestamp.getTime() - b.tick.timestamp.getTime();
    });

    return new Set<TickID>(
      ticksWithScore.slice(0, limit).map(({ tick }) => tick.id),
    );
  });

  const handleShowTab = ({ detail }: WaTabShowEvent) => {
    if (detail.name === "results") {
      resultsConnected = true;
    } else if (detail.name === "scorecard") {
      window.scrollTo(0, 0);
    }
  };

  const handleVisibilityChange = () => {
    switch (document.visibilityState) {
      case "hidden":
        tearDown();
        break;
      case "visible":
        startEventSubscription();
        break;
    }
  };

  const startEventSubscription = () => {
    if (subscriptionId !== undefined) {
      return;
    }

    const filters: EventFilter[] = [
      {
        competitionId: $session.competitionId,
        competitorId: $session.competitorId,
        eventTypes: {
          COMPETITOR_PUBLIC_INFO_UPDATED: {},
          COMPETITOR_RESULT_UPDATED: {},
          ASCENT_REGISTERED: {},
          ASCENT_DEREGISTERED: {},
          POINT_VALUE_UPDATED: {},
          RAFFLE_WINNER_DRAWN: {},
        },
      },
      {
        competitionId: $session.competitionId,
        eventTypes: {
          RULES_UPDATED: {},
          PROBLEM_ADDED: {},
          PROBLEM_UPDATED: {},
          PROBLEM_DELETED: {},
        },
      },
    ];

    subscriptionId = subscribeEvents(filters, (eventName, e) => {
      switch (eventName) {
        case "COMPETITOR_PUBLIC_INFO_UPDATED":
          {
            const event = competitorPublicInfoUpdatedEventSchema.parse(
              JSON.parse(e.data),
            );

            if (event.competitorId !== competitor?.id) {
              return;
            }

            updateCompetitorPublicInfoInQueryCache(
              queryClient,
              event.competitorId,
              {
                categoryId: event.categoryId,
                name: event.name,
                withdrawnFromFinals: event.withdrawnFromFinals,
                disqualified: event.disqualified,
                scrubbedAt: event.scrubbedAt,
              },
            );
          }
          break;
        case "COMPETITOR_RESULT_UPDATED":
          {
            const event = competitorResultUpdatedEventSchema.parse(
              JSON.parse(e.data),
            );

            if (event.competitorId === competitor?.id) {
              updateCompetitorResultInQueryCache(
                queryClient,
                event.competitorId,
                {
                  competitorId: event.competitorId,
                  timestamp: event.timestamp,
                  score: event.score,
                  placement: event.placement,
                  rankOrder: event.rankOrder,
                  finalist: event.finalist,
                },
              );
            }
          }
          break;
        case "ASCENT_REGISTERED":
          {
            const event = ascentRegisteredEventSchema.parse(JSON.parse(e.data));

            if (event.competitorId !== competitor?.id) {
              return;
            }

            const newTick: Tick = {
              id: event.tickId,
              timestamp: event.timestamp,
              revision: event.revision,
              problemId: event.problemId,
              zone1: event.zone1,
              attemptsZone1: event.attemptsZone1,
              zone2: event.zone2,
              attemptsZone2: event.attemptsZone2,
              top: event.top,
              attemptsTop: event.attemptsTop,
            };

            updateTickInQueryCache(queryClient, $session.competitorId, newTick);
          }
          break;
        case "ASCENT_DEREGISTERED":
          {
            const event = ascentDeregisteredEventSchema.parse(
              JSON.parse(e.data),
            );

            if (event.competitorId !== competitor?.id) {
              return;
            }

            removeTickFromQueryCache(queryClient, event.tickId);
          }
          break;
        case "POINT_VALUE_UPDATED":
          {
            const event = pointValueUpdatedEventSchema.parse(
              JSON.parse(e.data),
            );

            if (event.competitorId !== competitor?.id) {
              return;
            }

            updatePointValueInQueryCache(
              queryClient,
              event.competitorId,
              event,
            );
          }
          break;
        case "RAFFLE_WINNER_DRAWN":
          {
            const event = raffleWinnerDrawnEventSchema.parse(
              JSON.parse(e.data),
            );

            if (event.competitorId === competitor?.id && raffleWinnerDialog) {
              raffleWinnerDialog.open = true;
            }
          }
          break;
        case "RULES_UPDATED":
          {
            const event = rulesUpdatedEventSchema.parse(JSON.parse(e.data));

            if (event.competitionId !== $session.competitionId) {
              return;
            }

            updateRulesInQueryCache(queryClient, event.competitionId, event);
          }
          break;
        case "PROBLEM_ADDED":
        case "PROBLEM_UPDATED":
        case "PROBLEM_DELETED":
          refetchProblems(queryClient, $session.competitionId);
          break;
      }
    });
  };

  const tearDown = () => {
    resultsConnected = false;
    tabGroup?.setAttribute("active", "scorecard");

    if (subscriptionId !== undefined) {
      unsubscribeEvents(subscriptionId);
      subscriptionId = undefined;
    }
  };

  onMount(() => {
    startEventSubscription();
  });

  onDestroy(() => {
    tearDown();
  });

  let showSplash = $state(true);
  const linkedProblemId = Number(
    new URLSearchParams(location.search).get("problem"),
  );
</script>

<svelte:window onvisibilitychange={handleVisibilityChange} />

{#if showSplash || !competitor || !competition || !categories || !problems || !ticks || !selectedCategory}
  <SplashScreen onComplete={() => (showSplash = false)} />
{:else}
  <CompetitionStateProvider
    competitionId={$session.competitionId}
    categoryId={competitor?.categoryId}
  >
    {#snippet children({ competitionState, gracePeriodEndTime })}
      <main>
        <div class="sticky">
          <Header
            registrationCode={$session.registrationCode}
            competitionName={competition.name}
            categoryName={selectedCategory?.name}
            competitorId={competitor.id}
            competitorName={competitor.name}
            competitorScrubbedAt={competitor.scrubbedAt}
          />
        </div>
        <wa-tab-group bind:this={tabGroup} onwa-tab-show={handleShowTab}>
          <wa-tab slot="nav" panel="scorecard">Scorecard</wa-tab>
          <wa-tab slot="nav" panel="results">Results</wa-tab>
          <wa-tab slot="nav" panel="info">Info</wa-tab>

          <wa-tab-panel name="scorecard">
            <Summary
              ticks={ticks ?? []}
              problems={problems ?? []}
              {score}
              {placement}
              {finalist}
              disqualified={competitor.disqualified}
              {competitionState}
              {startTime}
              {endTime}
            />
            {#if competitionState === "GRACE_PERIOD" && gracePeriodEndTime}
              <GracePeriodCallout endTime={gracePeriodEndTime} />
            {/if}
            <div class="sort-buttons">
              <button
                class="sort-btn"
                class:active={orderProblemsBy === "number"}
                onclick={() => {
                  if (orderProblemsBy === "number") {
                    sortDirection = sortDirection === "asc" ? "desc" : "asc";
                  } else {
                    sortDirection = "asc";
                    orderProblemsBy = "number";
                  }
                }}
                disabled={problems === undefined || problems.length === 0}
                aria-label="Sort problems by number"
              >
                <wa-icon name={numberSortIcon} label={numberSortLabel}
                ></wa-icon>
                Num
              </button>
              <button
                class="sort-btn"
                class:active={orderProblemsBy === "points"}
                onclick={() => {
                  pointValueSnapshot = createPointValueSnapshot();

                  if (orderProblemsBy === "points") {
                    sortDirection = sortDirection === "asc" ? "desc" : "asc";
                  } else {
                    sortDirection = "asc";
                    orderProblemsBy = "points";
                  }
                }}
                disabled={problems === undefined || problems.length === 0}
                aria-label="Sort problems by points"
              >
                <wa-icon name={pointsSortIcon} label={pointsSortLabel}
                ></wa-icon>
                Pts
              </button>
            </div>
            {#if linkedProblemId && !problems.some(({ id }) => id === linkedProblemId)}
              <p>The problem on this label is no longer available.</p>
            {/if}
            {#if sortedProblems.length === 0}
              <EmptyState
                title="No problems"
                description="The organizer has not added any problems to this competition yet."
              />
            {:else}
              <div class="problems-list">
                {#each sortedProblems as problem (problem.id)}
                  {@const tick = ticks.find(
                    ({ problemId }) => problemId === problem.id,
                  )}
                  <ProblemView
                    {problem}
                    {tick}
                    autoOpen={problem.id === linkedProblemId}
                    disabled={["NOT_STARTED", "ENDED"].includes(
                      competitionState,
                    )}
                    counted={competition.qualifyingProblems === 0 ||
                      (!!tick && countedTickIds.has(tick.id))}
                    enablePoints={competition.usePoints}
                    enableAttempts={!competition.usePoints ||
                      competition.maxAttempts > 0 ||
                      competition.pointDeduction > 0}
                  />
                {/each}
              </div>
            {/if}
          </wa-tab-panel>
          <wa-tab-panel name="results">
            {#if resultsConnected}
              <ScoreboardProvider
                competitionId={$session.competitionId}
                hideDisqualified
              >
                {#snippet children({ scoreboard, loading })}
                  <ResultList
                    categoryId={selectedCategory.id}
                    {scoreboard}
                    {loading}
                    highlightedCompetitorId={competitor.id}
                    autoScroll
                  />
                {/snippet}
              </ScoreboardProvider>
            {/if}
          </wa-tab-panel>
          <wa-tab-panel name="info">
            <CompetitionInfo
              {competition}
              problems={sortedProblems}
              {categories}
            />
          </wa-tab-panel>
        </wa-tab-group>
      </main>
    {/snippet}
  </CompetitionStateProvider>
{/if}

<wa-dialog
  bind:this={raffleWinnerDialog}
  without-header
  class="raffle-winner-dialog"
>
  <h2>Congratulations!</h2>
  <p>You just won a prize in a raffle!</p>
  <wa-button
    slot="footer"
    variant="success"
    appearance="accent"
    size="s"
    onclick={() => {
      if (raffleWinnerDialog) {
        raffleWinnerDialog.open = false;
      }
    }}
  >
    Awesome!
    <wa-icon slot="start" name="gift"></wa-icon>
  </wa-button>
</wa-dialog>

<style>
  wa-tab-panel::part(base) {
    padding-top: var(--wa-space-m);
    padding-bottom: 0;
  }

  main {
    --header-height: 7.5rem;

    height: 100%;
    display: flex;
    flex-direction: column;
  }

  .sticky {
    position: sticky;
    top: 0;
    left: 0;
    right: 0;
    z-index: 10;
    background-color: var(--wa-color-surface-default);
    padding: 0 var(--wa-space-m);
    height: var(--header-height);
  }

  wa-tab-group {
    padding-inline: var(--wa-space-m);
    padding-bottom: var(--wa-space-m);
  }

  wa-tab-group::part(nav) {
    position: sticky;
    top: var(--header-height);
    z-index: 10;
    background-color: var(--wa-color-surface-default);
  }

  wa-tab-panel[name="scorecard"]::part(base) {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-xs);
  }

  .sort-buttons {
    display: flex;
    margin-inline-start: auto;
  }

  .sort-btn {
    display: inline-flex;
    align-items: center;
    gap: var(--wa-space-3xs);
    font-size: var(--wa-font-size-2xs);
    font-weight: var(--wa-font-weight-semibold);
    padding: var(--wa-space-2xs) var(--wa-space-xs);
    border: none;
    border-radius: var(--wa-border-radius-m);
    background: transparent;
    color: var(--wa-color-text-quiet);
    cursor: pointer;
  }

  .sort-btn.active {
    color: var(--wa-color-text-link);
  }

  .sort-btn:disabled {
    opacity: 0.5;
    cursor: default;
  }

  .problems-list {
    display: grid;
    grid-template-columns: max-content max-content 1fr 1fr 2.5rem;
    gap: var(--wa-space-xs);
  }

  .raffle-winner-dialog {
    &::part(body) {
      text-align: center;
    }

    & wa-button {
      width: 100%;
    }
  }
</style>
