<script lang="ts">
  import RegistrationPage from "@/components/RegistrationPage.svelte";
  import type {
    CompetitorRegistrationRequest,
    Ticket,
  } from "@climblive/lib/models";
  import {
    claimTicketMutation,
    currentIdentityQueryOptions,
  } from "@climblive/lib/queries";
  import {
    isAlreadyRegisteredError,
    isCompetitionFullError,
    registrationErrorMessage,
    toastError,
  } from "@climblive/lib/utils";
  import { createQuery } from "@tanstack/svelte-query";

  const { ticket }: { ticket: Ticket } = $props();
  const identity = createQuery(currentIdentityQueryOptions);
  const registration = $derived(
    claimTicketMutation(ticket.competitionId, ticket.registrationCode),
  );
  let error = $state("");
  let alreadyRegistered = $state(false);
  const submit = async (request: CompetitorRegistrationRequest) => {
    if (registration.isPending) {
      return;
    }
    error = "";
    try {
      const competitor = await registration.mutateAsync(request);
      location.replace(`/scorecards/${competitor.id}`);
    } catch (reason) {
      if (isAlreadyRegisteredError(reason)) {
        alreadyRegistered = true;
      } else if (isCompetitionFullError(reason)) {
        error = registrationErrorMessage(reason);
      } else {
        toastError(reason, registrationErrorMessage(reason));
      }
    }
  };
</script>

<RegistrationPage
  competitionId={ticket.competitionId}
  {submit}
  pending={registration.isPending}
  email={identity.data?.email}
  {error}
  {alreadyRegistered}
/>
