<script lang="ts">
  import { ApiClient } from "@climblive/lib";
  import type { Competitor, Identity, Ticket } from "@climblive/lib/models";
  import {
    myScorecardsQueryOptions,
    resolveCurrentIdentity,
  } from "@climblive/lib/queries";
  import { useQueryClient } from "@tanstack/svelte-query";
  import { onMount } from "svelte";
  import { Breadcrumbs, ScorecardList } from "@climblive/lib/components";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import Scorecard from "./Scorecard.svelte";
  import Register from "./Register.svelte";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";

  let competitor = $state<Competitor>();
  let ticket = $state<Ticket>();
  let identity = $state<Identity>();
  let scorecards = $state<Competitor[]>([]);
  let loading = $state(true);
  let error = $state("");
  const client = useQueryClient();
  const tryEnter = async (code: string) => {
    error = "";
    try {
      ticket = await client.fetchQuery({
        queryKey: ["ticket", { code }],
        queryFn: () => ApiClient.getInstance().getTicketByCode(code),
        staleTime: 0,
      });
      history.replaceState({}, "", `/failsafe/${code}`);
    } catch {
      error =
        "This registration ticket is invalid or has already been claimed.";
    }
  };
  const submit = (event: SubmitEvent) => {
    event.preventDefault();
    const data = new FormData(event.currentTarget as HTMLFormElement);
    const code = String(data.get("code") ?? "")
      .toUpperCase()
      .trim();
    if (/^[A-Z0-9]{8}$/.test(code)) {
      void tryEnter(code);
    }
  };
  const registered = (value: Competitor) =>
    location.replace(`/failsafe/scorecards/${value.id}`);
  onMount(() => {
    const load = async () => {
      identity = await resolveCurrentIdentity(client);
      const id = location.pathname.match(
        /^\/failsafe\/scorecards\/([1-9][0-9]*)$/,
      )?.[1];
      const code = location.pathname.match(
        /^\/failsafe\/([A-Z0-9]{8})(?:\/register)?$/i,
      )?.[1];
      if (id) {
        competitor = await client.fetchQuery({
          queryKey: ["competitor", { id: Number(id) }],
          queryFn: () => ApiClient.getInstance().getCompetitor(Number(id)),
          staleTime: 0,
        });
      } else if (code) {
        await tryEnter(code);
      } else if (identity) {
        scorecards = await client.fetchQuery(myScorecardsQueryOptions(client));
      }
    };
    load()
      .catch(() => {
        error =
          "Unable to open this scorecard. Check your connection and this device’s session.";
      })
      .finally(() => {
        loading = false;
      });
  });
</script>

{#if loading}<p>Loading…</p>
{:else}
  {#if !ticket && location.pathname !== "/failsafe" && location.pathname !== "/failsafe/"}<Breadcrumbs
      items={[
        { label: "Scorecards", href: "/failsafe" },
        { label: competitor ? "Scorecard" : "Registration" },
      ]}
    />{/if}
  {#if error}<wa-callout variant="warning" role="alert">
      {error}
    </wa-callout>{/if}
  {#if competitor}<Scorecard
      competitionId={competitor.competitionId}
      competitorId={competitor.id}
    />
  {:else if ticket}
    <Register {ticket} email={identity?.email} onRegistered={registered} />
  {:else}
    <h2>
      {location.pathname === "/failsafe/enter"
        ? "Register for a competition"
        : "Scorecards"}
    </h2>
    {#if location.pathname !== "/failsafe/enter"}<p>
        <a href="/failsafe/enter">
          Register for a competition <wa-icon
            name="arrow-right"
            aria-hidden="true"
          ></wa-icon>
        </a>
      </p>{/if}
    {#if location.pathname !== "/failsafe/enter" && !error}
      {#if scorecards.length}<ScorecardList {scorecards} basic />{:else}
        <p>No scorecards yet. Register for a competition to get started.</p>
      {/if}
    {/if}
    {#if location.pathname === "/failsafe/enter" || error}<form
        onsubmit={submit}
      >
        <label>
          Registration code <input
            name="code"
            required
            minlength="8"
            maxlength="8"
          />
        </label>
        <small>
          Register with an unused 8 digit ticket. Tickets cannot restore access.
        </small>
        <button type="submit">Enter</button>
      </form>
    {/if}
  {/if}
{/if}
