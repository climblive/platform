<script lang="ts">
  import { takeRegistrationGrant } from "@/utils/registration";
  import RegistrationPage from "@/components/RegistrationPage.svelte";
  import type {
    RegistrationConfirmation,
    CompetitorRegistrationRequest,
  } from "@climblive/lib/models";
  import { registrationActions } from "@climblive/lib/queries";
  import { registrationErrorMessage } from "@climblive/lib/utils";
  import { useQueryClient } from "@tanstack/svelte-query";
  import { onMount } from "svelte";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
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

{#if confirmation}
  {#key confirmation}
    <RegistrationPage
      competitionId={confirmation.competitionId}
      {basic}
      {submit}
      {pending}
      disabled={expired}
      email={confirmation.identity.email}
      error={expired
        ? "Your registration confirmation has expired. Scan a new QR code."
        : error}
    >
      {#if basic}<button type="button" onclick={cancel} disabled={pending}>
          Cancel
        </button>
      {:else}<wa-button
          type="button"
          appearance="plain"
          onclick={cancel}
          disabled={pending}
        >
          Cancel
        </wa-button>{/if}
    </RegistrationPage>
  {/key}
{:else}
  <section class="wa-stack">
    <h1>Register for a competition</h1>
    {#if loading}<p>Checking registration code…</p>{/if}
    {#if error}<p role="alert">{error}</p>{/if}
    {#if !loading}<a href={home}>
        <wa-icon name="arrow-left" aria-hidden="true"></wa-icon> Back
      </a>{/if}
  </section>
{/if}

<style>
  section {
    max-width: 36rem;
    margin-inline: auto;
    padding: var(--wa-space-m);
  }
</style>
