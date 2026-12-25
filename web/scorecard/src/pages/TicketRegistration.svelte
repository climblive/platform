<script lang="ts">
  import { getTicketQuery } from "@climblive/lib/queries";
  import Register from "./Register.svelte";
  import Loading from "./Loading.svelte";
  const { code }: { code: string } = $props();
  const ticket = $derived(getTicketQuery(code));
</script>

{#if ticket.error}
  <p role="alert">
    This registration ticket is invalid or has already been claimed. Claimed
    tickets cannot open scorecards. <a href="/">View your scorecards</a>.
  </p>
{:else if ticket.data}<Register ticket={ticket.data} />
{:else}<Loading />{/if}
