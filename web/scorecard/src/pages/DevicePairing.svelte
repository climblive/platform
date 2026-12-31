<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import "@awesome.me/webawesome/dist/components/progress-bar/progress-bar.js";
  import KioskFullscreen from "@/components/KioskFullscreen.svelte";
  import {
    FullLogo,
    RotatingRegistrationQr,
    ResetDeviceDialog,
  } from "@climblive/lib/components";
  import type { PairingCode } from "@climblive/lib/models";
  import {
    deviceActions,
    devicePairingQuery,
    resolveCurrentIdentity,
    sessionActions,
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
  let named = $state(false);
  let releaseOpen = $state(false);
  let fullscreen = $state(false);
  const resetDevice = async () => {
    await sessionActions(client).logout();
    client.clear();
    location.replace("/kiosk");
  };
  const release = async () => {
    pending = true;
    error = "";
    try {
      await resetDevice();
    } catch {
      error = "Could not release this device. Please try again.";
    } finally {
      pending = false;
    }
  };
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
    const root = document.documentElement;
    const wasDark = root.classList.contains("wa-dark");
    const wasLight = root.classList.contains("wa-light");
    root.classList.remove("wa-dark");
    root.classList.add("wa-light");
    let wakeLock: WakeLockSentinel | undefined;
    let requesting = false;
    const keepAwake = async () => {
      if (
        !active ||
        document.hidden ||
        !navigator.wakeLock ||
        wakeLock ||
        requesting
      ) {
        return;
      }
      requesting = true;
      try {
        const lock = await navigator.wakeLock.request("screen");
        if (!active) {
          await lock.release();
          return;
        }
        wakeLock = lock;
        lock.addEventListener("release", () => {
          if (wakeLock === lock) {
            wakeLock = undefined;
          }
        });
      } catch {
        return;
      } finally {
        requesting = false;
      }
    };
    const visibility = () => {
      void keepAwake();
    };
    document.addEventListener("visibilitychange", visibility);
    document.addEventListener("fullscreenchange", visibility);
    void keepAwake();
    const timer = setInterval(() => {
      now = Date.now();
    }, 1000);
    const initialize = async () => {
      const identity = await resolveCurrentIdentity(client);
      named = !!identity?.email;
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
      document.removeEventListener("visibilitychange", visibility);
      document.removeEventListener("fullscreenchange", visibility);
      void wakeLock?.release().catch(() => undefined);
      root.classList.toggle("wa-dark", wasDark);
      root.classList.toggle("wa-light", wasLight);
      code = undefined;
    };
  });
</script>

<main>
  <header><FullLogo /></header>
  {#if device}
    {#if device.active && now < device.expiresAt.getTime()}
      {#key device.competitionId}<RotatingRegistrationQr
          competitionId={device.competitionId}
          competitionName={device.competitionName}
        />{/key}
      <KioskFullscreen competitionId={device.competitionId} bind:fullscreen />
      {#if !fullscreen}
        <wa-button
          size="s"
          appearance="plain"
          onclick={() => (releaseOpen = true)}
        >
          Release kiosk
        </wa-button>
      {/if}
    {:else}<wa-callout variant="warning">
        This kiosk is no longer active. Ask the organizer for help.
      </wa-callout>
      <wa-button onclick={release} loading={pending}>Pair again</wa-button>
    {/if}
  {:else}
    <h1>Set up a registration kiosk</h1>
    <wa-callout variant="warning">
      <wa-icon slot="icon" name="triangle-exclamation"></wa-icon>
      {#if blocked}
        This browser is already signed in and cannot be used as a kiosk. Use a
        dedicated, unattended device, like an iPad.
      {:else}
        Make sure to use a dedicated, unattended device, like an iPad, for
        kiosks.
      {/if}
    </wa-callout>
    {#if !checked}<p>Checking this device…</p>
    {:else if blocked}
      <wa-button size="s" onclick={() => (releaseOpen = true)}>
        {named ? "Sign out" : "Reset device"}
      </wa-button>
    {:else}
      {#if code && now < code.expiresAt.getTime()}
        <h2>Pairing code</h2>
        <output aria-label="Pairing code">
          {code.code.slice(0, 4)}-{code.code.slice(4)}
        </output>
        <div class="approval">
          <p>Waiting for organizer approval…</p>
          <wa-progress-bar indeterminate label="Waiting for organizer approval"
          ></wa-progress-bar>
        </div>
        <p>
          On your own phone, open the competition’s Registrations → Kiosks → Add
          kiosk and enter this code.
        </p>
      {:else if pending}<p role="status">Creating pairing code…</p>
      {:else if code}<p>This pairing code has expired.</p>
        <wa-button onclick={start}>Try again</wa-button>
      {:else if error}<wa-button onclick={start}>Try again</wa-button>{/if}
    {/if}
  {/if}
  {#if error}<wa-callout variant="warning" role="alert">
      {error}
    </wa-callout>{/if}
  {#if !device && !named}
    <ResetDeviceDialog bind:open={releaseOpen} reset={resetDevice} />
  {:else}
    <wa-dialog
      label={device ? "Release kiosk?" : "Sign out?"}
      open={releaseOpen}
      onwa-after-hide={() => (releaseOpen = false)}
    >
      <wa-callout variant="warning">
        {#if device}This kiosk will stop registering competitors for <strong>
            {device.competitionName}
          </strong>. You can then pair it with another competition.
        {:else}Sign out of your account on this browser before setting up a
          kiosk.
        {/if}
      </wa-callout>
      <wa-button
        slot="footer"
        appearance="plain"
        disabled={pending}
        onclick={() => (releaseOpen = false)}
      >
        Cancel
      </wa-button>
      <wa-button
        slot="footer"
        variant="danger"
        loading={pending}
        onclick={release}
      >
        {device ? "Release kiosk" : "Sign out"}
      </wa-button>
    </wa-dialog>
  {/if}
</main>

<style>
  main {
    box-sizing: border-box;
    min-height: 100dvh;
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: var(--wa-space-s);
    max-width: 48rem;
    margin-inline: auto;
    padding: var(--wa-space-l);
    text-align: center;
  }
  wa-progress-bar {
    display: block;
    width: 100%;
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
    margin-block: 0 var(--wa-space-s);
  }
  h2 {
    margin-block-end: 0;
  }
  .approval {
    display: grid;
    gap: var(--wa-space-2xs);
    width: min(100%, 24rem);
    align-self: center;
  }
  .approval p {
    margin: 0;
  }
</style>
