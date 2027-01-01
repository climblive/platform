<script lang="ts">
  import CreateTicketsDialog from "@/components/CreateTicketsDialog.svelte";
  import Loader from "@/components/Loader.svelte";
  import PrintedTicket from "@/components/Ticket.svelte";
  import RegistrationCapacity from "@/components/RegistrationCapacity.svelte";
  import RegistrationDevices from "./RegistrationDevices.svelte";
  import "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import "@awesome.me/webawesome/dist/components/badge/badge.js";
  import "@awesome.me/webawesome/dist/components/breadcrumb-item/breadcrumb-item.js";
  import "@awesome.me/webawesome/dist/components/breadcrumb/breadcrumb.js";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/checkbox/checkbox.js";
  import type WaCheckbox from "@awesome.me/webawesome/dist/components/checkbox/checkbox.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import "@awesome.me/webawesome/dist/components/switch/switch.js";
  import type WaSwitch from "@awesome.me/webawesome/dist/components/switch/switch.js";
  import {
    EmptyState,
    RegistrationCode,
    Table,
    type ColumnDefinition,
  } from "@climblive/lib/components";
  import type { Ticket } from "@climblive/lib/models";
  import {
    getTicketsByCompetitionQuery,
    getCompetitionQuery,
  } from "@climblive/lib/queries";
  import { Link, navigate } from "svelte-routing";

  const maxTickets = 500;

  interface Props {
    competitionId: string;
  }

  const { competitionId }: Props = $props();

  const competitionQuery = $derived(getCompetitionQuery(competitionId));
  const competitorsQuery = $derived(
    getTicketsByCompetitionQuery(competitionId),
  );

  const competition = $derived(competitionQuery.data);
  const competitors = $derived(competitorsQuery.data);

  let createTicketsDialog: CreateTicketsDialog | undefined = $state();

  const remainingCodes = $derived(
    competitors === undefined ? undefined : maxTickets - competitors.length,
  );

  let showUnusedOnly = $state(false);
  let previewTicket = $state<Ticket>();
  let selectionStartId: number | undefined = $state(undefined);
  let selectionEndId: number | undefined = $state(undefined);

  const filteredCompetitors = $derived.by(() => {
    if (!competitors) {
      return undefined;
    }

    const sorted = [...competitors].sort((a, b) => a.number - b.number);

    if (showUnusedOnly) {
      return sorted.filter(({ claimedAt }) => claimedAt === undefined);
    }

    return sorted;
  });

  const selectedCount = $derived.by(() => {
    const from = selectionStartId;
    const to = selectionEndId;

    if (from === undefined || to === undefined || !filteredCompetitors) {
      return 0;
    }

    return filteredCompetitors.filter(({ number }) => isSelected(number))
      .length;
  });

  const isSelected = (id: number): boolean => {
    return (
      selectionStartId !== undefined &&
      selectionEndId !== undefined &&
      id >= selectionStartId &&
      id <= selectionEndId
    );
  };

  const isLocked = (id: number): boolean => {
    return isSelected(id) && id !== selectionStartId && id !== selectionEndId;
  };

  const handleToggleUnusedOnly = (event: InputEvent) => {
    showUnusedOnly = (event.target as WaSwitch).checked;
    selectionStartId = undefined;
    selectionEndId = undefined;
  };

  const handleCheckboxChange = (id: number, event: InputEvent) => {
    const checkbox = event.target as WaCheckbox;

    if (checkbox.checked) {
      selectionStartId = Math.min(selectionStartId ?? id, id);
      selectionEndId = Math.max(selectionEndId ?? id, id);
    } else if (id === selectionStartId && id === selectionEndId) {
      selectionStartId = undefined;
      selectionEndId = undefined;
    } else if (id === selectionStartId) {
      selectionStartId = filteredCompetitors?.find(
        (c) => c.number > id,
      )?.number;
    } else if (id === selectionEndId) {
      selectionEndId = filteredCompetitors?.findLast(
        (c) => c.number < id,
      )?.number;
    }
  };

  const allSelected = $derived(
    filteredCompetitors !== undefined &&
      filteredCompetitors.length > 0 &&
      selectedCount === filteredCompetitors.length,
  );

  const handleToggleSelectAll = (event: InputEvent) => {
    const checkbox = event.target as WaCheckbox;

    if (
      checkbox.checked &&
      filteredCompetitors &&
      filteredCompetitors.length > 0
    ) {
      selectionStartId = filteredCompetitors[0].number;
      selectionEndId =
        filteredCompetitors[filteredCompetitors.length - 1].number;
    } else {
      selectionStartId = undefined;
      selectionEndId = undefined;
    }
  };

  const printUrl = $derived.by(() => {
    if (selectionStartId === undefined || selectionEndId === undefined) {
      return undefined;
    }

    return `/admin/competitions/${competitionId}/tickets/print?from=${selectionStartId}&to=${selectionEndId}`;
  });

  const handleCreated = (newCompetitors: Ticket[]) => {
    const ids = newCompetitors.map(({ number }) => number);
    selectionStartId = Math.min(...ids);
    selectionEndId = Math.max(...ids);
  };

  const columns: ColumnDefinition<Ticket>[] = [
    {
      label: renderSelectAll,
      mobile: true,
      render: renderCheckbox,
      width: "max-content",
    },
    {
      label: "№",
      mobile: false,
      render: renderTicketNumber,
      width: "max-content",
    },
    {
      label: "Code",
      mobile: true,
      render: renderRegistrationCode,
      width: "max-content",
    },
    {
      label: "Status",
      mobile: true,
      render: renderUsed,
      width: "1fr",
      align: "right",
    },
  ];
