<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import KioskFullscreen from "@/components/KioskFullscreen.svelte";
  import { RotatingRegistrationQr } from "@climblive/lib/components";
  import type { PairingCode } from "@climblive/lib/models";
  import { deviceActions, devicePairingQuery } from "@climblive/lib/queries";
  import { useQueryClient } from "@tanstack/svelte-query";
  import { onMount } from "svelte";

  const client = useQueryClient();
  const status = devicePairingQuery();
  const actions = deviceActions(client);
  let code = $state<PairingCode>();
  let pending = $state(false);
  let checked = $state(false);
  let error = $state("");
  let now = $state(Date.now());
  let releaseOpen = $state(false);
  let fullscreen = $state(false);
  const release = async () => {
    pending = true;
    error = "";
    try {
      await actions.stop();
      code = undefined;
      releaseOpen = false;
      pending = false;
      await start();
    } catch {
      error = "Could not close this kiosk. Please try again.";
    } finally {
      pending = false;
    }
  };
  const device = $derived(status.data?.device);
  const start = async () => {
    if (pending) {
      return;
    }
    pending = true;
    error = "";
    try {
      code = await actions.start();
    } catch {
      error =
        "Could not create a pairing code. Please wait one minute and try again.";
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
      const pairing = await status.refetch();
      if (!active) {
        return;
      }
      if (pairing.isError) {
        throw pairing.error;
      }
      checked = true;
      if (!pairing.data?.device) {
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

<main class:pairing={!device}>
  {#if device}
    {#if device.active && now < device.expiresAt.getTime()}
      {#key device.competitionId}<RotatingRegistrationQr
          competitionId={device.competitionId}
          competitionName={device.competitionName}
        />{/key}
      <div class="controls">
        <KioskFullscreen competitionId={device.competitionId} bind:fullscreen />
        {#if !fullscreen}
          <wa-button
            size="s"
            appearance="plain"
            onclick={() => (releaseOpen = true)}
          >
            Close kiosk
          </wa-button>
        {/if}
      </div>
    {:else}<wa-callout variant="warning">
        This kiosk is no longer active. Ask the organizer for help.
      </wa-callout>
      <wa-button onclick={release} loading={pending}>Pair again</wa-button>
    {/if}
  {:else}
    {#if !checked}<p>Checking this device…</p>
    {:else}
      <h2>Pair registration kiosk</h2>
      <wa-callout variant="neutral">
        <wa-icon slot="icon" name="circle-info"></wa-icon>
        In admin, open your competition’s <strong>Registrations</strong> page
        and choose <strong>Add kiosk</strong>. Enter the pairing code below,
        give the kiosk a name, and choose <strong>Pair</strong>.
      </wa-callout>
      {#if code && now < code.expiresAt.getTime()}
        <label for="pairing-code">Pairing code</label>
        <output id="pairing-code" aria-label="Pairing code">
          {code.code.slice(0, 4)}-{code.code.slice(4)}
        </output>
      {:else if pending}<p role="status">Creating pairing code…</p>
      {:else if code}<wa-callout variant="warning">
          This pairing code has expired.
        </wa-callout>
        <wa-button onclick={start}>Try again</wa-button>
      {:else if error}<wa-button onclick={start}>Try again</wa-button>{/if}
    {/if}
  {/if}
  {#if error}<wa-callout variant="warning" role="alert">
      {error}
    </wa-callout>{/if}
  {#if device}
    <wa-dialog
      label="Close kiosk?"
      open={releaseOpen}
      onwa-after-hide={() => (releaseOpen = false)}
    >
      This kiosk will stop registering competitors for <strong>
        {device.competitionName}
      </strong>. You can then pair it with another competition.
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
        Close kiosk
      </wa-button>
    </wa-dialog>
  {/if}
</main>

<style>
  main {
    box-sizing: border-box;
    height: calc(100dvh - 3.5rem);
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: var(--wa-space-s);
    max-width: 1024px;
    margin-inline: auto;
    padding: var(--wa-space-m);
  }
  main:fullscreen {
    height: 100dvh;
    max-width: none;
    background: var(--wa-color-surface-default);
  }
  main.pairing {
    justify-content: flex-start;
  }
  output {
    display: block;
    box-sizing: border-box;
    align-self: flex-start;
    max-width: 100%;
    padding: var(--wa-space-s) var(--wa-space-m);
    border: var(--wa-panel-border-width) var(--wa-panel-border-style)
      var(--wa-color-surface-border);
    border-radius: var(--wa-panel-border-radius);
    font-family: monospace;
    font-size: clamp(2rem, 8vw, 4rem);
    font-weight: var(--wa-font-weight-bold);
    letter-spacing: 0.1em;
    margin: 0;
  }
  h2 {
    font-size: var(--wa-font-size-xl);
    margin: 0 0 var(--wa-space-xs);
  }
  .controls {
    display: flex;
    justify-content: center;
    gap: var(--wa-space-2xs);
    flex-shrink: 0;
  }
  wa-dialog {
    position: absolute;
  }
</style>
