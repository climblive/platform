<script lang="ts">
  import "@awesome.me/webawesome/dist/components/input/input.js";
  import "@awesome.me/webawesome/dist/components/otp-input/otp-input.js";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/breadcrumb/breadcrumb.js";
  import "@awesome.me/webawesome/dist/components/breadcrumb-item/breadcrumb-item.js";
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
  } from "@climblive/lib/queries";
  import { useQueryClient } from "@tanstack/svelte-query";
  import { isAxiosError } from "axios";
  import { navigate } from "svelte-routing";
  import RegistrationDeviceRow from "@/components/RegistrationDeviceRow.svelte";

  const { competitionId }: { competitionId: string } = $props();
  const competition = $derived(getCompetitionQuery(competitionId));
  const devices = $derived(registrationDevicesQuery(competitionId));
  const actions = deviceActions(useQueryClient());
  let pending = $state(false);
  let error = $state("");
  let message = $state("");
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

{#if competition.data}
  <wa-breadcrumb>
    <wa-breadcrumb-item
      onclick={() =>
        navigate(
          `/admin/organizers/${competition.data?.ownership.organizerId}/competitions`,
        )}
    >
      <wa-icon name="home"></wa-icon>
    </wa-breadcrumb-item>
    <wa-breadcrumb-item
      onclick={() => navigate(`/admin/competitions/${competitionId}`)}
    >
      {competition.data.name}
    </wa-breadcrumb-item>
    <wa-breadcrumb-item
      onclick={() => navigate(`/admin/competitions/${competitionId}/tickets`)}
    >
      Tickets
    </wa-breadcrumb-item>
    <wa-breadcrumb-item>Registration kiosks</wa-breadcrumb-item>
  </wa-breadcrumb>
{/if}
<h1>Registration kiosks</h1>
<p>
  On a separate kiosk device, like an iPad, open <a
    href="/kiosk"
    target="_blank"
    rel="noreferrer"
  >
    {location.origin}/kiosk
  </a>. Enter its pairing code below.
</p>
<p>
  Configure category end times before pairing. Kiosk access expires when the
  competition and its grace period end.
</p>
<form onsubmit={approve}>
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
    placeholder="Entrance iPad"
    required
    maxlength="64"
  ></wa-input>
  <wa-button type="submit" variant="brand" loading={pending}>
    Approve registration kiosk
  </wa-button>
</form>
{#if error}<p role="alert">{error}</p>{/if}
{#if message}<p role="status">{message}</p>{/if}
<h2>Paired devices</h2>
{#if devices.isError}<p role="alert">
    Unable to load devices. Check your competition access and connection.
  </p>
{:else if devices.isPending}<p>Loading devices…</p>
{:else if !devices.data?.length}<EmptyState
    title="No registration kiosks"
    description="Pair a dedicated kiosk to let competitors scan and register throughout the competition."
  />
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
  wa-breadcrumb {
    display: block;
    margin-block-end: var(--wa-space-m);
  }
</style>
