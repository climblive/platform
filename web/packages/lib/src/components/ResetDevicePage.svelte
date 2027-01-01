<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import "@awesome.me/webawesome/dist/components/otp-input/otp-input.js";
  import "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import type WaOtpInput from "@awesome.me/webawesome/dist/components/otp-input/otp-input.js";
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
  const formId = $props.id();
  const cancel = () => location.assign(cancelHref);
  const identity = createQuery(currentIdentityQueryOptions);
  const scorecards = createQuery(() => myScorecardsQueryOptions(client));
  let confirming = $state(false);
  let pin = $state("");
  let enteredPin = $state("");
  let pending = $state(false);
  let error = $state("");
  const anonymous = $derived(!!identity.data && !identity.data.email);
  const begin = () => {
    pin = (crypto.getRandomValues(new Uint16Array(1))[0] % 10000)
      .toString()
      .padStart(4, "0");
    enteredPin = "";
    confirming = true;
  };
  const confirm = async (event: SubmitEvent) => {
    event.preventDefault();
    if (
      !anonymous ||
      !scorecards.isSuccess ||
      !confirming ||
      enteredPin !== pin ||
      pending
    ) {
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
      is no automatic way to recover it. Only reset if you accept losing this access.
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
      {#if confirming}
        <wa-dialog
          label="Confirm device reset"
          open
          onwa-hide={(event: Event) => {
            if (pending) {
              event.preventDefault();
            }
          }}
          onwa-after-hide={(event: Event) => {
            if (event.target === event.currentTarget) {
              cancel();
            }
          }}
        >
          To confirm, enter the code <output aria-label="Confirmation PIN">
            {pin}
          </output>
          below
          <form id={formId} onsubmit={confirm}>
            <wa-otp-input
              label="Enter confirmation PIN"
              format="####"
              type="numeric"
              autocomplete="off"
              size="s"
              required
              disabled={pending}
              value={enteredPin}
              oninput={(event: Event) => {
                enteredPin = (event.currentTarget as WaOtpInput).value ?? "";
              }}
            ></wa-otp-input>
          </form>
          {#if error}<wa-callout variant="warning" role="alert">
              {error}
            </wa-callout>{/if}
          <wa-button
            slot="footer"
            size="s"
            onclick={cancel}
            appearance="plain"
            disabled={pending}
          >
            Cancel
          </wa-button>
          <wa-button
            slot="footer"
            size="s"
            type="submit"
            form={formId}
            variant="danger"
            loading={pending}
            disabled={pending || enteredPin !== pin || !scorecards.isSuccess}
          >
            Accept risk
          </wa-button>
        </wa-dialog>
      {:else}
        <div class="actions">
          <wa-button
            size="s"
            onclick={() => location.assign(cancelHref)}
            appearance="plain"
          >
            Cancel
          </wa-button>
          <wa-button
            size="s"
            variant="danger"
            disabled={!scorecards.isSuccess}
            onclick={begin}
          >
            Reset anyway
          </wa-button>
        </div>
      {/if}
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
  form {
    margin-block-start: var(--wa-space-m);
  }
  footer {
    flex-shrink: 0;
  }
  .actions {
    display: flex;
    justify-content: flex-end;
    gap: var(--wa-space-2xs);
  }
  output {
    font-family: monospace;
    font-weight: var(--wa-font-weight-bold);
    letter-spacing: 0.15em;
    white-space: nowrap;
  }
</style>
