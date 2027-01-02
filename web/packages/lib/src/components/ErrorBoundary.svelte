<script lang="ts">
  import * as Sentry from "@sentry/svelte";
  import type { Snippet } from "svelte";
  import AppHeader from "./AppHeader.svelte";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/button/button.js";

  interface Props {
    children?: Snippet;
  }

  let { children }: Props = $props();

  const copyToClipboard = async (error: unknown) => {
    await navigator.clipboard.writeText(error as string);
  };

  const reportError = (error: unknown) => {
    Sentry.captureException(error);
  };
</script>

<svelte:boundary onerror={(e) => reportError(e)}>
  {@render children?.()}

  {#snippet failed(error, reset)}
    <AppHeader />
    <main>
      <h2>Oopsie!</h2>
      <wa-callout variant="warning" role="alert"><pre>{error}</pre></wa-callout>
      <wa-button
        size="s"
        appearance="plain"
        onclick={() => copyToClipboard(error)}
      >
        Copy error details
      </wa-button>
      <wa-button size="s" onclick={reset}>Try again</wa-button>
    </main>
  {/snippet}
</svelte:boundary>

<style>
  pre {
    border: var(--wa-border-width-s) var(--wa-border-style)
      var(--wa-color-brand-border-normal);
    background-color: var(--wa-color-surface-lowered);
    padding: var(--wa-space-s);
    overflow: scroll;
    border-radius: var(--wa-border-radius-s);
    font-size: var(--wa-font-size-s);
  }

  main {
    padding: var(--wa-space-s);
  }
</style>
