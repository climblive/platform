<script lang="ts">
  import RegistrationForm from "@/forms/RegistrationForm.svelte";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import {
    CompetitionStateProvider,
    SplashScreen,
  } from "@climblive/lib/components";
  import type {
    CompetitorRegistrationRequest,
    Ticket,
  } from "@climblive/lib/models";
  import {
    getCategoriesQuery,
    getCompetitionQuery,
    claimTicketMutation,
    currentIdentityQueryOptions,
  } from "@climblive/lib/queries";
  import { registrationErrorMessage } from "@climblive/lib/utils";
  import { add, formatDistance, isAfter } from "date-fns";
  import { createQuery } from "@tanstack/svelte-query";

  const nanosecondsInMinute = 60 * 1_000_000_000;

  const { ticket }: { ticket: Ticket } = $props();
  const identity = createQuery(currentIdentityQueryOptions);
  let error = $state("");

  const competitionQuery = $derived(getCompetitionQuery(ticket.competitionId));
  const categoriesQuery = $derived(getCategoriesQuery(ticket.competitionId));
  const registerCompetitor = $derived(
    claimTicketMutation(ticket.competitionId, ticket.registrationCode),
  );

  const competition = $derived(competitionQuery.data);

  const tooLate = $derived(
    categoriesQuery.data?.every(({ timeEnd }) => isAfter(new Date(), timeEnd)),
  );

  const handleSubmit = (form: CompetitorRegistrationRequest) => {
    if (registerCompetitor.isPending) {
      return;
    }

    error = "";
    registerCompetitor.mutate(form, {
      onSuccess: (competitor) =>
        location.replace(`/scorecards/${competitor.id}`),
      onError: (value) => {
        error = registrationErrorMessage(value);
      },
    });
  };

  const retentionDuration = $derived.by(() => {
    const base = new Date(0);
    return formatDistance(
      add(base, {
        minutes: (competition?.nameRetentionTime ?? 0) / nanosecondsInMinute,
      }),
      base,
    );
  });

  let showSplash = $state(true);
</script>

{#if showSplash || !competition || tooLate === undefined}
  <SplashScreen onComplete={() => (showSplash = false)} />
{:else}
  <h1>{competition.name}</h1>
  {#if error}<p role="alert">{error}</p>{/if}
  {#if identity.data?.email}<p class="account">
      Registering as {identity.data.email}
    </p>{/if}
  <CompetitionStateProvider competitionId={competition.id}>
    {#snippet children({ competitionState })}
      <RegistrationForm
        competitionId={ticket.competitionId}
        submit={handleSubmit}
        data={{}}
        callout={registerCallout}
        {competitionState}
      >
        {#if tooLate}
          <wa-callout variant="warning">
            <wa-icon slot="icon" name="clock"></wa-icon>
            <strong>Registration is no longer possible</strong><br />
            All categories have ended.
          </wa-callout>
        {/if}
        <wa-button
          size="s"
          type="submit"
          loading={registerCompetitor.isPending}
          variant="neutral"
          appearance="accent"
          disabled={tooLate}
        >
          Register
        </wa-button>
      </RegistrationForm>

      {#snippet registerCallout()}
        <wa-callout variant="neutral" size="s">
          <wa-icon slot="icon" name="circle-info"></wa-icon>
          Your name will be stored for {retentionDuration} after the competition ends,
          after which it will be removed and your results anonymized.
        </wa-callout>
      {/snippet}
    {/snippet}
  </CompetitionStateProvider>
{/if}

<style>
  h1 {
    font-size: var(--wa-font-size-l);
    padding: var(--wa-space-m);
    padding-block-end: 0;
  }
</style>
