<script lang="ts">
  import { ApiClient, CompetitorCredentialsProvider } from "@climblive/lib";
  import type { Competitor, Ticket } from "@climblive/lib/models";
  import { useQueryClient } from "@tanstack/svelte-query";
  import { onMount } from "svelte";
  import Scorecard from "./Scorecard.svelte";
  import Register from "./Register.svelte";

  let code = $state<string>();
  let competitor = $state<Competitor>();
  let ticket = $state<Ticket>();

  let form: HTMLFormElement | undefined = $state();

  const queryClient = useQueryClient();

  const authenticate = async (code: string) => {
    ticket = await ApiClient.getInstance().getTicketByCode(code);

    const provider = new CompetitorCredentialsProvider(code);
    ApiClient.getInstance().setCredentialsProvider(provider);

    if (ticket.competitorId) {
      return ApiClient.getInstance().getCompetitor(ticket.competitorId);
    }
    return undefined;
  };

  const handleEnter = async (event: SubmitEvent) => {
    event.preventDefault();

    if (!form) {
      return;
    }

    const formData = new FormData(form);
    const code = formData.get("code")?.toString().trim();

    if (code && code.length === 8) {
      tryEnter(code);
    }
  };

  const tryEnter = async (code: string) => {
    competitor = await authenticate(code);

    if (competitor) {
      queryClient.setQueryData(
        ["competitor", { id: competitor.id }],
        () => competitor,
      );
    }

    history.replaceState({}, "", `/failsafe/${code}`);
  };

  const extractCodeFromPath = () => {
    const match = window.location.pathname.match(/\/failsafe\/([A-Z0-9]{8})/i);
    return match ? match[1] : null;
  };

  onMount(() => {
    const extractedCode = extractCodeFromPath();

    if (extractedCode) {
      code = extractedCode;

      tryEnter(extractedCode);
    }
  });
</script>

{#if competitor}
  <Scorecard
    competitionId={competitor.competitionId}
    competitorId={competitor.id}
  />
{:else if ticket}
  <Register {ticket} onRegistered={(registered) => (competitor = registered)} />
{:else}
  <h2>Welcome!</h2>
  <form bind:this={form} onsubmit={handleEnter}>
    <div>
      <small>Input your 8 digit registration code.</small>
      <input
        placeholder="ABCD0001"
        name="code"
        type="text"
        value={code}
        minlength="8"
        maxlength="8"
        aria-label="Registration code"
      />
    </div>
    <button type="submit">Enter</button>
  </form>
{/if}

<style>
  form {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-m);
  }

  h2 {
    margin-top: var(--wa-space-m);
  }

  small {
    display: block;
    margin-block-end: var(--wa-space-xs);
  }

  input {
    width: 100%;
    display: block;
    text-transform: uppercase;
    letter-spacing: 0.25rem;
  }
</style>
