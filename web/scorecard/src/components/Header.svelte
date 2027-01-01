<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import { CompetitorName, FullLogo } from "@climblive/lib/components";
  import { navigate } from "svelte-routing";
  import DeviceAccessButton from "./DeviceAccessButton.svelte";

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
  <div class="top">
    <a class="logo" href="/" aria-label="ClimbLive home">
      <FullLogo />
    </a>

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
    <DeviceAccessButton />
  </div>
  <div>
    <h1>
      <CompetitorName
        id={competitorId}
        name={competitorName}
        scrubbedAt={competitorScrubbedAt}
        withTooltip
      />
    </h1>
    <p class="subtitle">
      <span class="competition-name">{competitionName}</span>
      <span class="separator"> / </span>
      <span class="category-name">{categoryName}</span>
    </p>
  </div>
</header>

<style>
  header {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-xs);
    padding-block-start: var(--wa-space-l);
  }

  .logo {
    color: inherit;
    height: var(--wa-font-size-l);
    margin-inline-end: auto;
  }

  .top {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    overflow-y: visible;
    height: var(--wa-font-size-l);
  }

  h1 {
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
