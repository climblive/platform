<script lang="ts">
  import type { Competitor, Ticket } from "@climblive/lib/models";
  import RegistrationPage from "@/components/RegistrationPage.svelte";
  import {
    isAlreadyRegisteredError,
    isCompetitionFullError,
    registrationErrorMessage,
    toastError,
  } from "@climblive/lib/utils";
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
  let alreadyRegistered = $state(false);
</script>

<RegistrationPage
  basic
  {email}
  {error}
  {alreadyRegistered}
  competitionId={ticket.competitionId}
  pending={claim.isPending}
  submit={async (request) => {
    error = "";
    try {
      onRegistered(await claim.mutateAsync(request));
    } catch (value) {
      if (isAlreadyRegisteredError(value)) {
        alreadyRegistered = true;
      } else if (isCompetitionFullError(value)) {
        error = registrationErrorMessage(value);
      } else {
        toastError(value, registrationErrorMessage(value));
      }
    }
  }}
/>
