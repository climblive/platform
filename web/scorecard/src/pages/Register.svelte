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
  import { registrationErrorMessage } from "@climblive/lib/utils";
  import { createQuery } from "@tanstack/svelte-query";

  const { ticket }: { ticket: Ticket } = $props();
  const identity = createQuery(currentIdentityQueryOptions);
  const registration = $derived(
    claimTicketMutation(ticket.competitionId, ticket.registrationCode),
  );
  let error = $state("");
  const submit = (request: CompetitorRegistrationRequest) => {
    if (registration.isPending) {
      return;
    }
    error = "";
    registration.mutate(request, {
      onSuccess: (competitor) =>
        location.replace(`/scorecards/${competitor.id}`),
      onError: (reason) => {
        error = registrationErrorMessage(reason);
      },
    });
  };
</script>

<RegistrationPage
  competitionId={ticket.competitionId}
  {submit}
  pending={registration.isPending}
  email={identity.data?.email}
  {error}
/>
