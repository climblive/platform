<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import { ResetDeviceDialog } from "@climblive/lib/components";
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
  const reset = async () => {
    await sessionActions(client).logout();
    client.clear();
    location.assign(
      returnTo ??
        (location.pathname.startsWith("/failsafe") ? "/failsafe" : "/"),
    );
  };
</script>

{#snippet resetButton()}
  <wa-button
    size="s"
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
  <ResetDeviceDialog bind:open {reset} />
{/if}

<style>
  details > wa-button {
    margin-block-start: var(--wa-space-s);
  }
</style>
