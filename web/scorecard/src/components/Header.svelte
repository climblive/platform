<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import { CompetitorName, Breadcrumbs } from "@climblive/lib/components";
  import { navigate } from "svelte-routing";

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

<header>
  <Breadcrumbs
    items={[{ label: "Scorecards", href: "/" }, { label: competitionName }]}
  />
  <div class="top">
    <h2>
      <CompetitorName
        id={competitorId}
        name={competitorName}
        scrubbedAt={competitorScrubbedAt}
        withTooltip
      />
    </h2>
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
  </div>
  <p class="subtitle">
    <span class="competition-name">{competitionName}</span>
    <span class="separator"> / </span>
    <span class="category-name">{categoryName}</span>
  </p>
</header>

<style>
  header {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-xs);
    padding-block-start: var(--wa-space-m);
  }

  .top {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: var(--wa-space-xs);
    overflow-y: visible;
    min-height: var(--wa-font-size-xl);
  }

  h2 {
    flex: 1;
    min-width: 0;
    margin: 0;
    font-size: var(--wa-font-size-xl);
    font-weight: var(--wa-font-weight-bold);
    line-height: var(--wa-line-height-normal);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .subtitle {
    display: flex;
    margin: 0;
    margin-block-start: var(--wa-space-2xs);
    font-size: var(--wa-font-size-m);
    color: var(--wa-color-text-quiet);
    line-height: var(--wa-line-height-normal);
    white-space: nowrap;
    overflow: hidden;
  }

  .competition-name {
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .separator,
  .category-name {
    flex-shrink: 0;
  }

  .separator {
    margin-inline: var(--wa-space-2xs);
  }
  wa-button {
    flex-shrink: 0;
  }
</style>
