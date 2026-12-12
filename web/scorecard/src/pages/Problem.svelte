<script lang="ts">
  import SimpleTickEditor from "@/components/tick/SimpleTickEditor.svelte";
  import TickEditor from "@/components/tick/TickEditor.svelte";
  import type { ScorecardSession } from "@/types";
  import { getProblemPoints } from "@/utils/problemPoints";
  import "@awesome.me/webawesome/dist/components/breadcrumb/breadcrumb.js";
  import "@awesome.me/webawesome/dist/components/breadcrumb-item/breadcrumb-item.js";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import "@awesome.me/webawesome/dist/components/spinner/spinner.js";
  import "@awesome.me/webawesome/dist/components/switch/switch.js";
  import type WaSwitch from "@awesome.me/webawesome/dist/components/switch/switch.js";
  import {
    CompetitionStateProvider,
    EmptyState,
    HoldColorIndicator,
    SaveIndicator,
    useEvents,
  } from "@climblive/lib/components";
  import {
    competitorResultUpdatedEventSchema,
    pointValueUpdatedEventSchema,
  } from "@climblive/lib/models";
  import {
    deleteTickMutation,
    getCompetitionQuery,
    getCompetitorQuery,
    getPointValuesByCompetitorQuery,
    getProblemsQuery,
    getTicksByCompetitorQuery,
    getTicksByProblemQuery,
    putTickMutation,
    updateCompetitorResultInQueryCache,
    updatePointValueInQueryCache,
  } from "@climblive/lib/queries";
  import { renderLabel, toastUnexpectedError } from "@climblive/lib/utils";
  import { useQueryClient } from "@tanstack/svelte-query";
  import { format } from "date-fns";
  import { getContext, onMount } from "svelte";
  import { navigate } from "svelte-routing";
  import type { Readable } from "svelte/store";

  const { problemId }: { problemId: number } = $props();
  const session = getContext<Readable<ScorecardSession>>("scorecardSession");
  const queryClient = useQueryClient();
  const { subscribeEvents, unsubscribeEvents } = useEvents();

  const competitorQuery = $derived(getCompetitorQuery($session.competitorId));
  const competitionQuery = $derived(
    getCompetitionQuery($session.competitionId),
  );
  const problemsQuery = $derived(getProblemsQuery($session.competitionId));
  const ownTicksQuery = $derived(
    getTicksByCompetitorQuery($session.competitorId),
  );
  const pointValuesQuery = $derived(
    getPointValuesByCompetitorQuery($session.competitorId),
  );
  const putTick = $derived(putTickMutation($session.competitorId));
  const deleteTick = $derived(deleteTickMutation());

  const competitor = $derived(competitorQuery.data);
  const competition = $derived(competitionQuery.data);
  const problem = $derived(
    problemsQuery.data?.find(({ id }) => id === problemId),
  );
  const tick = $derived(
    ownTicksQuery.data?.find((tick) => tick.problemId === problemId),
  );
  const ticksQuery = $derived(
    getTicksByProblemQuery(problemId, problem !== undefined),
  );
  const ticks = $derived(
    [...(ticksQuery.data ?? [])].sort(
      (a, b) => b.timestamp.getTime() - a.timestamp.getTime() || b.id - a.id,
    ),
  );
  const pointValue = $derived(
    pointValuesQuery.data?.find((value) => value.problemId === problemId),
  );
  const points = $derived(
    problem && competition?.usePoints
      ? getProblemPoints(problem, pointValue)
      : undefined,
  );
  const enableAttempts = $derived(
    !!competition &&
      (!competition.usePoints ||
        competition.maxAttempts > 0 ||
        competition.pointDeduction > 0),
  );
  let advanced = $state(false);

  const removeTick = () => {
    if (!tick) {
      return;
    }

    deleteTick.mutate(tick.id, {
      onError: () => toastUnexpectedError("Failed to remove ascent."),
    });
  };

  onMount(() => {
    window.scrollTo(0, 0);

    const subscriptionId = subscribeEvents(
      [
        {
          competitionId: $session.competitionId,
          competitorId: $session.competitorId,
          eventTypes: {
            COMPETITOR_RESULT_UPDATED: {},
            POINT_VALUE_UPDATED: {},
            ASCENT_REGISTERED: {},
            ASCENT_DEREGISTERED: {},
          },
        },
        {
          competitionId: $session.competitionId,
          eventTypes: {
            RULES_UPDATED: {},
            PROBLEM_UPDATED: {},
            PROBLEM_DELETED: {},
          },
        },
      ],
      (eventName, e) => {
        switch (eventName) {
          case "COMPETITOR_RESULT_UPDATED": {
            const event = competitorResultUpdatedEventSchema.parse(
              JSON.parse(e.data),
            );
            updateCompetitorResultInQueryCache(
              queryClient,
              event.competitorId,
              event,
            );
            break;
          }
          case "POINT_VALUE_UPDATED": {
            const event = pointValueUpdatedEventSchema.parse(
              JSON.parse(e.data),
            );
            updatePointValueInQueryCache(
              queryClient,
              event.competitorId,
              event,
            );
            break;
          }
          case "ASCENT_REGISTERED":
          case "ASCENT_DEREGISTERED":
            queryClient.invalidateQueries({ queryKey: ["ticks"] });
            break;
          case "RULES_UPDATED":
            queryClient.invalidateQueries({
              queryKey: ["competition", { id: $session.competitionId }],
            });
            break;
          case "PROBLEM_UPDATED":
          case "PROBLEM_DELETED":
            queryClient.invalidateQueries({
              queryKey: ["problems", { competitionId: $session.competitionId }],
            });
            break;
        }
      },
    );

    return () => unsubscribeEvents(subscriptionId);
  });
