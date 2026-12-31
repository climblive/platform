<script lang="ts">
  import type { Competitor, Ticket } from "@climblive/lib/models";
  import BasicRegistrationForm from "@/forms/BasicRegistrationForm.svelte";
  import { registrationErrorMessage } from "@climblive/lib/utils";
  import { claimTicketMutation } from "@climblive/lib/queries";

  const {
    ticket,
    onRegistered,
  }: { ticket: Ticket; onRegistered: (competitor: Competitor) => void } =
    $props();
  const claim = $derived(
    claimTicketMutation(ticket.competitionId, ticket.registrationCode),
  );

  let error = $state("");
</script>

<h2>Register</h2>
{#if error}<p role="alert">{error}</p>{/if}
<BasicRegistrationForm
  competitionId={ticket.competitionId}
  pending={claim.isPending}
  submit={(request) => {
    error = "";
    claim.mutate(request, {
      onSuccess: onRegistered,
      onError: (value) => {
        error = registrationErrorMessage(value);
      },
    });
  }}
/>
