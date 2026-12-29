<script lang="ts">
  import "@awesome.me/webawesome/dist/components/breadcrumb/breadcrumb.js";
  import "@awesome.me/webawesome/dist/components/breadcrumb-item/breadcrumb-item.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import Loader from "@/components/Loader.svelte";
  import RelativeTime from "@/components/RelativeTime.svelte";
  import "@awesome.me/webawesome/dist/components/badge/badge.js";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/copy-button/copy-button.js";
  import {
    EmptyState,
    Table,
    type ColumnDefinition,
  } from "@climblive/lib/components";
  import type { OrganizerInvite, IdentityProfile } from "@climblive/lib/models";
  import {
    createOrganizerInviteMutation,
    getOrganizerInvitesQuery,
    getOrganizerQuery,
    getSelfQuery,
    getIdentityProfilesByOrganizerQuery,
  } from "@climblive/lib/queries";
  import { toastError } from "@climblive/lib/utils";
  import { isAfter } from "date-fns";
  import { navigate } from "svelte-routing";
  import DeleteInvite from "./DeleteInvite.svelte";
  import EditOrganizer from "./EditOrganizer.svelte";

  interface Props {
    organizerId: number;
  }

  const { organizerId }: Props = $props();

  const invitesQuery = $derived(getOrganizerInvitesQuery(organizerId));
  const createInvite = $derived(createOrganizerInviteMutation(organizerId));
  const identitiesQuery = $derived(
    getIdentityProfilesByOrganizerQuery(organizerId),
  );
  const selfQuery = $derived(getSelfQuery());
  const organizerQuery = $derived(getOrganizerQuery(organizerId));

  const invites = $derived(invitesQuery.data);
  const identities = $derived(identitiesQuery.data);
  const self = $derived(selfQuery.data);
  const organizer = $derived(organizerQuery.data);

  const identityColumns: ColumnDefinition<IdentityProfile>[] = [
    {
      label: "Member",
      mobile: true,
      render: renderUsername,
      width: "1fr",
    },
  ];

  const inviteColumns: ColumnDefinition<OrganizerInvite>[] = [
    {
      label: "Invite link",
      mobile: true,
      render: renderCopyLink,
      width: "1fr",
    },
    {
      label: "Expires",
      mobile: true,
      render: renderExpiresAt,
      width: "max-content",
    },
    {
      mobile: true,
      render: renderControls,
      width: "max-content",
      align: "right",
    },
  ];

  const handleCreateInvite = () => {
    createInvite.mutate(undefined, {
      onError: (error) => toastError(error, "Failed to create invite."),
    });
  };
</script>

{#snippet renderUsername({ id, username, email }: IdentityProfile)}
  {email ?? username}
  {#if id === self?.id}
    <wa-badge variant="brand" pill>Me</wa-badge>
  {/if}
{/snippet}

{#snippet renderCopyLink({ id }: OrganizerInvite)}
  {@const link = `${location.protocol}//${location.host}/admin/invites/${id}`}
  <wa-copy-button value={link}></wa-copy-button>
  {link}
{/snippet}

{#snippet renderExpiresAt({ expiresAt }: OrganizerInvite)}
  {@const expired = isAfter(new Date(), expiresAt)}

  <span class={{ expired }}>
    <RelativeTime time={expiresAt} />
  </span>
{/snippet}

{#snippet renderControls({ id }: OrganizerInvite)}
  <DeleteInvite inviteId={id}>
    {#snippet children({ deleteInvite })}
      <wa-button
        size="s"
        variant="danger"
        appearance="plain"
        onclick={deleteInvite}
      >
        <wa-icon name="trash" label={`Delete invite ${id}`}></wa-icon>
      </wa-button>
    {/snippet}
  </DeleteInvite>
{/snippet}

{#snippet createButton()}
  <wa-button
    variant="neutral"
    appearance="accent"
    onclick={handleCreateInvite}
    loading={createInvite.isPending}
  >
    Create invite
  </wa-button>
{/snippet}

<section>
  {#if invites === undefined || identities === undefined || organizer === undefined}
    <Loader />
  {:else}
    <div class="header">
      <wa-breadcrumb>
        <wa-breadcrumb-item onclick={() => navigate("./")}>
          <wa-icon name="home"></wa-icon>
        </wa-breadcrumb-item>
        <wa-breadcrumb-item
          class="truncate"
          title={organizer.name}
          onclick={() => navigate(`./organizers/${organizerId}`)}
        >
          {organizer.name}
        </wa-breadcrumb-item>
      </wa-breadcrumb>

      <EditOrganizer {organizerId} currentName={organizer.name}>
        {#snippet children({ editOrganizer })}
          <wa-button
            variant="neutral"
            appearance="plain"
            size="s"
            onclick={editOrganizer}
          >
            <wa-icon name="pencil" label="Edit name"></wa-icon>
          </wa-button>
        {/snippet}
      </EditOrganizer>
    </div>

    <h2>Co-organizers</h2>
    <Table columns={identityColumns} data={identities} getId={({ id }) => id}
    ></Table>

    <h2>Invites</h2>
    {#if invites.length > 0}
      {@render createButton()}
    {/if}

    {#if invites.length > 0}
      <Table columns={inviteColumns} data={invites} getId={({ id }) => id}
      ></Table>
    {:else}
      <EmptyState
        title="No invites yet"
        description="Create invites to allow other identities to join as co-organizers."
      >
        {#snippet actions()}
          {@render createButton()}
        {/snippet}
      </EmptyState>
    {/if}
  {/if}
</section>

<style>
  section {
    display: flex;
    flex-direction: column;
    align-items: start;
    gap: var(--wa-space-m);
  }

  .header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--wa-space-xs);
    width: 100%;
  }

  .expired {
    color: var(--wa-color-danger);
  }
</style>
