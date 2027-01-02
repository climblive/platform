<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import { CompetitorName, Breadcrumbs } from "@climblive/lib/components";
  import { navigate } from "svelte-routing";
  import { getContext, onMount, type Snippet } from "svelte";
  import type { Writable } from "svelte/store";

  const headerActions = getContext<Writable<Snippet | undefined>>(
    "scorecardHeaderActions",
  );
  onMount(() => {
    headerActions.set(actions);
    return () =>
      headerActions.update((current) =>
        current === actions ? undefined : current,
      );
  });

  interface Props {
    competitionId: string;
    competitionName: string;
    categoryName: string | undefined;
    competitorId: number;
    competitorName: string | undefined;
    competitorScrubbedAt: Date | undefined;
  }

  const {
    competitionId,
    competitionName,
    categoryName,
    competitorId,
    competitorName,
    competitorScrubbedAt,
  }: Props = $props();

  function shareScoreboard() {
    navigator
      .share({
        title: competitionName,
        text: `Follow my results in ${competitionName}!`,
        url: `${location.origin}/scoreboard/${competitionId}`,
      })
      .catch(() => {});
  }
</script>

{#snippet actions()}
  {#if typeof navigator.share === "function"}
    <wa-button size="s" appearance="plain" onclick={shareScoreboard}>
      <wa-icon name="share-nodes" label="Share scoreboard"></wa-icon>
    </wa-button>
  {/if}
  <wa-button
    size="s"
    onclick={() => navigate(`/scorecards/${competitorId}/edit`)}
    appearance="plain"
  >
    <wa-icon name="gear" label="Edit profile"></wa-icon>
  </wa-button>
{/snippet}

<header>
  <Breadcrumbs
    items={[{ label: "Scorecards", href: "/" }, { label: "Scorecard" }]}
  />
  <h2>
    <CompetitorName
      id={competitorId}
      name={competitorName}
      scrubbedAt={competitorScrubbedAt}
      withTooltip
    />
  </h2>
  {#if categoryName}<p>{categoryName}</p>{/if}
</header>

<style>
  header {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-3xs);
    padding-block: var(--wa-space-xs);
  }

  h2 {
    margin: var(--wa-space-2xs) 0 0;
    font-size: var(--wa-font-size-xl);
    font-weight: var(--wa-font-weight-bold);
    line-height: 1.4;
    overflow-wrap: anywhere;
  }

  p {
    margin: 0;
    font-size: var(--wa-font-size-m);
    color: var(--wa-color-text-quiet);
    line-height: 1.4;
    overflow-wrap: anywhere;
  }
</style>
