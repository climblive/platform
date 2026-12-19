<script lang="ts">
  import "@awesome.me/webawesome/dist/components/breadcrumb/breadcrumb.js";
  import "@awesome.me/webawesome/dist/components/breadcrumb-item/breadcrumb-item.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import Loader from "@/components/Loader.svelte";
  import RelativeTime from "@/components/RelativeTime.svelte";
  import "@awesome.me/webawesome/dist/components/badge/badge.js";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/copy-button/copy-button.js";
  import {
    EmptyState,
    Table,
    type ColumnDefinition,
  } from "@climblive/lib/components";
  import type { OrganizerInvite, User } from "@climblive/lib/models";
  import {
    createOrganizerInviteMutation,
    getOrganizerInvitesQuery,
    getOrganizerQuery,
    getSelfQuery,
    getUsersByOrganizerQuery,
  } from "@climblive/lib/queries";
  import { toastError } from "@climblive/lib/utils";
  import { isAfter } from "date-fns";
  import { navigate } from "svelte-routing";
  import DeleteInvite from "./DeleteInvite.svelte";
  import EditOrganizer from "./EditOrganizer.svelte";
  import LeaveOrganizer from "./LeaveOrganizer.svelte";

  interface Props {
    organizerId: number;
  }

  const { organizerId }: Props = $props();

  const invitesQuery = $derived(getOrganizerInvitesQuery(organizerId));
  const createInvite = $derived(createOrganizerInviteMutation(organizerId));
  const usersQuery = $derived(getUsersByOrganizerQuery(organizerId));
  const selfQuery = $derived(getSelfQuery());
  const organizerQuery = $derived(getOrganizerQuery(organizerId));

  const invites = $derived(invitesQuery.data);
  const users = $derived(usersQuery.data);
  const self = $derived(selfQuery.data);
  const organizer = $derived(organizerQuery.data);

  const userColumns: ColumnDefinition<User>[] = [
    {
      label: "User",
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

{#snippet renderUsername({ id, username }: User)}
  {username}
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

{#if invites === undefined || users === undefined || organizer === undefined}
  <Loader />
{:else}
  <div class="header">
    <wa-breadcrumb>
      <wa-breadcrumb-item onclick={() => navigate("./")}>
        <wa-icon name="home"></wa-icon>
      </wa-breadcrumb-item>
      <wa-breadcrumb-item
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
  <Table columns={userColumns} data={users} getId={({ id }) => id}></Table>

  <h2>Invites</h2>
  {#if invites.length > 0}
    <section>
      {@render createButton()}
      <Table columns={inviteColumns} data={invites} getId={({ id }) => id}
      ></Table>
    </section>
  {:else}
    <EmptyState
      title="No invites yet"
      description="Create invites to allow other users to join as co-organizers."
    >
      {#snippet actions()}
        {@render createButton()}
      {/snippet}
    </EmptyState>
  {/if}

  {#if users.some(({ id }) => id === self?.id)}
    <h2>Leave organizer</h2>
    {#if users.length === 1}
      <wa-callout variant="warning">
        <wa-icon slot="icon" name="triangle-exclamation"></wa-icon>
        You cannot leave as the last member. Invite a co-organizer first.
      </wa-callout>
    {/if}
    <LeaveOrganizer {organizerId} organizerName={organizer.name}>
      {#snippet children({ leaveOrganizer })}
        <wa-button
          variant="danger"
          appearance="outlined"
          size="s"
          disabled={users.length === 1}
          onclick={leaveOrganizer}
        >
          <wa-icon slot="start" name="right-from-bracket"></wa-icon>
          Leave organizer
        </wa-button>
      {/snippet}
    </LeaveOrganizer>
  {/if}
{/if}

<style>
  h2 {
    margin-block-start: var(--wa-space-xl);
  }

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
  }

  .expired {
    color: var(--wa-color-danger);
  }

  wa-callout {
    margin-block-end: var(--wa-space-m);
  }
</style>
