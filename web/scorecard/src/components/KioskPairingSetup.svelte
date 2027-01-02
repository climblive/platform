<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/spinner/spinner.js";
  import type { PairingCode } from "@climblive/lib/models";
  import type { Snippet } from "svelte";

  const {
    code,
    now,
    pending,
    retry,
    instructions,
  }: {
    code: PairingCode | undefined;
    now: number;
    pending: boolean;
    retry: () => void;
    instructions: Snippet;
  } = $props();
  const active = $derived(code && now < code.expiresAt.getTime());
</script>

<section aria-labelledby="pair-kiosk-heading">
  <h2 id="pair-kiosk-heading">Pair this kiosk</h2>
  <p class="intro">Enter this code on your organizer device.</p>
  {#if active && code}
    <output aria-label="Pairing code">
      {code.code.slice(0, 4)}<span aria-hidden="true">·</span>{code.code.slice(
        4,
      )}
    </output>
  {:else if pending}
    <p role="status">Creating pairing code…</p>
  {:else if code}
    <wa-callout variant="warning">This pairing code has expired.</wa-callout>
    <wa-button onclick={retry}>Try again</wa-button>
  {:else}
    <wa-button onclick={retry}>Try again</wa-button>
  {/if}
  <p class="instructions">{@render instructions()}</p>
  {#if active}
    <p class="waiting" role="status">
      <wa-spinner aria-hidden="true"></wa-spinner>
      Waiting for pairing
    </p>
  {/if}
</section>

<style>
  section {
    width: 100%;
    max-width: 28rem;
    margin-inline: auto;
    padding-block: var(--wa-space-l);
    text-align: left;
  }
  h2 {
    margin: 0 0 var(--wa-space-xs);
    font-size: var(--wa-font-size-xl);
  }
  p {
    margin: 0;
    line-height: var(--wa-line-height-normal);
    color: var(--wa-color-text-quiet);
  }
  .intro {
    margin-block-end: var(--wa-space-l);
  }
  output {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.35em;
    padding: var(--wa-space-l) var(--wa-space-s);
    border: var(--wa-panel-border-width) var(--wa-panel-border-style)
      var(--wa-color-surface-border);
    border-radius: var(--wa-panel-border-radius);
    font-family: monospace;
    font-size: clamp(1.75rem, 7vw, 2.75rem);
    font-weight: var(--wa-font-weight-bold);
    letter-spacing: 0.06em;
  }
  output span {
    color: var(--wa-color-text-quiet);
  }
  .instructions {
    margin-block-start: var(--wa-space-l);
    font-size: var(--wa-font-size-s);
  }
  .waiting {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    margin-block-start: var(--wa-space-m);
    font-size: var(--wa-font-size-s);
  }
</style>
