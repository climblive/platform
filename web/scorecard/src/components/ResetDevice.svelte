<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import {
    currentIdentityQueryOptions,
    sessionActions,
  } from "@climblive/lib/queries";
  import { createQuery, useQueryClient } from "@tanstack/svelte-query";

  const { returnTo, inline = false }: { returnTo?: string; inline?: boolean } =
    $props();
  const client = useQueryClient();
  const identity = createQuery(currentIdentityQueryOptions);
  let open = $state(false);
  let pending = $state(false);
  let error = $state(false);
  const reset = async () => {
    pending = true;
    error = false;
    try {
      await sessionActions(client).logout();
      client.clear();
      location.assign(
        returnTo ??
          (location.pathname.startsWith("/failsafe") ? "/failsafe" : "/"),
      );
    } catch {
      error = true;
    } finally {
      pending = false;
    }
  };
</script>

{#snippet resetButton()}
  <wa-button
    variant="danger"
    appearance="outlined"
    onclick={() => (open = true)}
  >
    Reset this device
  </wa-button>
{/snippet}

{#if identity.data}
  {#if inline}
    {@render resetButton()}
  {:else}
    <details>
      <summary>Device options</summary>
      {@render resetButton()}
    </details>
  {/if}
  <wa-dialog
    label="Reset this device?"
    {open}
    onwa-after-hide={() => (open = false)}
  >
    <wa-callout variant="warning">
      <wa-icon slot="icon" name="triangle-exclamation"></wa-icon>
      Resetting is not recommended. You will lose access to your scorecards on this
      device and will need an organizer’s help to restore it. Your results will be
      kept.
    </wa-callout>
    {#if error}<p role="alert">
        Could not reset this device. Please try again.
      </p>{/if}
    <wa-button
      slot="footer"
      appearance="plain"
      disabled={pending}
      onclick={() => (open = false)}
    >
      Keep my access
    </wa-button>
    <wa-button slot="footer" variant="danger" loading={pending} onclick={reset}>
      Reset and lose access
    </wa-button>
  </wa-dialog>
{/if}

<style>
  details > wa-button {
    margin-block-start: var(--wa-space-s);
  }
</style>
