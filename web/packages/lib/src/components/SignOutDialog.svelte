<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";

  let {
    open = $bindable(false),
    email,
    signOut,
  }: {
    open?: boolean;
    email?: string;
    signOut: () => Promise<void>;
  } = $props();
  let pending = $state(false);
  let error = $state("");
  const confirm = async () => {
    if (pending) {
      return;
    }
    pending = true;
    error = "";
    try {
      await signOut();
      open = false;
    } catch {
      error = "Could not sign out. Please try again.";
    } finally {
      pending = false;
    }
  };
</script>

<wa-dialog
  label="Sign out?"
  {open}
  onwa-after-hide={(event: Event) => {
    if (event.target === event.currentTarget) {
      open = false;
    }
  }}
>
  <p>
    {#if email}Sign out of <strong>{email}</strong> on this device?{:else}Sign
      out on this device?{/if}
  </p>
  {#if error}<wa-callout variant="warning" role="alert">
      {error}
    </wa-callout>{/if}
  <wa-button
    slot="footer"
    size="s"
    appearance="plain"
    disabled={pending}
    onclick={() => {
      open = false;
    }}
  >
    Cancel
  </wa-button>
  <wa-button slot="footer" size="s" loading={pending} onclick={confirm}>
    Sign out
  </wa-button>
</wa-dialog>

<style>
  wa-dialog {
    position: absolute;
  }
  p {
    margin: 0;
    overflow-wrap: anywhere;
  }
</style>
