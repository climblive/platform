<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import "@awesome.me/webawesome/dist/components/checkbox/checkbox.js";
  import type WaCheckbox from "@awesome.me/webawesome/dist/components/checkbox/checkbox.js";
  import { createQuery, useQueryClient } from "@tanstack/svelte-query";
  import {
    currentIdentityQueryOptions,
    myScorecardsQueryOptions,
  } from "../queries";
  import FullLogo from "./FullLogo.svelte";
  import ScorecardList from "./ScorecardList.svelte";

  const {
    reset,
    cancelHref = "/",
    basic = false,
  }: {
    reset: () => Promise<void>;
    cancelHref?: string;
    basic?: boolean;
  } = $props();
  const client = useQueryClient();
  const cancel = () => location.assign(cancelHref);
  const identity = createQuery(currentIdentityQueryOptions);
  const scorecards = createQuery(() => myScorecardsQueryOptions(client));
  let accepted = $state(false);
  let pending = $state(false);
  let error = $state("");
  const anonymous = $derived(!!identity.data && !identity.data.email);
  const confirm = async () => {
    if (!anonymous || !scorecards.isSuccess || !accepted || pending) {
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

<main class="reset-device">
  <header><FullLogo /></header>
  <h1>Reset this device?</h1>
  {#if anonymous}
    <wa-callout variant="danger">
      <wa-icon slot="icon" name="triangle-exclamation"></wa-icon>
      You will lose access to every scorecard on this device permanently and there
      is no automatic way to recover it.
    </wa-callout>
    <h2>Scorecards that will be lost</h2>
    <section class="lost-scorecards" aria-label="Scorecards that will be lost">
      {#if scorecards.isPending}<p role="status">Loading scorecards…</p>
      {:else if scorecards.isError}
        <p role="alert">
          Unable to load your scorecards. Check your connection before resetting
          this device.
        </p>
        <wa-button size="s" onclick={() => scorecards.refetch()}>
          Try again
        </wa-button>
      {:else if scorecards.data.length}
        <ScorecardList scorecards={scorecards.data} {basic} />
      {:else}<p>No scorecards are linked to this device.</p>{/if}
    </section>
    <footer>
      {#if error}<wa-callout variant="warning" role="alert">
          {error}
        </wa-callout>{/if}
      <wa-checkbox
        checked={accepted}
        disabled={pending || !scorecards.isSuccess}
        onchange={(event: Event) => {
          accepted = (event.currentTarget as WaCheckbox).checked;
        }}
      >
        I'm ok with loosing access to these scorecards
      </wa-checkbox>
      <div class="actions">
        <wa-button
          size="s"
          onclick={cancel}
          appearance="plain"
          disabled={pending}
        >
          Cancel
        </wa-button>
        <wa-button
          size="s"
          variant="danger"
          disabled={pending || !accepted || !scorecards.isSuccess}
          loading={pending}
          onclick={confirm}
        >
          Reset
        </wa-button>
      </div>
    </footer>
  {:else}
    <p role="status">
      {identity.isPending
        ? "Checking this device…"
        : identity.isError
          ? "Unable to check this device. Reload and try again."
          : identity.data?.email
            ? "You are signed in to a verified account. Sign out instead of resetting this device."
            : "This device is already signed out."}
    </p>
    <wa-button size="s" onclick={() => location.assign(cancelHref)}>
      Go back
    </wa-button>
  {/if}
</main>

<style>
  .reset-device {
    box-sizing: border-box;
    height: 100dvh;
    max-width: 52rem;
    margin-inline: auto;
    padding: clamp(var(--wa-space-s), 2dvh, var(--wa-space-l));
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-s);
  }
  header {
    height: var(--wa-font-size-xl);
    flex-shrink: 0;
  }
  h1,
  h2,
  p {
    margin: 0;
  }
  h1 {
    padding-block-start: var(--wa-space-m);
    font-size: var(--wa-font-size-xl);
  }
  h2 {
    font-size: var(--wa-font-size-m);
  }
  .lost-scorecards {
    flex: 1;
    min-height: 0;
    overflow: auto;
    overscroll-behavior: contain;
  }
  footer {
    display: grid;
    gap: var(--wa-space-s);
    flex-shrink: 0;
  }
  .actions {
    display: flex;
    justify-content: flex-end;
    gap: var(--wa-space-2xs);
  }
</style>
