<script lang="ts">
  import type { CompetitorAssociation } from "@climblive/lib/models";
  import {
    Table,
    EmptyState,
    useEvents,
    type ColumnDefinition,
  } from "@climblive/lib/components";
  import {
    competitorAssociationsQuery,
    recoveryActions,
  } from "@climblive/lib/queries";
  import { useQueryClient } from "@tanstack/svelte-query";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import { navigate } from "svelte-routing";
  import { competitorAccessUpdatedEventSchema } from "@climblive/lib/models";

  const {
    competitorId,
    competitionId,
  }: { competitorId: number; competitionId: string } = $props();
  const actions = recoveryActions(useQueryClient());
  const associations = $derived(competitorAssociationsQuery(competitorId));
  const { subscribeEvents, unsubscribeEvents } = useEvents();
  const watchAccess = () => {
    const subscription = subscribeEvents(
      [
        {
          competitionId,
          competitorId,
          eventTypes: { COMPETITOR_ACCESS_UPDATED: {} },
        },
      ],
      (_, event) => {
        const update = competitorAccessUpdatedEventSchema.parse(
          JSON.parse(event.data),
        );
        if (update.competitorId === competitorId) {
          void associations.refetch();
        }
      },
      {
        onOpen: () => {
          void associations.refetch();
        },
      },
    );
    return () => unsubscribeEvents(subscription);
  };
  let pending = $state(false);
  let error = $state("");
  let revokeIdentity = $state<string>();
  const columns: ColumnDefinition<CompetitorAssociation>[] = [
    { label: "Identity", mobile: true, render: identityName, width: "1fr" },
    { label: "Identity ID", mobile: false, render: identityId, width: "1fr" },
    { label: "", mobile: true, render: identityActions, width: "max-content" },
  ];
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

{#if error}<wa-callout variant="warning" role="alert">{error}</wa-callout>{/if}
<wa-button
  size="s"
  onclick={() =>
    navigate(
      `/admin/competitions/${competitionId}/competitors/${competitorId}/recovery`,
    )}
>
  Restore access
</wa-button>

<h3 class="associations-heading" {@attach watchAccess}>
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
  Remove access? Results and other identity associations will not change.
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
