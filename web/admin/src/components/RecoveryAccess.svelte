<script lang="ts">
  import type {
    SignedToken,
    CompetitorAssociation,
  } from "@climblive/lib/models";
  import {
    GrantQr,
    Table,
    EmptyState,
    type ColumnDefinition,
  } from "@climblive/lib/components";
  import {
    competitorAssociationsQuery,
    recoveryActions,
  } from "@climblive/lib/queries";
  import { useQueryClient } from "@tanstack/svelte-query";
  import { onMount } from "svelte";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import "@awesome.me/webawesome/dist/components/popover/popover.js";
  import "@awesome.me/webawesome/dist/components/details/details.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";

  const { competitorId }: { competitorId: number } = $props();
  const id = $props.id();
  const actions = recoveryActions(useQueryClient());
  const associations = $derived(competitorAssociationsQuery(competitorId));
  let grant = $state<SignedToken>();
  let now = $state(Date.now());
  let pending = $state(false);
  let open = $state(false);
  let error = $state("");
  let revokeIdentity = $state<string>();
  const expired = $derived(!!grant && now >= grant.expiresAt.getTime());
  const columns: ColumnDefinition<CompetitorAssociation>[] = [
    { label: "Identity", mobile: true, render: identityName, width: "1fr" },
    { label: "Identity ID", mobile: false, render: identityId, width: "1fr" },
    { label: "", mobile: true, render: identityActions, width: "max-content" },
  ];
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
    error = "";
    try {
      grant = await actions.issue(competitorId);
      now = Date.now();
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

{#snippet identityName(association: CompetitorAssociation)}{association.email ??
    "Anonymous identity"}{/snippet}
{#snippet identityId(association: CompetitorAssociation)}<small>
    {association.identityId}
  </small>{/snippet}
{#snippet identityActions(association: CompetitorAssociation)}
  <wa-button
    size="s"
    variant="danger"
    appearance="outlined"
    disabled={pending}
    onclick={() => (revokeIdentity = association.identityId)}
  >
    Revoke access
  </wa-button>
{/snippet}

<h2>Scorecard access</h2>
{#if error && !open}<p role="alert">{error}</p>{/if}
<wa-button {id} loading={pending}>Generate recovery QR</wa-button>
<wa-popover
  for={id}
  {open}
  placement="bottom-start"
  onwa-show={() => {
    open = true;
    if (!grant) {
      void generate();
    }
  }}
  onwa-hide={() => (open = false)}
  onwa-after-hide={() => {
    if (!open) {
      grant = undefined;
    }
  }}
>
  <h3>Restore competitor access</h3>
  <p>
    Verify the recipient before showing a recovery QR. Anyone with the code can
    restore access during its two-minute lifetime. Multiple devices may scan it.
  </p>
  {#if error}<wa-callout variant="warning" role="alert">
      {error}
    </wa-callout>{/if}
  {#if grant}
    {#if expired}
      <wa-callout variant="warning">
        This QR code has expired. Generate another code manually if needed.
      </wa-callout>
    {:else}
      {#key grant.token}<GrantQr
          token={grant.token}
          path="/recover"
          label="Competitor recovery QR code"
        />{/key}
      <p>Expires at {grant.expiresAt.toLocaleTimeString()}.</p>
    {/if}
  {:else if pending}<p role="status">Generating recovery QR…</p>{/if}
  <footer>
    <wa-button onclick={generate} loading={pending}>Regenerate QR</wa-button>
    <wa-button appearance="plain" data-popover="close">Close</wa-button>
  </footer>
</wa-popover>

<wa-details>
  <span slot="summary" class="associations-heading">
    Identity associations
    <wa-button
      appearance="plain"
      size="s"
      onclick={(event: MouseEvent) => {
        event.stopPropagation();
        event.preventDefault();
        void associations.refetch();
      }}
    >
      <wa-icon name="arrows-rotate" label="Refresh associations"></wa-icon>
    </wa-button>
  </span>
  {#if associations.isPending}<p>Loading associations…</p>
  {:else if associations.isError}<wa-callout variant="warning" role="alert">
      Unable to load associations.
    </wa-callout>
  {:else if !associations.data?.length}
    <EmptyState
      title="No identity associations"
      description="No device currently has access to this competitor’s scorecard. Generate a recovery QR to restore access."
    />
  {:else}<Table
      {columns}
      data={associations.data}
      getId={({ identityId }) => identityId}
    />{/if}
</wa-details>

<wa-dialog
  label="Revoke competitor association"
  open={!!revokeIdentity}
  onwa-after-hide={() => (revokeIdentity = undefined)}
>
  <p>
    Remove access for {revokeIdentity}? Results, tickets, and other identity
    associations will not change.
  </p>
  <wa-button
    slot="footer"
    appearance="plain"
    disabled={pending}
    onclick={() => (revokeIdentity = undefined)}
  >
    Cancel
  </wa-button>
  <wa-button slot="footer" variant="danger" loading={pending} onclick={revoke}>
    Revoke access
  </wa-button>
</wa-dialog>

<style>
  wa-popover {
    --max-width: min(32rem, calc(100vw - 2rem));
  }
  wa-popover h3 {
    margin-block-start: 0;
  }
  footer,
  .associations-heading {
    display: flex;
    align-items: center;
    gap: var(--wa-space-s);
  }
  .associations-heading {
    justify-content: space-between;
    width: 100%;
  }
  wa-details {
    margin-block-start: var(--wa-space-l);
  }
  small {
    color: var(--wa-color-text-quiet);
  }
</style>
