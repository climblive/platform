<script lang="ts">
  import type { ScorecardSession } from "@/types";
  import { ApiClient } from "@climblive/lib";
  import { useQueryClient } from "@tanstack/svelte-query";
  import { getContext, onMount } from "svelte";
  import type { Writable } from "svelte/store";
  import Scorecard from "./Scorecard.svelte";
  import EditProfile from "./EditProfile.svelte";
  import Loading from "./Loading.svelte";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";

  const {
    competitorId,
    edit = false,
  }: { competitorId: number; edit?: boolean } = $props();
  const session = getContext<Writable<ScorecardSession>>("scorecardSession");
  const client = useQueryClient();
  let ready = $state(false);
  let error = $state(false);
  onMount(() => {
    client
      .fetchQuery({
        queryKey: ["competitor", { id: competitorId }],
        queryFn: () => ApiClient.getInstance().getCompetitor(competitorId),
        staleTime: 0,
      })
      .then((competitor) => {
        session.set({
          competitorId: competitor.id,
          competitionId: competitor.competitionId,
        });
        ready = true;
      })
      .catch(() => {
        error = true;
      });
  });
</script>

{#if error}
  <wa-callout variant="warning" role="alert">
    This device cannot open this scorecard. <a href="/">
      View your scorecards
    </a>. A registration ticket cannot restore access.
  </wa-callout>
{:else if !ready}<Loading />
{:else if edit}<EditProfile />
{:else}<Scorecard />{/if}
