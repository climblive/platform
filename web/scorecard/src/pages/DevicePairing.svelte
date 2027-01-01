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
    SignOutDialog,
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
  let email = $state<string>();
  const named = $derived(!!email);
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
      error = "Could not close this kiosk. Please try again.";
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
      email = identity?.email;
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
    {:else if blocked}
      <p>
        This browser is already signed in and cannot be used as a kiosk. Use a
        dedicated, unattended device, like an iPad.
      </p>
      <wa-button
        size="s"
        onclick={() => {
          if (named) {
            releaseOpen = true;
          } else {
            location.assign("/reset?from=kiosk");
          }
        }}
      >
        {named ? "Sign out" : "Reset device"}
      </wa-button>
    {:else}
      {#if code && now < code.expiresAt.getTime()}
        <div class="pairing-code">
          <label for="pairing-code">Pairing code</label>
          <output id="pairing-code" aria-label="Pairing code">
            {code.code.slice(0, 4)}-{code.code.slice(4)}
          </output>
          <wa-progress-bar indeterminate label="Waiting for organizer approval"
          ></wa-progress-bar>
        </div>
      {:else if pending}<p role="status">Creating pairing code…</p>
      {:else if code}<p>This pairing code has expired.</p>
        <wa-button onclick={start}>Try again</wa-button>
      {:else if error}<wa-button onclick={start}>Try again</wa-button>{/if}
    {/if}
  {/if}
  {#if error}<wa-callout variant="warning" role="alert">
      {error}
    </wa-callout>{/if}
  {#if releaseOpen && !device && named}
    <SignOutDialog bind:open={releaseOpen} {email} signOut={resetDevice} />
  {:else if device}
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
    height: 100dvh;
    overflow: clip;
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
    --track-height: var(--wa-space-2xs);
    display: block;
    width: 100%;
  }
  header {
    height: var(--wa-font-size-2xl);
    flex-shrink: 0;
  }
  output {
    display: block;
    font-family: monospace;
    font-size: clamp(2rem, 8vw, 4rem);
    font-weight: var(--wa-font-weight-bold);
    letter-spacing: 0.1em;
    margin: 0;
  }
  .pairing-code {
    display: grid;
    gap: var(--wa-space-2xs);
    width: max-content;
    max-width: 100%;
    align-self: center;
    text-align: left;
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
