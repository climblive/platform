<script lang="ts">
  import { onMount } from "svelte";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  let supported = $state(false);
  let fullscreen = $state(false);
  let suggest = $state(true);
  let error = $state("");
  onMount(() => {
    supported = document.fullscreenEnabled;
    const changed = () => {
      fullscreen = !!document.fullscreenElement;
    };
    changed();
    document.addEventListener("fullscreenchange", changed);
    return () => document.removeEventListener("fullscreenchange", changed);
  });
  const enter = async () => {
    error = "";
    try {
      await document.documentElement.requestFullscreen();
      suggest = false;
    } catch {
      error =
        "Fullscreen is unavailable. You can also use your browser’s fullscreen controls.";
    }
  };
</script>

{#if supported && !fullscreen}
  {#if suggest}
    <wa-callout variant="neutral">
      Use fullscreen mode to give competitors a clear view of the QR code.
      <div class="actions">
        <wa-button size="s" onclick={enter}>Enter fullscreen</wa-button>
        <wa-button
          size="s"
          appearance="plain"
          onclick={() => (suggest = false)}
        >
          Not now
        </wa-button>
      </div>
    </wa-callout>
  {:else}
    <wa-button size="s" appearance="plain" onclick={enter}>
      Enter fullscreen
    </wa-button>
  {/if}
  {#if error}<p role="status">{error}</p>{/if}
{/if}

<style>
  .actions {
    display: flex;
    justify-content: center;
    gap: var(--wa-space-2xs);
    margin-block-start: var(--wa-space-s);
  }
</style>
