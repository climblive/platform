<script lang="ts">
  import "@awesome.me/webawesome/dist/components/input/input.js";
  import "@awesome.me/webawesome/dist/components/otp-input/otp-input.js";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import "@awesome.me/webawesome/dist/components/badge/badge.js";
  import { serialize } from "@awesome.me/webawesome";
  import {
    EmptyState,
    Table,
    type ColumnDefinition,
  } from "@climblive/lib/components";
  import type { RegistrationDevice } from "@climblive/lib/models";
  import {
    deviceActions,
    registrationDevicesQuery,
    getCompetitionQuery,
    getCategoriesQuery,
  } from "@climblive/lib/queries";
  import { useQueryClient } from "@tanstack/svelte-query";
  import { isAxiosError } from "axios";
  import { onMount } from "svelte";
  import RegistrationDeviceRow from "@/components/RegistrationDeviceRow.svelte";

  const { competitionId }: { competitionId: string } = $props();
  const formId = $props.id();
  const competition = $derived(getCompetitionQuery(competitionId));
  const categories = $derived(getCategoriesQuery(competitionId));
  const devices = $derived(registrationDevicesQuery(competitionId));
  const actions = deviceActions(useQueryClient());
  let pending = $state(false);
  let error = $state("");
  let message = $state("");
  let open = $state(false);
  let now = $state(Date.now());
  onMount(() => {
    const timer = setInterval(() => {
      now = Date.now();
    }, 1000);
    return () => clearInterval(timer);
  });
  const registrationEnd = $derived(
    categories.data?.length
      ? Math.max(...categories.data.map(({ timeEnd }) => timeEnd.getTime()))
      : undefined,
  );
  const accessEnd = $derived(
    competition.data?.timeEnd
      ? competition.data.timeEnd.getTime() +
          competition.data.gracePeriod / 1_000_000
      : undefined,
  );
  const warning = $derived.by(() => {
    if (
      competition.data?.archivedAt ||
      (accessEnd !== undefined && now >= accessEnd)
    ) {
      return "Kiosk access has ended. Pairing and kiosk registration are no longer available for this competition.";
    }
    if (registrationEnd !== undefined && now >= registrationEnd) {
      return "All categories have ended. Kiosk registration is no longer possible, even if kiosk access remains active through the grace period.";
    }
    if (registrationEnd !== undefined && registrationEnd - now <= 5 * 60_000) {
      return "Registration closes within five minutes. New kiosk registrations will fail after the final category ends.";
    }
    if (competition.data && !accessEnd) {
      return "Kiosk access is unavailable until category end times are configured.";
    }
    return "";
  });
  const columns: ColumnDefinition<RegistrationDevice>[] = [
    { label: "Name", mobile: true, render: deviceName, width: "1fr" },
    {
      label: "Status",
      mobile: true,
      render: deviceStatus,
      width: "max-content",
    },
    {
      label: "Expires",
      mobile: false,
      render: deviceExpiry,
      width: "max-content",
    },
    {
      label: "",
      mobile: true,
      render: deviceActionsMenu,
      width: "max-content",
    },
  ];
  const approve = async (event: SubmitEvent) => {
    event.preventDefault();
    const form = event.currentTarget as HTMLFormElement;
    const values = serialize(form);
    pending = true;
    error = message = "";
    try {
      await actions.approve(
        competitionId,
        String(values.code ?? ""),
        String(values.name ?? ""),
      );
      form.reset();
      open = false;
      message = "Registration kiosk paired.";
    } catch (cause) {
      error =
        isAxiosError(cause) && cause.response?.status === 429
          ? "Too many attempts. Wait before trying again; hourly limits apply."
          : "Pairing failed. Check the code and competition end time. Pairing codes expire after five minutes.";
    } finally {
      pending = false;
    }
  };
</script>

{#snippet addButton()}
  <wa-button
    class="add-kiosk"
    onclick={() => {
      error = "";
      open = true;
    }}
  >
    <wa-icon slot="start" name="plus"></wa-icon>Add kiosk
  </wa-button>
{/snippet}

{#snippet deviceName(device: RegistrationDevice)}{device.name}{/snippet}
{#snippet deviceStatus(device: RegistrationDevice)}<wa-badge
    variant={device.revokedAt
      ? "danger"
      : device.active
        ? "success"
        : "neutral"}
  >
    {device.revokedAt
      ? "Revoked"
      : device.active
        ? "Active"
        : "Expired or inactive"}
  </wa-badge>{/snippet}
{#snippet deviceExpiry(
  device: RegistrationDevice,
)}{device.expiresAt.toLocaleString()}{/snippet}
{#snippet deviceActionsMenu(device: RegistrationDevice)}<RegistrationDeviceRow
    {device}
  />{/snippet}

<p class="description">
  Pair a dedicated kiosk like an iPad so competitors can scan a shared QR code
  to register for this competition.
</p>
{#if warning}<wa-callout variant="warning">
    <wa-icon slot="icon" name="triangle-exclamation"></wa-icon>{warning}
  </wa-callout>{/if}
{#if devices.data?.length}{@render addButton()}{/if}
<wa-dialog label="Add kiosk" {open} onwa-after-hide={() => (open = false)}>
  <p>
    On a separate kiosk device, like an iPad, open <a
      href="/kiosk"
      target="_blank"
      rel="noreferrer"
    >
      {location.origin}/kiosk
    </a>. Enter its pairing code below.
  </p>
  <form id={formId} onsubmit={approve}>
    <wa-otp-input
      name="code"
      label="Pairing code"
      required
      format="####-####"
      type="alphanumeric"
      case="upper"
      autocomplete="off"
      size="s"
    ></wa-otp-input>
    <wa-input
      name="name"
      label="Device name"
      value="Entrance iPad"
      required
      maxlength="64"
    ></wa-input>
    {#if error}<wa-callout variant="warning" role="alert">
        <wa-icon slot="icon" name="triangle-exclamation"></wa-icon>{error}
      </wa-callout>{/if}
  </form>
  <wa-button
    slot="footer"
    size="s"
    appearance="plain"
    disabled={pending}
    onclick={() => (open = false)}
  >
    Cancel
  </wa-button>
  <wa-button
    slot="footer"
    size="s"
    type="submit"
    form={formId}
    variant="brand"
    loading={pending}
  >
    Approve registration kiosk
  </wa-button>
</wa-dialog>
{#if message}<p role="status">{message}</p>{/if}
{#if devices.isError}<p role="alert">
    Unable to load devices. Check your competition access and connection.
  </p>
{:else if devices.isPending}<p>Loading devices…</p>
{:else if !devices.data?.length}<EmptyState
    title="No registration kiosks"
    description="Pair a dedicated kiosk like an iPad to let competitors scan and register throughout the competition."
  >
    {#snippet actions()}{@render addButton()}{/snippet}
  </EmptyState>
{:else}<Table
    {columns}
    data={devices.data}
    getId={({ identityId }) => identityId}
  />{/if}

<style>
  form {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--wa-space-m);
    margin-block: var(--wa-space-l);
  }
  wa-input {
    width: min(100%, 28rem);
  }
  wa-otp-input::part(segments) {
    flex-wrap: wrap;
  }
  wa-callout,
  .add-kiosk {
    margin-block-end: var(--wa-space-m);
  }
  .description {
    color: var(--wa-color-text-quiet);
  }
</style>
