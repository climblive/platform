<script lang="ts">
  import { takeRegistrationGrant } from "@/utils/registration";
  import RegistrationForm from "@/forms/RegistrationForm.svelte";
  import BasicRegistrationForm from "@/forms/BasicRegistrationForm.svelte";
  import { CompetitionStateProvider } from "@climblive/lib/components";
  import type {
    RegistrationConfirmation,
    CompetitorRegistrationRequest,
  } from "@climblive/lib/models";
  import {
    registrationActions,
    getCompetitionQuery,
  } from "@climblive/lib/queries";
  import { registrationErrorMessage } from "@climblive/lib/utils";
  import { useQueryClient } from "@tanstack/svelte-query";
  import { onMount } from "svelte";
  import { formatDistance } from "date-fns";
  import "@awesome.me/webawesome/dist/components/button/button.js";

  const { basic = false }: { basic?: boolean } = $props();
  const actions = registrationActions(useQueryClient());
  let confirmation = $state<RegistrationConfirmation>();
  let loading = $state(true);
  let pending = $state(false);
  let error = $state("");
  let now = $state(Date.now());
  const expired = $derived(
    !!confirmation && now >= confirmation.completion.expiresAt.getTime(),
  );
  const home = $derived(basic ? "/failsafe" : "/");
  onMount(() => {
    let active = true;
    let revision = 0;
    const timer = setInterval(() => {
      now = Date.now();
    }, 1000);
    const exchange = () => {
      const current = ++revision;
      const token = takeRegistrationGrant();
      confirmation = undefined;
      error = "";
      if (!token) {
        loading = false;
        error =
          "Ask an organizer for a new registration QR code and scan it again.";
        return;
      }
      loading = true;
      actions
        .exchange(token)
        .then((value) => {
          if (active && current === revision) {
            confirmation = value;
            now = Date.now();
          }
        })
        .catch(() => {
          if (active && current === revision) {
            error =
              "This registration code is invalid, expired or unavailable. Ask an organizer for a new QR code.";
          }
        })
        .finally(() => {
          if (active && current === revision) {
            loading = false;
          }
        });
    };
    exchange();
    window.addEventListener("registration-grant", exchange);
    return () => {
      active = false;
      confirmation = undefined;
      clearInterval(timer);
      window.removeEventListener("registration-grant", exchange);
    };
  });
  const submit = async (request: CompetitorRegistrationRequest) => {
    if (!confirmation || pending || expired) {
      return;
    }
    pending = true;
    error = "";
    try {
      const competitor = await actions.complete(
        confirmation.completion.token,
        request,
      );
      confirmation = undefined;
      location.replace(
        `${basic ? "/failsafe" : ""}/scorecards/${competitor.id}`,
      );
    } catch (value) {
      error = registrationErrorMessage(value);
    } finally {
      pending = false;
    }
  };
  const cancel = () => {
    confirmation = undefined;
    location.replace(home);
  };
</script>

<section class="wa-stack">
  <h1>Register for a competition</h1>
  {#if loading}<p>Checking registration code…</p>{/if}
  {#if error}<p role="alert">{error}</p>{/if}
  {#if confirmation}
    <h2>{confirmation.competitionName}</h2>
    {#if confirmation.identity.email}
      <p>
        Registering as <strong>{confirmation.identity.email}</strong>. This does
        not switch accounts or merge identities.
      </p>
    {:else}<p>
        Registering with this device’s current anonymous identity.
      </p>{/if}
    <p>
      Submit before {confirmation.completion.expiresAt.toLocaleTimeString()}. A
      place is not reserved until registration succeeds.
    </p>
    {#if expired}<p role="alert">
        Your registration confirmation has expired. Scan a new QR code.
      </p>{/if}
    {#key confirmation}
      {@const competitionId = confirmation.competitionId}
      {@const competition = getCompetitionQuery(confirmation.competitionId)}
      {#if competition.data}
        <p>
          Your name will be stored for {formatDistance(
            new Date(0),
            new Date(competition.data.nameRetentionTime / 1_000_000),
          )} after the competition ends, then anonymized.
        </p>
      {/if}
      {#if basic}
        <BasicRegistrationForm
          competitionId={confirmation.competitionId}
          {submit}
          {pending}
          disabled={expired}
        />
        <button onclick={cancel} disabled={pending}>Cancel</button>
      {:else}
        <CompetitionStateProvider competitionId={confirmation.competitionId}>
          {#snippet children({ competitionState })}
            <RegistrationForm
              {competitionId}
              data={{}}
              {submit}
              {competitionState}
              disabled={expired || pending}
            >
              <wa-button
                type="submit"
                variant="brand"
                loading={pending}
                disabled={expired}
              >
                Register
              </wa-button>
            </RegistrationForm>
          {/snippet}
        </CompetitionStateProvider>
        <wa-button appearance="plain" onclick={cancel} disabled={pending}>
          Cancel
        </wa-button>
      {/if}
    {/key}
  {:else if !loading}<a href={home}>Your scorecards</a>{/if}
</section>

<style>
  section {
    max-width: 36rem;
    margin-inline: auto;
    padding: var(--wa-space-m);
  }
</style>
