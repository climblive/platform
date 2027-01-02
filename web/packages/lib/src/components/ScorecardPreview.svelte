<script lang="ts">
  import type { Competitor } from "@climblive/lib/models";
  import {
    getCompetitionQuery,
    getCategoriesQuery,
  } from "@climblive/lib/queries";
  import CompetitorName from "./CompetitorName.svelte";
  import Score from "./Score.svelte";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import { format } from "date-fns";
  import { ordinalSuperscript } from "@climblive/lib/utils";
  const {
    competitor,
    basic = false,
    linked = true,
    competitionName,
  }: {
    competitor: Pick<Competitor, "id" | "competitionId"> & Partial<Competitor>;
    basic?: boolean;
    linked?: boolean;
    competitionName?: string;
  } = $props();
  const competition = getCompetitionQuery(() => competitor.competitionId);
  const categories = getCategoriesQuery(() => competitor.competitionId, {
    enabled: () => competitor.categoryId !== undefined,
  });
  const category = $derived(
    categories.data?.find(({ id }) => id === competitor.categoryId),
  );
</script>

<article>
  <h2>
    {#if linked}<a
        href={`${basic ? "/failsafe" : ""}/scorecards/${competitor.id}`}
      >
        {competitionName ?? competition.data?.name ?? "Competition"}
        <wa-icon name="link" aria-hidden="true"></wa-icon>
      </a>{:else}{competitionName ??
        competition.data?.name ??
        "Competition"}{/if}
  </h2>
  <p>
    <CompetitorName
      id={competitor.id}
      name={competitor.name ?? `Competitor #${competitor.id}`}
      scrubbedAt={competitor.scrubbedAt}
    />{#if competitor.categoryId !== undefined}<span
        class="separator"
        aria-hidden="true"
      >
        ·
      </span>{category?.name ?? "Category"}{/if}
  </p>
  <footer>
    <span class="result">
      <span>
        <Score value={competitor.result?.score ?? "–"} />
      </span>
      <span aria-hidden="true"> / </span>
      <span>
        {#if competitor.result?.placement}{competitor.result.placement}<sup>
            {ordinalSuperscript(competitor.result.placement)}
          </sup>{:else}–{/if}
      </span>
    </span>
    {#if competition.data}
      {@const date = competition.data.timeBegin ?? competition.data.created}
      <time datetime={date.toISOString()}>{format(date, "d MMM yyyy")}</time>
    {/if}
  </footer>
</article>

<style>
  article {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-2xs);
    border: var(--wa-border-width-s) solid var(--wa-color-neutral-border-quiet);
    border-radius: var(--wa-border-radius-m);
    padding: var(--wa-space-s) var(--wa-space-m);
    background: var(--wa-color-surface-raised);
  }
  h2 {
    margin: 0;
    font-size: var(--wa-font-size-m);
  }
  footer {
    justify-content: space-between;
    display: flex;
    gap: var(--wa-space-2xs);
  }
  .result {
    display: inline-flex;
    gap: var(--wa-space-2xs);
  }
  time {
    font-size: var(--wa-font-size-xs);
    color: var(--wa-color-text-quiet);
    align-self: center;
    white-space: nowrap;
  }
  p {
    margin: 0;
    font-size: var(--wa-font-size-s);
    line-height: 1.4;
    color: var(--wa-color-text-quiet);
  }
  .separator {
    margin-inline: var(--wa-space-2xs);
  }
  h2,
  p {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  wa-icon {
    font-size: var(--wa-font-size-xs);
  }
</style>
