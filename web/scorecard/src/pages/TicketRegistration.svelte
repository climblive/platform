<script lang="ts">
  import { getTicketQuery } from "@climblive/lib/queries";
  import Register from "./Register.svelte";
  import Loading from "./Loading.svelte";
  import EnterRegistrationCode from "./EnterRegistrationCode.svelte";
  const { code }: { code: string } = $props();
  const ticket = getTicketQuery(() => code);
</script>

{#if ticket.error}
  <EnterRegistrationCode initialCode={code} invalid />
{:else if ticket.data}<Register ticket={ticket.data} />
{:else}<Loading />{/if}
