<script lang="ts">
  import type { SignedToken } from "@climblive/lib/models";
  import {
    competitorAssociationsQuery,
    recoveryActions,
  } from "@climblive/lib/queries";
  import { useQueryClient } from "@tanstack/svelte-query";
  import { onMount } from "svelte";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import "@awesome.me/webawesome/dist/components/qr-code/qr-code.js";

  let { competitorId }: { competitorId: number } = $props();
  const actions = recoveryActions(useQueryClient());
  const associations = $derived(competitorAssociationsQuery(competitorId));
  let grant = $state<SignedToken>();
  let now = $state(Date.now());
  let pending = $state(false);
  let open = $state(false);
  let error = $state("");
  let revokeIdentity = $state<string>();
  const expired = $derived(!!grant && now >= grant.expiresAt.getTime());
  const link = $derived(
    grant
      ? `${location.origin}/recover#grant=${encodeURIComponent(grant.token)}`
      : "",
  );
  onMount(() => {
    const timer = setInterval(() => {
      now = Date.now();
    }, 1000);
    return () => {
      clearInterval(timer);
      grant = undefined;
    };
  });
  const generate = async () => {
    if (pending) {
      return;
    }
    pending = true;
    grant = undefined;
    error = "";
    try {
      grant = await actions.issue(competitorId);
      now = Date.now();
      open = true;
    } catch {
      error =
        "Unable to generate a recovery code. Check your connection and competition access.";
    } finally {
      pending = false;
    }
  };
  const revoke = async () => {
    if (!revokeIdentity || pending) {
      return;
    }
    pending = true;
    error = "";
    try {
      await actions.revoke(competitorId, revokeIdentity);
      revokeIdentity = undefined;
    } catch {
      error = "Unable to revoke this association. Please retry.";
    } finally {
      pending = false;
    }
  };
</script>

<h2>Scorecard access</h2>
<p>
  Verify the recipient before showing a recovery QR. Anyone with the code can
  restore access during its two-minute lifetime. Multiple devices may scan it.
</p>
{#if error}<p role="alert">{error}</p>{/if}
<wa-button onclick={generate} loading={pending}>Generate recovery QR</wa-button>

<h3>Identity associations</h3>
{#if associations.isPending}
  <p>Loading associations…</p>
{:else if associations.isError}
  <p role="alert">Unable to load associations.</p>
  <wa-button onclick={() => associations.refetch()}>Retry</wa-button>
{:else if !associations.data?.length}
  <p>No identities currently have competitor access.</p>
{:else}
  <ul>
    {#each associations.data as association (association.identityId)}
      <li>
        {association.email ?? "Anonymous identity"}
        <small>{association.identityId}</small>
        <wa-button
          size="s"
          variant="danger"
          appearance="outlined"
          disabled={pending}
          onclick={() => {
            revokeIdentity = association.identityId;
          }}
        >
          Revoke access
        </wa-button>
      </li>
    {/each}
  </ul>
{/if}
<wa-button appearance="plain" onclick={() => associations.refetch()}>
  Refresh associations
</wa-button>

<wa-dialog
  label="Restore competitor access"
  {open}
  onwa-after-hide={() => {
    open = false;
    grant = undefined;
  }}
>
  {#if error}<p role="alert">{error}</p>{/if}
  {#if grant}
    {#if expired}
      <p>This QR code has expired. Generate another code manually if needed.</p>
    {:else}
      <wa-qr-code value={link} size={300} label="Competitor recovery QR code"
      ></wa-qr-code>
      <p>Expires at {grant.expiresAt.toLocaleTimeString()}.</p>
    {/if}
  {/if}
  <p>
    The recipient must review and explicitly confirm. Closing this dialog or
    regenerating does not invalidate already-issued codes or pending
    confirmations.
  </p>
  <wa-button slot="footer" onclick={generate} loading={pending}>
    Regenerate QR
  </wa-button>
  <wa-button
    slot="footer"
    appearance="plain"
    onclick={() => {
      open = false;
      grant = undefined;
    }}
  >
    Close QR
  </wa-button>
</wa-dialog>

<wa-dialog
  label="Revoke competitor association"
  open={!!revokeIdentity}
  onwa-after-hide={() => {
    revokeIdentity = undefined;
  }}
>
  <p>
    Remove access for {revokeIdentity}? Results, tickets, and other identity
    associations will not change.
  </p>
  <p>
    An outstanding confirmation can restore this association until it expires.
    Revoking this association does not sign the identity out of other
    competitions.
  </p>
  <wa-button
    slot="footer"
    appearance="plain"
    disabled={pending}
    onclick={() => {
      revokeIdentity = undefined;
    }}
  >
    Cancel
  </wa-button>
  <wa-button slot="footer" variant="danger" loading={pending} onclick={revoke}>
    Revoke access
  </wa-button>
</wa-dialog>

<style>
  li {
    margin-block: var(--wa-space-m);
    overflow-wrap: anywhere;
  }
  small {
    display: block;
    color: var(--wa-color-text-quiet);
  }
  wa-qr-code {
    display: block;
    max-width: 100%;
  }
</style>
