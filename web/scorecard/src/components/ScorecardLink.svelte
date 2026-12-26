<script lang="ts">
  import type { Competitor } from "@climblive/lib/models";
  import { getCompetitionQuery } from "@climblive/lib/queries";
  const {
    competitor,
    basic = false,
  }: { competitor: Competitor; basic?: boolean } = $props();
  const competition = $derived(getCompetitionQuery(competitor.competitionId));
</script>

<a href={`${basic ? "/failsafe" : ""}/scorecards/${competitor.id}`}>
  {competition.data?.name ?? "Competition"} — {competitor.name ??
    `Competitor #${competitor.id}`}
</a>
