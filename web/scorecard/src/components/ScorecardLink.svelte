<script lang="ts">
  import type { Competitor } from "@climblive/lib/models";
  import {
    getCompetitionQuery,
    getCategoriesQuery,
  } from "@climblive/lib/queries";
  import { Score } from "@climblive/lib/components";
  import { ordinalSuperscript } from "@climblive/lib/utils";
  const {
    competitor,
    basic = false,
  }: { competitor: Competitor; basic?: boolean } = $props();
  const competition = $derived(getCompetitionQuery(competitor.competitionId));
  const categories = $derived(getCategoriesQuery(competitor.competitionId));
  const category = $derived(
    categories.data?.find(({ id }) => id === competitor.categoryId),
  );
</script>

<a href={`${basic ? "/failsafe" : ""}/scorecards/${competitor.id}`}>
  <h2>{competition.data?.name ?? "Competition"}</h2>
  <strong>{competitor.name ?? `Competitor #${competitor.id}`}</strong>
  <span>{category?.name ?? "Category"}</span>
  <footer>
    <span>
      <small>Score</small>
      <Score value={competitor.result?.score ?? "–"} />
    </span>
    <span>
      <small>Placement</small>
      {#if competitor.result?.placement}{competitor.result.placement}<sup>
          {ordinalSuperscript(competitor.result.placement)}
        </sup>{:else}–{/if}
    </span>
  </footer>
</a>

<style>
  a {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-xs);
    border: var(--wa-border-width-s) solid var(--wa-color-neutral-border-quiet);
    border-radius: var(--wa-border-radius-m);
    padding: var(--wa-space-m);
    background: var(--wa-color-surface-raised);
    text-decoration: none;
    color: var(--wa-color-text-normal);
  }
  a:hover {
    border-color: var(--wa-color-brand-border-normal);
  }
  h2 {
    margin: 0 0 var(--wa-space-xs);
    font-size: var(--wa-font-size-m);
  }
  footer {
    display: flex;
    justify-content: space-between;
    gap: var(--wa-space-m);
    margin-block-start: var(--wa-space-s);
  }
  small {
    display: block;
    color: var(--wa-color-text-quiet);
  }
</style>
