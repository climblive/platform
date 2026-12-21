<script lang="ts">
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import Loader from "@/components/Loader.svelte";
  import ResourceUsage from "@/components/ResourceUsage.svelte";
  import { type WaSelectEvent } from "@awesome.me/webawesome";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import WaDropdownItem from "@awesome.me/webawesome/dist/components/dropdown-item/dropdown-item.js";
  import "@awesome.me/webawesome/dist/components/dropdown/dropdown.js";
  import "@awesome.me/webawesome/dist/components/tooltip/tooltip.js";
  import {
    EmptyState,
    Table,
    type ColumnDefinition,
  } from "@climblive/lib/components";
  import type { Raffle } from "@climblive/lib/models";
  import {
    createRaffleMutation,
    getRafflesQuery,
  } from "@climblive/lib/queries";
  import { toastError } from "@climblive/lib/utils";
  import { Link, navigate } from "svelte-routing";
  import DeleteRaffle from "./DeleteRaffle.svelte";

  const maxRaffles = 50;
  const createButtonId = $props.id();

  interface Props {
    competitionId: string;
  }

  let { competitionId }: Props = $props();

  const rafflesQuery = $derived(getRafflesQuery(competitionId));
  const createRaffle = $derived(createRaffleMutation(competitionId));

  let raffles = $derived(rafflesQuery.data);

  const limitReached = $derived(
    raffles !== undefined && raffles.length >= maxRaffles,
  );

  const handleCreateRaffle = () => {
    createRaffle.mutate(undefined, {
      onSuccess: (raffle: Raffle) => navigate(`/admin/raffles/${raffle.id}`),
      onError: (error) => toastError(error, "Failed to create raffle."),
    });
  };

  const columns: ColumnDefinition<Raffle>[] = [
    {
      label: "Name",
      mobile: true,
      render: renderName,
    },
    {
      mobile: true,
      render: renderControls,
      align: "right",
      width: "max-content",
    },
  ];
</script>

{#snippet renderName({ id }: Raffle)}
  <Link to={`/admin/raffles/${id}`}>Raffle {id}</Link>
{/snippet}

{#snippet renderControls({ id }: Raffle)}
  <DeleteRaffle raffleId={id}>
    {#snippet children({ deleteRaffle })}
      <wa-dropdown
        onwa-select={(event: WaSelectEvent) => {
          if ((event.detail.item as WaDropdownItem).value === "delete") {
            deleteRaffle();
          }
        }}
      >
        <wa-button slot="trigger" size="s" appearance="plain">
          <wa-icon name="ellipsis-vertical" label="Actions"></wa-icon>
        </wa-button>
        <wa-dropdown-item value="delete" variant="danger">
          <wa-icon slot="icon" name="trash"></wa-icon>
          Delete
        </wa-dropdown-item>
      </wa-dropdown>
    {/snippet}
  </DeleteRaffle>
{/snippet}

{#snippet createButton()}
  <ResourceUsage count={raffles?.length} limit={maxRaffles} label="Raffles">
    <wa-button
      id={createButtonId}
      variant="neutral"
      appearance="accent"
      disabled={limitReached}
      onclick={handleCreateRaffle}
    >
      Start new raffle
    </wa-button>
    {#if limitReached}
      <wa-tooltip for={createButtonId} placement="top-start">
        Limit of {maxRaffles} raffles per competition reached.
      </wa-tooltip>
    {/if}
  </ResourceUsage>
{/snippet}

<p class="copy">
  Raffles are used to draw prize winners. They are typically held after the
  competition has ended.
</p>

<section>
  {#if raffles === undefined}
    <Loader />
  {:else if raffles.length > 0}
    {@render createButton()}
    <Table {columns} data={raffles} getId={({ id }) => id}></Table>
  {:else}
    <EmptyState
      title="No raffles yet"
      description="Start a new raffle to hand out some prizes."
    >
      {#snippet actions()}
        {@render createButton()}
      {/snippet}
    </EmptyState>
  {/if}
</section>

<style>
  section {
    display: flex;
    flex-direction: column;
    align-items: start;
    gap: var(--wa-space-m);
  }

  .copy {
    color: var(--wa-color-text-quiet);
  }
</style>
