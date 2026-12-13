<script lang="ts">
  import Loader from "@/components/Loader.svelte";
  import { type WaSelectEvent } from "@awesome.me/webawesome";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import WaDropdownItem from "@awesome.me/webawesome/dist/components/dropdown-item/dropdown-item.js";
  import "@awesome.me/webawesome/dist/components/dropdown/dropdown.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import "@awesome.me/webawesome/dist/components/tooltip/tooltip.js";
  import {
    EmptyState,
    HoldColorIndicator,
    ProblemDescription,
    Table,
    type ColumnDefinition,
  } from "@climblive/lib/components";
  import { type Problem, type ProblemID } from "@climblive/lib/models";
  import {
    getCompetitionQuery,
    getCompetitionsByUserQuery,
    getProblemsQuery,
    getSelfQuery,
    getTicksByCompetitionQuery,
  } from "@climblive/lib/queries";
  import {
    compareLabels,
    isDefined,
    localizedPointsValue,
    renderLabel,
  } from "@climblive/lib/utils";
  import { navigate } from "svelte-routing";
  import CopyProblems from "./CopyProblems.svelte";
  import DeleteProblem from "./DeleteProblem.svelte";

  const maxProblems = 100;
  const createButtonId = $props.id();

  interface Props {
    competitionId: number;
    organizerId: number;
    tableLimit: number | undefined;
  }

  let { competitionId, organizerId, ...props }: Props = $props();
  let tableLimit = $state<number | undefined>(props.tableLimit);

  let copyProblemsOpen = $state(false);

  const problemsQuery = $derived(getProblemsQuery(competitionId));
  const ticksQuery = $derived(getTicksByCompetitionQuery(competitionId));
  const competitionQuery = $derived(getCompetitionQuery(competitionId));
  const selfQuery = $derived(getSelfQuery());
  const competitionsQuery = $derived(
    getCompetitionsByUserQuery(selfQuery.data?.id),
  );

  const ascentsByProblem = $derived.by(() => {
    const ascentsByProblem = new Map<ProblemID, number>();

    if (ticksQuery.data === undefined) {
      return ascentsByProblem;
    }

    for (const { problemId } of ticksQuery.data) {
      const ascents = ascentsByProblem.get(problemId);

      if (ascents !== undefined) {
        ascentsByProblem.set(problemId, ascents + 1);
      } else {
        ascentsByProblem.set(problemId, 1);
      }
    }

    return ascentsByProblem;
  });

  const competitions = $derived(
    competitionsQuery.data?.filter(
      ({ ownership }) => ownership.organizerId === organizerId,
    ),
  );
  const competition = $derived(competitionQuery.data);

  const limitReached = $derived(
    problemsQuery.data !== undefined &&
      problemsQuery.data.length >= maxProblems,
  );

  type ProblemWithAscents = Problem & { ascents: number };

  const sortedProblemsWithAscents = $derived.by(() => {
    if (problemsQuery.data === undefined) {
      return undefined;
    }

    const problems = problemsQuery.data.map<ProblemWithAscents>((problem) => ({
      ...problem,
      ascents: ascentsByProblem.get(problem.id) ?? 0,
    }));

    return problems?.sort((p1, p2) => compareLabels(p1.label, p2.label));
  });

  const showAll = () => {
    tableLimit = undefined;
  };

  const columns = $derived.by<ColumnDefinition<ProblemWithAscents>[]>(() => {
    const columns: ColumnDefinition<ProblemWithAscents>[] = [
      {
        label: "Number",
        mobile: true,
        render: renderNumberAndColor,
        width: "minmax(max-content, 3fr)",
      },
      {
        label: "Zones",
        mobile: false,
        render: renderZones,
        width: "max-content",
      },
    ];

    if (competition?.usePoints) {
      columns.push({
        label: "Points",
        mobile: true,
        render: renderPoints,
        width: "max-content",
      });
      columns.push({
        label: "Flash bonus",
        mobile: false,
        render: renderFlashBonus,
        width: "max-content",
      });
    }

    columns.push({
      mobile: true,
      render: renderControls,
      align: "right",
      width: "max-content",
    });

    return columns;
  });
</script>

