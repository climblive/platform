<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import { FullLogo, RotatingRegistrationQr } from "@climblive/lib/components";
  import type { PairingCode } from "@climblive/lib/models";
  import {
    deviceActions,
    devicePairingQuery,
    resolveCurrentIdentity,
  } from "@climblive/lib/queries";
  import { useQueryClient } from "@tanstack/svelte-query";
  import { isAxiosError } from "axios";
  import { onMount } from "svelte";

  const client = useQueryClient();
  const status = devicePairingQuery();
  const actions = deviceActions(client);
  let code = $state<PairingCode>();
  let pending = $state(false);
  let blocked = $state(false);
  let checked = $state(false);
  let error = $state("");
  let now = $state(Date.now());
  const device = $derived(status.data?.device);
  const start = async () => {
    if (pending || blocked) {
      return;
    }
    pending = true;
    error = "";
    try {
      code = await actions.start();
    } catch (cause) {
      blocked =
        isAxiosError(cause) &&
        cause.response?.data?.code === "dedicated_device_required";
      error = blocked
        ? "This browser is already signed in. Use a separate, unattended device for registration."
        : "Could not create a pairing code. Please wait one minute and try again.";
    } finally {
      pending = false;
    }
  };
  onMount(() => {
    let active = true;
    const timer = setInterval(() => {
      now = Date.now();
    }, 1000);
    const initialize = async () => {
      const identity = await resolveCurrentIdentity(client);
      const pairing = await status.refetch();
      if (!active) {
        return;
      }
      if (pairing.isError) {
        throw pairing.error;
      }
      blocked = !!identity && !pairing.data;
      checked = true;
      if (!blocked && !pairing.data?.device) {
        await start();
      }
    };
    initialize().catch(() => {
      if (active) {
        error =
          "Unable to check this device. Check your connection and reload.";
      }
    });
    return () => {
      active = false;
      clearInterval(timer);
      code = undefined;
    };
  });
</script>

<main>
  <header><FullLogo /></header>
  {#if device}
    <h1>{device.competitionName}</h1>
    {#if device.active && now < device.expiresAt.getTime()}
      {#key device.competitionId}<RotatingRegistrationQr
          competitionId={device.competitionId}
        />{/key}
    {:else}<wa-callout variant="warning">
        This kiosk is no longer active. Ask the organizer for help.
      </wa-callout>{/if}
  {:else}
    <h1>Set up a registration kiosk</h1>
    <wa-callout variant="warning">
      <wa-icon slot="icon" name="triangle-exclamation"></wa-icon>
      {#if blocked}This browser is already signed in and cannot be used as a
        kiosk.
      {/if}
      Use a dedicated, unattended device, like an iPad, for competitor registration.
    </wa-callout>
    {#if !checked}<p>Checking this device…</p>
    {:else if !blocked}
      {#if code && now < code.expiresAt.getTime()}
        <h2>Pairing code</h2>
        <output aria-label="Pairing code">
          {code.code.slice(0, 4)}-{code.code.slice(4)}
        </output>
        <p>
          On your own phone, open the competition’s tickets → Manage
          registration kiosks and enter this code.
        </p>
        <p>Waiting for organizer approval…</p>
      {:else if pending}<p role="status">Creating pairing code…</p>
      {:else if code}<p>This pairing code has expired.</p>
        <wa-button onclick={start}>Try again</wa-button>
      {:else if error}<wa-button onclick={start}>Try again</wa-button>{/if}
    {/if}
  {/if}
  {#if error}<p role="alert">{error}</p>{/if}
</main>

<style>
  main {
    max-width: 48rem;
    margin-inline: auto;
    padding: var(--wa-space-l);
    text-align: center;
  }
  header {
    height: var(--wa-font-size-2xl);
    margin-block-end: var(--wa-space-l);
  }
  output {
    display: block;
    font-family: monospace;
    font-size: clamp(2rem, 8vw, 4rem);
    font-weight: var(--wa-font-weight-bold);
    letter-spacing: 0.1em;
    margin-block: var(--wa-space-l);
  }
</style>
