<script lang="ts">
  import "@awesome.me/webawesome/dist/components/breadcrumb/breadcrumb.js";
  import "@awesome.me/webawesome/dist/components/breadcrumb-item/breadcrumb-item.js";
  import Loader from "@/components/Loader.svelte";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import { Table, type ColumnDefinition } from "@climblive/lib/components";
  import type { Organizer } from "@climblive/lib/models";
  import { getSelfQuery } from "@climblive/lib/queries";
  import { toastError } from "@climblive/lib/utils";
  import { getContext } from "svelte";
  import { navigate } from "svelte-routing";
  import type { Authenticator } from "../authenticator.svelte";

  const selfQuery = $derived(getSelfQuery());
  const self = $derived(selfQuery.data);
  const authenticator = getContext<Authenticator>("authenticator");

  const organizerColumns: ColumnDefinition<Organizer>[] = [
    {
      label: "Name",
      mobile: true,
      render: renderOrganizerName,
      width: "1fr",
    },
    {
      label: "",
      mobile: true,
      render: renderOrganizerActions,
      width: "max-content",
      align: "right",
    },
  ];
</script>

{#snippet renderOrganizerName({ name }: Organizer)}
  {name}
{/snippet}

{#snippet renderOrganizerActions({ id, name }: Organizer)}
  <wa-button
    size="s"
    appearance="plain"
    onclick={() => navigate(`/admin/organizers/${id}`)}
  >
    <wa-icon
      slot="start"
      name="gear"
      label={`Open settings for organizer ${name}`}
    ></wa-icon>
    Settings
  </wa-button>
{/snippet}

{#if self === undefined}
  <Loader />
{:else}
  <wa-breadcrumb>
    <wa-breadcrumb-item onclick={() => navigate("./")}>
      <wa-icon name="home"></wa-icon>
    </wa-breadcrumb-item>
    <wa-breadcrumb-item>Profile</wa-breadcrumb-item>
  </wa-breadcrumb>

  <h1>Profile</h1>

  <wa-callout variant="neutral">
    <wa-icon slot="icon" name="user"></wa-icon>
    <span>
      You are signed in as <strong>
        {authenticator.identity?.email ?? self.username}
      </strong>.
    </span>
    <wa-button
      variant="neutral"
      appearance="outlined"
      size="s"
      onclick={() =>
        authenticator
          .logout()
          .catch((error) =>
            toastError(error, "Sign-out failed. Please try again."),
          )}
    >
      <wa-icon slot="start" name="right-from-bracket"></wa-icon>
      Sign out
    </wa-button>
  </wa-callout>

  <div>
    <h2>Organizers</h2>
    <Table
      columns={organizerColumns}
      data={self.organizers}
      getId={({ id }) => id}
    ></Table>
  </div>

  <h2>Remove account</h2>
  <wa-callout variant="warning">
    <wa-icon slot="icon" name="triangle-exclamation"></wa-icon>
    To remove your account, please contact support at
    <a href="mailto:info@climblive.com">info@climblive.com</a>.
  </wa-callout>
{/if}

<style>
  h2 {
    margin-block-start: var(--wa-space-xl);
  }

  wa-callout[variant="neutral"]::part(message) {
    display: flex;
    gap: var(--wa-space-xs);
    align-items: center;
    justify-content: space-between;
  }
</style>
