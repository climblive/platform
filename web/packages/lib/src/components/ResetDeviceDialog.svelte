<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";

  let {
    open = $bindable(false),
    reset,
  }: { open?: boolean; reset: () => Promise<void> } = $props();
  let pending = $state(false);
  let error = $state("");
  const confirm = async () => {
    if (pending) {
      return;
    }
    pending = true;
    error = "";
    try {
      await reset();
    } catch {
      error = "Could not reset this device. Please try again.";
    } finally {
      pending = false;
    }
  };
</script>

<wa-dialog
  label="Reset this device?"
  {open}
  onwa-after-hide={(event: Event) => {
    if (event.target === event.currentTarget) {
      open = false;
    }
  }}
>
  <wa-callout variant="danger">
    <wa-icon slot="icon" name="triangle-exclamation"></wa-icon>
    Resetting is not recommended. You will lose access to every scorecard on this
    device. Access will not transfer to another account, and there is no automatic
    way to recover it. Only reset if you accept losing this access.
  </wa-callout>
  {#if error}<p role="alert">{error}</p>{/if}
  <wa-button
    slot="footer"
    size="s"
    appearance="plain"
    disabled={pending}
    onclick={() => (open = false)}
  >
    Cancel
  </wa-button>
  <wa-button
    slot="footer"
    size="s"
    variant="danger"
    loading={pending}
    onclick={confirm}
  >
    Reset and lose access
  </wa-button>
</wa-dialog>
