<script lang="ts">
  import { onMount } from "svelte";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  let {
    fullscreen = $bindable(false),
    competitionId,
  }: { fullscreen?: boolean; competitionId: string } = $props();
  let supported = $state(false);
  let suggest = $state(false);
  let error = $state("");
  onMount(() => {
    supported = document.fullscreenEnabled;
    try {
      suggest =
        sessionStorage.getItem(`kiosk-fullscreen:${competitionId}`) !==
        "dismissed";
    } catch {
      suggest = true;
    }
    const changed = () => {
      fullscreen = !!document.fullscreenElement;
    };
    changed();
    document.addEventListener("fullscreenchange", changed);
    return () => document.removeEventListener("fullscreenchange", changed);
  });
  const dismiss = () => {
    suggest = false;
    try {
      sessionStorage.setItem(`kiosk-fullscreen:${competitionId}`, "dismissed");
    } catch {
      return;
    }
  };
  const enter = async () => {
    error = "";
    try {
      await document.documentElement.requestFullscreen();
      dismiss();
    } catch {
      error =
        "Fullscreen is unavailable. You can also use your browser’s fullscreen controls.";
    }
  };
</script>

{#if supported && !fullscreen}
  {#if suggest}
    <wa-dialog
      label="Use fullscreen mode"
      open
      onwa-after-hide={(event: Event) => {
        if (event.target === event.currentTarget) {
          dismiss();
        }
      }}
    >
      <p>
        Use fullscreen mode to give competitors a clear view of the QR code.
      </p>
      <wa-button slot="footer" size="s" appearance="plain" onclick={dismiss}>
        Not now
      </wa-button>
      <wa-button slot="footer" size="s" onclick={enter}>
        <wa-icon slot="start" name="expand"></wa-icon>Fullscreen
      </wa-button>
      {#if error}<wa-callout variant="warning" role="alert">
          {error}
        </wa-callout>{/if}
    </wa-dialog>
  {/if}
  <wa-button size="s" appearance="plain" onclick={enter}>
    <wa-icon slot="start" name="expand"></wa-icon>Fullscreen
  </wa-button>
  {#if error && !suggest}<p role="status">{error}</p>{/if}
{/if}

<style>
  wa-dialog {
    position: absolute;
  }
  p {
    margin: 0;
    padding: 0;
  }
</style>
