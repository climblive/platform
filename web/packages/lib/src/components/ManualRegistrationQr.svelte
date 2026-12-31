<script lang="ts">
  import type { SignedToken } from "../models";
  import { registrationActions } from "@climblive/lib/queries";
  import { useQueryClient } from "@tanstack/svelte-query";
  import { onMount } from "svelte";
  import RegistrationQr from "./RegistrationQr.svelte";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import "@awesome.me/webawesome/dist/components/progress-bar/progress-bar.js";

  const { competitionId }: { competitionId: string } = $props();
  const actions = registrationActions(useQueryClient());
  let grant = $state<SignedToken>();
  let now = $state(Date.now());
  let pending = $state(false);
  let open = $state(false);
  let error = $state("");
  const expired = $derived(!!grant && now >= grant.expiresAt.getTime());
  onMount(() => {
    const timer = setInterval(() => {
      now = Date.now();
    }, 1000);
    return () => {
      clearInterval(timer);
      grant = undefined;
    };
  });
  const generate = async () => {
    if (pending) {
      return;
    }
    pending = true;
    error = "";
    try {
      grant = await actions.issue(competitionId);
      now = Date.now();
      open = true;
    } catch {
      error =
        "Unable to generate a registration code. Check your connection and competition access.";
    } finally {
      pending = false;
    }
  };
</script>

<h2>Dynamic registration</h2>
<p class="description">
  Generate a QR code to let competitors register on their own devices without a
  printed ticket.
</p>
{#if error}<p role="alert">{error}</p>{/if}
<wa-button appearance="outlined" onclick={generate} loading={pending}>
  Generate registration QR
</wa-button>
<wa-dialog
  label="Dynamic registration QR"
  {open}
  onwa-after-hide={(event: Event) => {
    if (event.target !== event.currentTarget) {
      return;
    }
    open = false;
    grant = undefined;
  }}
>
  <div class="qr-content">
    {#if !expired}<wa-callout variant="warning">
        <wa-icon slot="icon" name="triangle-exclamation"></wa-icon>
        Anyone with this code can register during its 30-second lifetime. Multiple
        devices may scan it.
      </wa-callout>{/if}
    {#if error}<p role="alert">{error}</p>{/if}
    {#if grant}
      {#if expired}<wa-callout variant="warning">
          <wa-icon slot="icon" name="triangle-exclamation"></wa-icon>
          This QR code has expired. Generate another code manually if needed.
        </wa-callout>
      {:else}
        <RegistrationQr {grant} />
        <wa-progress-bar
          value={Math.max(
            0,
            Math.min(100, (grant.expiresAt.getTime() - now) / 300),
          )}
          label="Registration QR time remaining"
        ></wa-progress-bar>
      {/if}
    {/if}
  </div>
  <wa-button slot="footer" onclick={generate} loading={pending}>
    Regenerate
  </wa-button>
  <wa-button
    slot="footer"
    appearance="plain"
    onclick={() => {
      open = false;
      grant = undefined;
    }}
  >
    Close
  </wa-button>
</wa-dialog>

<style>
  .description {
    color: var(--wa-color-text-quiet);
  }
  wa-progress-bar {
    --track-height: var(--wa-space-2xs);
    display: block;
    width: 100%;
  }
  .qr-content {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-m);
  }
  wa-dialog {
    --width: calc(384px + 2 * var(--wa-space-l));
    --spacing: var(--wa-space-l);
  }
</style>
