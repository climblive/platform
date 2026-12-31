<script lang="ts">
  import type { SignedToken } from "@climblive/lib/models";
  import { registrationActions } from "@climblive/lib/queries";
  import { useQueryClient } from "@tanstack/svelte-query";
  import { onMount } from "svelte";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import "@awesome.me/webawesome/dist/components/qr-code/qr-code.js";

  const { competitionId }: { competitionId: string } = $props();
  const actions = registrationActions(useQueryClient());
  let grant = $state<SignedToken>();
  let now = $state(Date.now());
  let pending = $state(false);
  let open = $state(false);
  let error = $state("");
  const expired = $derived(!!grant && now >= grant.expiresAt.getTime());
  const link = $derived(
    grant
      ? `${location.origin}/register#grant=${encodeURIComponent(grant.token)}`
      : "",
  );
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
    grant = undefined;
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
<p>
  Register competitors without printed tickets. Several devices can scan the
  same QR within 30 seconds; each then has 15 minutes to submit.
</p>
<p>
  There is a shared limit of 500 registered competitors. Unused printed tickets
  do not reserve places and can be refused when full.
</p>
{#if error}<p role="alert">{error}</p>{/if}
<wa-button onclick={generate} loading={pending}>
  Generate registration QR
</wa-button>
<wa-dialog
  label="Dynamic registration QR"
  {open}
  onwa-after-hide={() => {
    open = false;
    grant = undefined;
  }}
>
  {#if error}<p role="alert">{error}</p>{/if}
  {#if grant}
    {#if expired}<p>
        This QR code has expired. Generate another code manually if needed.
      </p>
    {:else}
      <wa-qr-code value={link} size={300} label="Dynamic registration QR code"
      ></wa-qr-code>
      <p>Scan before {grant.expiresAt.toLocaleTimeString()}.</p>
    {/if}
  {/if}
  <p>
    No places are reserved. Closing or regenerating does not invalidate
    already-issued codes or pending registration forms. Registration is checked
    when the form is submitted.
  </p>
  <wa-button slot="footer" onclick={generate} loading={pending}>
    Regenerate QR
  </wa-button>
  <wa-button
    slot="footer"
    appearance="plain"
    onclick={() => {
      open = false;
      grant = undefined;
    }}
  >
    Close QR
  </wa-button>
</wa-dialog>

<style>
  wa-qr-code {
    display: block;
    max-width: 100%;
  }
</style>
