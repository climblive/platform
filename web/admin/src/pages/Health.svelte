<script lang="ts">
  import Loader from "@/components/Loader.svelte";
  import RelativeTime from "@/components/RelativeTime.svelte";
  import StopScoreEngine from "@/components/StopScoreEngine.svelte";
  import "@awesome.me/webawesome/dist/components/badge/badge.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import {
    EmptyState,
    LabeledText,
    Table,
    type ColumnDefinition,
  } from "@climblive/lib/components";
  import type {
    Competition,
    ScoreEngineDescriptor,
    ServiceStatus,
  } from "@climblive/lib/models";
  import {
    getCompetitionsByUserQuery,
    getHealthQuery,
    getScoreEnginesQuery,
    getSelfQuery,
    getVersionQuery,
  } from "@climblive/lib/queries";
  import { Link } from "svelte-routing";

  const columns: ColumnDefinition<ServiceStatus>[] = [
    {
      mobile: true,
      render: renderStatus,
      width: "max-content",
    },
    {
      label: "Service",
      mobile: true,
      render: renderName,
      width: "1fr",
    },
    {
      label: "Last seen",
      mobile: true,
      render: renderLastSeen,
      align: "right",
      width: "max-content",
    },
  ];

  type RunningScoreEngineRow = ScoreEngineDescriptor & {
    competition: Competition | undefined;
  };

  const runningScoreEngineColumns: ColumnDefinition<RunningScoreEngineRow>[] = [
    {
      label: "ID",
      mobile: true,
      render: renderScoreEngineInstanceId,
      width: "1fr",
    },
    {
      label: "Competition",
      mobile: true,
      render: renderScoreEngineCompetition,
      width: "1fr",
    },
    {
      mobile: true,
      render: renderScoreEngineActions,
      align: "right",
      width: "max-content",
    },
  ];

  const healthQuery = $derived(getHealthQuery());
  const health = $derived(healthQuery.data);

  const versionQuery = $derived(getVersionQuery());
  const version = $derived(versionQuery.data);

  const scoreEnginesQuery = $derived(getScoreEnginesQuery());
  const scoreEngines = $derived(scoreEnginesQuery.data);

  const selfQuery = $derived(getSelfQuery());
  const competitionsQuery = $derived(
    getCompetitionsByUserQuery(selfQuery.data?.id),
  );
  const competitions = $derived(competitionsQuery.data);

  const scoreEngineRows = $derived.by(() => {
    const rows = (scoreEngines ?? []).map((engine) => ({
      ...engine,
      competition: competitions?.find(({ id }) => id === engine.competitionId),
    }));

    return rows;
  });

  const allHealthy = $derived(health?.every(({ healthy }) => healthy));
</script>

{#snippet renderStatus({ healthy }: ServiceStatus)}
  {#if healthy}
    <wa-icon name="heart-circle-check" class="healthy"></wa-icon>
  {:else}
    <wa-icon name="disease" class="unhealthy"></wa-icon>
  {/if}
{/snippet}

{#snippet renderName({ name }: ServiceStatus)}
  {name}
{/snippet}

{#snippet renderLastSeen({ checkedAt }: ServiceStatus)}
  <RelativeTime time={checkedAt} />
{/snippet}

{#snippet renderScoreEngineInstanceId({ instanceId }: RunningScoreEngineRow)}
  {instanceId}
{/snippet}

{#snippet renderScoreEngineCompetition({
  competition,
  competitionId,
}: RunningScoreEngineRow)}
  <Link to={`/admin/competitions/${competitionId}`}>
    {competition?.name}
  </Link>
{/snippet}

{#snippet renderScoreEngineActions({ instanceId }: RunningScoreEngineRow)}
  <StopScoreEngine {instanceId} />
{/snippet}

<div class="title">
  <h1>System health</h1>
  {#if version !== undefined}
    <wa-badge pill variant="neutral">{version}</wa-badge>
  {/if}
</div>

{#if health === undefined}
  <Loader />
{:else}
  {#if allHealthy}
    <wa-callout variant="success">
      <wa-icon slot="icon" name="heart-circle-check"></wa-icon>
      All services are up and running.
    </wa-callout>
  {:else}
    <wa-callout variant="danger">
      <wa-icon slot="icon" name="disease"></wa-icon>
      One or more services are down.
    </wa-callout>
  {/if}
  <Table {columns} data={health} getId={({ name }) => name}></Table>

  <h2>Running score engines</h2>
  {#if competitions === undefined || scoreEngines === undefined}
    <Loader />
  {:else if scoreEngineRows.length === 0}
    <EmptyState
      title="No score engines are running"
      description="Refresh the page to check for new score engines."
    ></EmptyState>
  {:else}
    <Table
      columns={runningScoreEngineColumns}
      data={scoreEngineRows}
      getId={({ instanceId }) => instanceId}
    ></Table>
  {/if}

  <h2>System info</h2>
  <LabeledText label="Version">{version}</LabeledText>
{/if}

<style>
  .title {
    display: flex;
    align-items: start;
    gap: var(--wa-space-m);
    margin-block: var(--wa-space-l);

    & h1 {
      margin-block: 0;
    }

    & wa-badge {
      font-size: var(--wa-font-size-3xs);
    }
  }

  .healthy {
    color: var(--wa-color-success);
  }

  .unhealthy {
    color: var(--wa-color-danger);
  }

  wa-callout {
    margin-block-end: var(--wa-space-m);
  }

  h2 {
    margin-block-start: var(--wa-space-xl);
  }
</style>