</script>

{#snippet renderSelectAll()}
  <wa-checkbox
    size="s"
    checked={allSelected}
    indeterminate={selectedCount > 0 && !allSelected}
    onchange={handleToggleSelectAll}
  ></wa-checkbox>
{/snippet}

{#snippet renderCheckbox(competitor: Ticket)}
  <wa-checkbox
    size="s"
    checked={isSelected(competitor.number)}
    disabled={isLocked(competitor.number)}
    onchange={(e: InputEvent) => handleCheckboxChange(competitor.number, e)}
  ></wa-checkbox>
{/snippet}

{#snippet renderTicketNumber({ number }: Ticket)}
  #{number.toString().padStart(6, "0")}
{/snippet}

{#snippet renderRegistrationCode({
  id,
  competitorId,
  registrationCode,
}: Ticket)}
  {#if competitorId}
    <Link
      to={`/admin/competitions/${competitionId}/competitors/${competitorId}`}
    >
      <wa-icon name="qrcode"></wa-icon>
      <span class="regcode"><RegistrationCode code={registrationCode} /></span>
    </Link>
  {:else}
    <button
      class="ticket-code"
      type="button"
      onclick={() => {
        previewTicket = competitors?.find((ticket) => ticket.id === id);
      }}
    >
      <wa-icon name="qrcode"></wa-icon>
      <span class="regcode"><RegistrationCode code={registrationCode} /></span>
    </button>
  {/if}
{/snippet}

{#snippet renderUsed({ claimedAt }: Ticket)}
  {#if claimedAt}
    <wa-badge variant="success">
      <wa-icon slot="start" name="user-check"></wa-icon>Registered
    </wa-badge>
  {:else}
    <wa-badge variant="neutral" appearance="filled">Unused</wa-badge>
  {/if}
{/snippet}

{#snippet createButton()}
  <wa-button
    size="s"
    variant="neutral"
    appearance="accent"
    onclick={() => createTicketsDialog?.open()}
    disabled={remainingCodes === undefined || remainingCodes === 0}
  >
    <wa-icon slot="start" name="plus"></wa-icon>
    Create tickets
  </wa-button>
{/snippet}

{#if competition}
  <wa-breadcrumb>
    <wa-breadcrumb-item
      onclick={() =>
        navigate(
          `/admin/organizers/${competition.ownership.organizerId}/competitions`,
        )}
    >
      <wa-icon name="home"></wa-icon>
    </wa-breadcrumb-item>
    <wa-breadcrumb-item
      class="truncate"
      title={competition.name}
      onclick={() => navigate(`/admin/competitions/${competitionId}`)}
    >
      {competition.name}
    </wa-breadcrumb-item>
    <wa-breadcrumb-item>Registrations</wa-breadcrumb-item>
  </wa-breadcrumb>

  <h1>Registrations</h1>
  <RegistrationCapacity {competitionId} />
  <h2>Registration kiosks</h2>
  <RegistrationDevices {competitionId} />

  <h2>Printed tickets</h2>
  <p class="copy">
    Printed tickets are distributed on site and allows competitors to enter your
    competition using a registration code.
  </p>

  {#if competitors && competitors.length > 0}
    <div class="controls">
      <div class="selection-actions">
        {@render createButton()}
        <a href={printUrl} target="_blank">
          <wa-button
            size="s"
            appearance="outlined"
            disabled={selectedCount === 0}
          >
            <wa-icon name="print" slot="start"></wa-icon>
            Print selected
            {#if selectedCount > 0}
              <wa-badge variant="neutral" pill>{selectedCount}</wa-badge>
            {/if}
          </wa-button>
        </a>
      </div>

      <wa-switch
        size="s"
        checked={showUnusedOnly}
        onchange={handleToggleUnusedOnly}
      >
        Show unused only
      </wa-switch>
    </div>
  {/if}

  <CreateTicketsDialog
    bind:this={createTicketsDialog}
    {competitionId}
    {remainingCodes}
    onCreated={handleCreated}
  />

  {#if filteredCompetitors === undefined}
    <Loader />
  {:else if filteredCompetitors.length > 0}
    <Table {columns} data={filteredCompetitors} getId={({ id }) => id}></Table>
  {:else if competitors?.length === 0}
    <EmptyState
      title="No tickets yet"
      description="Create tickets to let competitors register for your competition."
    >
      {#snippet actions()}
        {@render createButton()}
      {/snippet}
    </EmptyState>
  {:else}
    <EmptyState
      title="No unused tickets"
      description="All tickets have been used. Turn off the filter to see all tickets."
    />
  {/if}
  <wa-dialog
    class="ticket-preview"
    label="Printed ticket preview"
    open={!!previewTicket}
    onwa-after-hide={(event: Event) => {
      if (event.target === event.currentTarget) {
        previewTicket = undefined;
      }
    }}
  >
    {#if previewTicket}<PrintedTicket
        competitionName={competition.name}
        registrationCode={previewTicket.registrationCode}
        ticketNumber={previewTicket.number}
      />{/if}
    <wa-button
      slot="footer"
      size="s"
      onclick={() => {
        previewTicket = undefined;
      }}
    >
      Close preview
    </wa-button>
  </wa-dialog>
{/if}

<style>
  .ticket-preview {
    --width: calc(
      18cm + 2 * var(--wa-space-l) + 2 * var(--wa-space-s) + 2 *
        var(--wa-border-width-s)
    );
  }
  wa-breadcrumb {
    margin-block-end: var(--wa-space-m);
    display: block;
  }

  .controls {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: var(--wa-space-s);
    margin-block-end: var(--wa-space-m);
  }

  .selection-actions {
    display: flex;
    gap: var(--wa-space-xs);
    align-items: center;
  }

  .regcode {
    font-family: monospace;
    font-size: var(--wa-font-size-m);
  }
  .ticket-code {
    display: inline-flex;
    align-items: center;
    gap: var(--wa-space-xs);
    border: 0;
    padding: 0;
    background: none;
    color: var(--wa-color-text-link);
    cursor: pointer;
  }
  .copy {
    color: var(--wa-color-text-quiet);
    margin-bottom: var(--wa-space-m);
  }

  wa-badge {
    font-size: var(--wa-font-size-xs);
  }
</style>
