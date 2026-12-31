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
  import "@awesome.me/webawesome/dist/components/progress-bar/progress-bar.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";

  const { competitorId }: { competitorId: number } = $props();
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

{#if error && !open}<p role="alert">{error}</p>{/if}
<wa-button
  loading={pending}
  onclick={() => {
    open = true;
    void generate();
  }}
>
  Generate recovery QR
</wa-button>
<wa-dialog
  label="Restore competitor access"
  {open}
  onwa-after-hide={(event: Event) => {
    if (event.target !== event.currentTarget) {
      return;
    }
    open = false;
    grant = undefined;
  }}
>
  <div class="qr-content">
    {#if !expired}<wa-callout variant="warning">
        <wa-icon slot="icon" name="triangle-exclamation"></wa-icon>
        Verify the recipient before showing a recovery QR. Anyone with the code can
        restore access during its two-minute lifetime. Multiple devices may scan it.
      </wa-callout>{/if}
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
        <wa-progress-bar
          value={Math.max(
            0,
            Math.min(100, (grant.expiresAt.getTime() - now) / 1200),
          )}
          label="Recovery QR time remaining"
        ></wa-progress-bar>
      {/if}
    {:else if pending}<p role="status">Generating recovery QR…</p>{/if}
  </div>
  <wa-button slot="footer" onclick={generate} loading={pending}>
    Regenerate
  </wa-button>
  <wa-button slot="footer" appearance="plain" onclick={() => (open = false)}>
    Close
  </wa-button>
</wa-dialog>

<h3 class="associations-heading">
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
</h3>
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

<wa-dialog
  label="Revoke competitor association"
  open={!!revokeIdentity}
  onwa-after-hide={() => (revokeIdentity = undefined)}
>
  <p>Remove access? Results and other identity associations will not change.</p>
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
  wa-progress-bar {
    --track-height: var(--wa-space-2xs);
    display: block;
    width: 100%;
  }
  .qr-content {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-m);
  }
  wa-dialog {
    --width: calc(384px + 2 * var(--wa-space-l));
    --spacing: var(--wa-space-l);
  }
  .associations-heading {
    display: flex;
    align-items: center;
    gap: var(--wa-space-s);
    justify-content: space-between;
    width: 100%;
  }
  small {
    color: var(--wa-color-text-quiet);
  }
</style>