{#snippet renderNumberAndColor(problem: Problem)}
  <div class="number">
    <HoldColorIndicator
      --height="1.25rem"
      --width="1.25rem"
      primary={problem.holdColorPrimary}
      secondary={problem.holdColorSecondary}
    />
    {renderLabel(problem.label)}
    {#if problem.description}
      <ProblemDescription
        description={problem.description}
        label={problem.label}
      />
    {/if}
  </div>
{/snippet}

{#snippet renderPoints(
  { pointsZone1, pointsZone2, pointsTop, flashBonus }: ProblemWithAscents,
  mobile: boolean,
)}
  {@const values = [pointsZone1, pointsZone2, pointsTop].filter(isDefined)}

  {#if mobile}
    {@const min = Math.min(...values)}
    {@const max = Math.max(...values)}
    {@const uniquePoints = [
      ...new Set([min, max + (flashBonus ?? 0)]),
    ].toSorted((p1, p2) => p1 - p2)}

    {uniquePoints.map((p) => localizedPointsValue(p, 9_999)).join(" - ")}
  {:else}
    {values.map((p) => localizedPointsValue(p)).join(" / ")}
  {/if}
{/snippet}

{#snippet renderFlashBonus({ flashBonus }: ProblemWithAscents)}
  {#if flashBonus}
    +{localizedPointsValue(flashBonus)}
  {:else}
    -
  {/if}
{/snippet}

{#snippet renderZones({ zone1Enabled, zone2Enabled }: ProblemWithAscents)}
  {#if zone1Enabled && zone2Enabled}
    Z1 + Z2
  {:else if zone1Enabled}
    Z1
  {:else}
    -
  {/if}
{/snippet}

{#snippet renderControls({ id }: ProblemWithAscents)}
  <DeleteProblem problemId={id}>
    {#snippet children({ deleteProblem })}
      <wa-dropdown
        onwa-select={(event: WaSelectEvent) => {
          if ((event.detail.item as WaDropdownItem).value === "delete") {
            deleteProblem();
          } else if ((event.detail.item as WaDropdownItem).value === "print") {
            window.open(
              `/admin/competitions/${competitionId}/problems/print?problem=${id}`,
              "_blank",
              "noopener,noreferrer",
            );
          } else {
            navigate(`/admin/problems/${id}/edit`);
          }
        }}
      >
        <wa-button slot="trigger" size="s" appearance="plain">
          <wa-icon name="ellipsis-vertical" label="Actions"></wa-icon>
        </wa-button>
        <wa-dropdown-item value="edit">
          <wa-icon slot="icon" name="pencil"></wa-icon>
          Edit
        </wa-dropdown-item>
        <wa-dropdown-item value="print">
          <wa-icon slot="icon" name="print"></wa-icon>
          Print label
        </wa-dropdown-item>
        <wa-dropdown-item value="delete" variant="danger">
          <wa-icon slot="icon" name="trash"></wa-icon>
          Delete
        </wa-dropdown-item>
      </wa-dropdown>
    {/snippet}
  </DeleteProblem>
{/snippet}

{#snippet createButton()}
  <wa-button
    id={createButtonId}
    variant="neutral"
    appearance="accent"
    disabled={limitReached}
    onclick={() => navigate(`competitions/${competitionId}/new-problem`)}
  >
    Create problem
  </wa-button>
  {#if limitReached}
    <wa-tooltip for={createButtonId} placement="top-start">
      Limit of {maxProblems} problems per competition reached.
    </wa-tooltip>
  {/if}
{/snippet}

<p class="copy">
  Problems refer to the boulder problems that the competitors will attempt
  during the competition.
</p>

<section>
  {#if sortedProblemsWithAscents === undefined}
    <Loader />
  {:else if sortedProblemsWithAscents.length > 0}
    <div class="actions">
      {@render createButton()}
      <wa-button
        appearance="outlined"
        variant="neutral"
        href={`/admin/competitions/${competitionId}/problems/print`}
        target="_blank"
        rel="noopener noreferrer"
      >
        <wa-icon slot="start" name="print"></wa-icon>
        Print labels
      </wa-button>
    </div>
    <Table
      {columns}
      data={tableLimit
        ? sortedProblemsWithAscents.slice(0, tableLimit)
        : sortedProblemsWithAscents}
      getId={({ id }) => id}
    ></Table>
  {:else}
    <EmptyState
      title="No problems yet"
      description="Add problems that the competitors will attempt during the competition."
    >
      {#snippet actions()}
        <div class="actions">
          {@render createButton()}

          {#if competitions && competitions.length > 1}
            <wa-button
              onclick={() => {
                copyProblemsOpen = true;
              }}
              appearance="outlined"
              variant="neutral"
            >
              Copy from another competition
              <wa-icon name="copy" slot="start"></wa-icon>
            </wa-button>
          {/if}
        </div>
      {/snippet}
    </EmptyState>
  {/if}

  {#if sortedProblemsWithAscents !== undefined && tableLimit !== undefined && tableLimit < sortedProblemsWithAscents.length}
    <wa-button class="show-more" appearance="plain" onclick={showAll}>
      Show all
    </wa-button>
  {/if}
</section>

<CopyProblems {organizerId} {competitionId} bind:open={copyProblemsOpen} />

<style>
  .number {
    display: flex;
    align-items: center;
    gap: var(--wa-space-s);
  }

  section {
    display: flex;
    flex-direction: column;
    align-items: start;
    gap: var(--wa-space-m);
  }

  wa-button.show-more {
    align-self: center;
  }

  .copy {
    color: var(--wa-color-text-quiet);
  }

  .actions {
    display: flex;
    gap: var(--wa-space-xs);
    flex-wrap: wrap;
    justify-content: center;
  }
</style>
