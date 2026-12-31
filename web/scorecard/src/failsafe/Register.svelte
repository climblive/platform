<script lang="ts">
  import type { Competitor, Ticket } from "@climblive/lib/models";
  import RegistrationPage from "@/components/RegistrationPage.svelte";
  import { registrationErrorMessage } from "@climblive/lib/utils";
  import { claimTicketMutation } from "@climblive/lib/queries";

  const {
    ticket,
    onRegistered,
    email,
  }: {
    ticket: Ticket;
    onRegistered: (competitor: Competitor) => void;
    email?: string;
  } = $props();
  const claim = $derived(
    claimTicketMutation(ticket.competitionId, ticket.registrationCode),
  );

  let error = $state("");
</script>

<RegistrationPage
  basic
  {email}
  {error}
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