</script>

<main>
  <wa-breadcrumb>
    <wa-breadcrumb-item
      href={`/${$session.registrationCode}`}
      onclick={(event: MouseEvent) => {
        event.preventDefault();
        navigate(`/${$session.registrationCode}`);
      }}
    >
      <wa-icon slot="start" name="clipboard-list"></wa-icon>
      Scorecard
    </wa-breadcrumb-item>
    <wa-breadcrumb-item>
      {problem ? `Problem ${renderLabel(problem.label)}` : "Problem"}
    </wa-breadcrumb-item>
  </wa-breadcrumb>

  {#if competitorQuery.isError || competitionQuery.isError || problemsQuery.isError || ownTicksQuery.isError}
    <wa-callout variant="danger">Failed to load problem.</wa-callout>
  {:else if problemsQuery.isSuccess && !problem}
    <EmptyState
      title="Problem not found"
      description="This problem is not part of your competition."
    />
  {:else if !competitor || !competition || !problem || !ownTicksQuery.data}
    <wa-spinner label="Loading problem"></wa-spinner>
  {:else}
    <header>
      <h1>
        <HoldColorIndicator
          primary={problem.holdColorPrimary}
          secondary={problem.holdColorSecondary}
          --height="1.5rem"
          --width="1.5rem"
        />
        Problem {renderLabel(problem.label)}
      </h1>
      {#if problem.description}
        <p class="description">{problem.description}</p>
      {/if}
    </header>

    <CompetitionStateProvider
      competitionId={competition.id}
      categoryId={competitor.categoryId}
    >
      {#snippet children({ competitionState })}
        {@const disabled = ["NOT_STARTED", "ENDED"].includes(competitionState)}
        <section aria-labelledby="your-tick-heading">
          <h2 id="your-tick-heading">Your tick</h2>
          {#if disabled}
            <wa-callout variant="neutral" size="s">
              {competitionState === "NOT_STARTED"
                ? "Your category has not started yet."
                : "Ticking is closed for your category."}
            </wa-callout>
          {/if}
          {#if !enableAttempts}
            <wa-switch
              size="s"
              checked={advanced}
              disabled={putTick.isPending || deleteTick.isPending}
              onchange={(event: Event) =>
                (advanced = (event.currentTarget as WaSwitch).checked)}
            >
              Advanced ticking
            </wa-switch>
          {/if}
          <fieldset
            disabled={disabled || deleteTick.isPending}
            aria-label="Tick problem"
          >
            {#if enableAttempts || advanced}
              <TickEditor {problem} {tick} pointValue={points} {putTick} />
            {:else}
              <SimpleTickEditor
                {problem}
                {tick}
                pointValue={points}
                {putTick}
              />
            {/if}
            <div class="split">
              <span role="status">
                {#if putTick.isPending || deleteTick.isPending}
                  <wa-spinner label="Saving tick"></wa-spinner>
                {:else if putTick.isSuccess || deleteTick.isSuccess}
                  <SaveIndicator />
                {/if}
              </span>
              <wa-button
                size="s"
                appearance="plain"
                variant="danger"
                disabled={!tick || putTick.isPending}
                loading={deleteTick.isPending}
                onclick={removeTick}
              >
                <wa-icon slot="start" name="trash"></wa-icon>
                Remove tick
              </wa-button>
            </div>
          </fieldset>
        </section>
      {/snippet}
    </CompetitionStateProvider>

    <section aria-labelledby="ticks-heading">
      <div class="split">
        <h2 id="ticks-heading">All ticks</h2>
        <wa-button
          size="s"
          appearance="plain"
          loading={ticksQuery.isFetching}
          onclick={() => ticksQuery.refetch()}
        >
          <wa-icon slot="start" name="arrows-rotate"></wa-icon>
          Refresh
        </wa-button>
      </div>
      <p>All categories. Competitor names are not shown.</p>
      {#if ticksQuery.isError}
        <wa-callout variant="danger">
          Failed to load ticks. Try refreshing.
        </wa-callout>
      {:else if ticksQuery.isPending}
        <wa-spinner label="Loading ticks"></wa-spinner>
      {:else if ticks.length === 0}
        <EmptyState
          title="No ticks yet"
          description="No one has recorded a tick for this problem yet."
        />
      {:else}
        <div class="table-scroll">
          <table
            aria-label={`All ticks for problem ${renderLabel(problem.label)}`}
          >
            <thead>
              <tr>
                <th scope="col">Time</th>
                <th scope="col">Top</th>
                {#if problem.zone2Enabled}<th scope="col">Zone 2</th>{/if}
                {#if problem.zone1Enabled}<th scope="col">Zone 1</th>{/if}
                {#if enableAttempts}<th scope="col">Attempts</th>{/if}
              </tr>
            </thead>
            <tbody>
              {#each ticks as tick (tick.id)}
                <tr>
                  <td>
                    <time datetime={tick.timestamp.toISOString()}>
                      {format(tick.timestamp, "PP p")}
                    </time>
                  </td>
                  <td>
                    {tick.top
                      ? tick.attemptsTop === 1
                        ? "Flash"
                        : "Top"
                      : "—"}
                  </td>
                  {#if problem.zone2Enabled}<td>
                      {tick.zone2
                        ? enableAttempts
                          ? tick.attemptsZone2
                          : "✓"
                        : "—"}
                    </td>{/if}
                  {#if problem.zone1Enabled}<td>
                      {tick.zone1
                        ? enableAttempts
                          ? tick.attemptsZone1
                          : "✓"
                        : "—"}
                    </td>{/if}
                  {#if enableAttempts}<td>{tick.attemptsTop}</td>{/if}
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      {/if}
    </section>
  {/if}
</main>

<style>
  main,
  header,
  section,
  fieldset {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-s);
  }

  main {
    padding: var(--wa-space-m);
    gap: var(--wa-space-l);
  }

  h1,
  h2,
  p,
  fieldset {
    margin: 0;
  }

  h1 {
    display: flex;
    align-items: center;
    gap: var(--wa-space-s);
    font-size: var(--wa-font-size-xl);
  }

  h2 {
    font-size: var(--wa-font-size-l);
  }

  .description {
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }

  .split {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--wa-space-s);
  }

  .table-scroll {
    overflow-x: auto;
  }

  table {
    width: 100%;
    border-collapse: collapse;
    font-size: var(--wa-font-size-s);
    text-align: left;
  }

  th,
  td {
    padding: var(--wa-space-s);
    border-bottom: var(--wa-border-width-s) var(--wa-border-style)
      var(--wa-color-surface-border);
    white-space: nowrap;
  }
</style>
