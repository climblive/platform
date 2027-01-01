<script lang="ts">
  import { takeRecoveryGrant } from "@/utils/recovery";
  import type { RecoveryConfirmation } from "@climblive/lib/models";
  import { recoveryActions } from "@climblive/lib/queries";
  import { useQueryClient } from "@tanstack/svelte-query";
  import { onMount } from "svelte";
  import { ScorecardPreview } from "@climblive/lib/components";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";

  let { basic = false }: { basic?: boolean } = $props();
  const actions = recoveryActions(useQueryClient());
  let confirmation = $state<RecoveryConfirmation>();
  let loading = $state(true);
  let pending = $state(false);
  let error = $state("");
  const home = $derived(basic ? "/failsafe" : "/");

  onMount(() => {
    let active = true;
    let revision = 0;
    const exchange = () => {
      const current = ++revision;
      const token = takeRecoveryGrant();
      confirmation = undefined;
      error = "";
      if (!token) {
        loading = false;
        error =
          "Ask an organizer for a new recovery QR code and scan it again.";
        return;
      }
      loading = true;
      actions
        .exchange(token)
        .then((value) => {
          if (active && current === revision) {
            confirmation = value;
          }
        })
        .catch(() => {
          if (active && current === revision) {
            error =
              "This recovery code is invalid, expired or unavailable. Ask an organizer for a new QR code.";
          }
        })
        .finally(() => {
          if (active && current === revision) {
            loading = false;
          }
        });
    };
    exchange();
    window.addEventListener("recovery-grant", exchange);
    return () => {
      active = false;
      confirmation = undefined;
      window.removeEventListener("recovery-grant", exchange);
    };
  });

  const confirm = async () => {
    if (!confirmation || pending) {
      return;
    }
    pending = true;
    error = "";
    try {
      const competitor = await actions.complete(confirmation.completion.token);
      confirmation = undefined;
      location.replace(
        `${basic ? "/failsafe" : ""}/scorecards/${competitor.id}`,
      );
    } catch {
      error =
        "Unable to restore access. The confirmation may have expired, this device’s account may have changed, or this account already has another competitor in this competition. Retry or ask an organizer for help.";
    } finally {
      pending = false;
    }
  };
  const cancel = () => {
    confirmation = undefined;
    location.replace(home);
  };
</script>

<section>
  <h1>Restore scorecard access</h1>
  {#if loading}
    <p>Checking recovery code…</p>
  {/if}
  {#if error}<wa-callout variant="warning" role="alert">
      <wa-icon slot="icon" name="triangle-exclamation"></wa-icon>{error}
    </wa-callout>{/if}
  {#if confirmation}
    <ScorecardPreview
      competitor={{
        id: confirmation.competitorId,
        competitionId: confirmation.competitionId,
        name: confirmation.competitorName,
      }}
      competitionName={confirmation.competitionName}
      linked={false}
      {basic}
    />
    {#if confirmation.identity.email}
      <wa-callout variant="neutral">
        <wa-icon slot="icon" name="user"></wa-icon>
        Linking registration to
        <strong>
          {confirmation.identity.email}
        </strong>
      </wa-callout>
    {/if}
    <wa-callout variant="warning">
      <wa-icon slot="icon" name="triangle-exclamation"></wa-icon>
      Confirm only if the organizer intended to give you access to this scorecard.
    </wa-callout>
    <footer>
      {#if basic}
        <button onclick={cancel} disabled={pending}>Cancel</button>
        <button onclick={confirm} disabled={pending}>
          Confirm and open scorecard
        </button>
      {:else}
        <wa-button appearance="plain" onclick={cancel} disabled={pending}>
          Cancel
        </wa-button>
        <wa-button variant="brand" onclick={confirm} loading={pending}>
          Confirm and open scorecard
        </wa-button>
      {/if}
    </footer>
  {:else if !loading}
    <a href={home}>
      <wa-icon name="arrow-left" aria-hidden="true"></wa-icon> Back
    </a>
  {/if}
</section>

<style>
  section {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-m);
    max-width: 36rem;
    margin-inline: auto;
    padding: var(--wa-space-m);
  }
  h1,
  p {
    margin: 0;
  }
  footer {
    display: flex;
    justify-content: flex-end;
    gap: var(--wa-space-2xs);
  }
</style>
