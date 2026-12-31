<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/input/input.js";
  import "@awesome.me/webawesome/dist/components/otp-input/otp-input.js";
  import type WaOtpInput from "@awesome.me/webawesome/dist/components/otp-input/otp-input.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import type WaInput from "@awesome.me/webawesome/dist/components/input/input.js";
  import { getContext, onMount } from "svelte";
  import { isAxiosError } from "axios";
  import type { EmailSignInChallenge } from "@climblive/lib/models";
  import type { Authenticator } from "../authenticator.svelte";

  const auth = getContext<Authenticator>("authenticator");
  let email = $state("");
  let code = $state("");
  let challenge = $state<EmailSignInChallenge>();
  let busy = $state(false);
  let error = $state<string>();
  let now = $state(Date.now());
  let resetOpen = $state(false);
  const anonymous = $derived(!!auth.identity && !auth.identity.email);
  const resendSeconds = $derived(
    challenge
      ? Math.max(0, Math.ceil((challenge.resendAt.getTime() - now) / 1000))
      : 0,
  );

  onMount(() => {
    const timer = setInterval(() => {
      now = Date.now();
    }, 1000);
    return () => clearInterval(timer);
  });

  const showError = (reason: unknown) => {
    const status = isAxiosError(reason) ? reason.response?.status : undefined;
    error =
      status === 429
        ? "Too many requests. Wait a minute before trying again; hourly limits may require a longer wait."
        : status === 401
          ? "That code is invalid, expired, or has already been used. Enter the code in the browser that requested it, or request a new one."
          : status === 503
            ? "Email delivery is unavailable. Wait a minute before requesting another code."
            : "Sign-in could not be completed. Please try again.";
  };

  const requestCode = async () => {
    if (busy || anonymous) {
      return;
    }
    busy = true;
    error = undefined;
    try {
      challenge = await auth.requestCode(challenge?.email ?? email);
      code = "";
      now = Date.now();
    } catch (reason) {
      showError(reason);
    } finally {
      busy = false;
    }
  };

  const verifyCode = async () => {
    if (busy || anonymous || !challenge || !/^\d{6}$/.test(code)) {
      return;
    }
    busy = true;
    error = undefined;
    try {
      if (
        !(await auth.verifyCode({
          email: challenge.email,
          id: challenge.id,
          code,
        }))
      ) {
        error =
          "Reset this device before signing in. Your anonymous scorecard access has been kept.";
      }
    } catch (reason) {
      showError(reason);
    } finally {
      busy = false;
    }
  };
</script>

<p>Sign in to manage your competition on ClimbLive.</p>
{#if auth.identity && !auth.identity.email}
  <wa-callout variant="warning">
    <wa-icon slot="icon" name="triangle-exclamation"></wa-icon>
    This device has anonymous scorecard access. Reset it before signing in. Resetting
    removes access on this device, but keeps your results.
    <wa-button onclick={() => (resetOpen = true)}>Reset device</wa-button>
  </wa-callout>
{/if}
{#if error || auth.errorMessage}
  <wa-callout variant="warning" role="alert">
    <wa-icon slot="icon" name="triangle-exclamation"></wa-icon>
    {error ?? auth.errorMessage}
  </wa-callout>
{/if}
{#if anonymous}
  <wa-dialog
    label="Reset this device?"
    open={resetOpen}
    onwa-after-hide={() => (resetOpen = false)}
  >
    <wa-callout variant="warning">
      You will lose access to your scorecards on this device and will need an
      organizer’s help to restore it. Your results will be kept.
    </wa-callout>
    <wa-button
      slot="footer"
      appearance="plain"
      disabled={busy}
      onclick={() => (resetOpen = false)}
    >
      Keep my access
    </wa-button>
    <wa-button
      slot="footer"
      variant="danger"
      loading={busy}
      onclick={async () => {
        busy = true;
        try {
          await auth.logout();
        } catch {
          error = "Could not reset this device. Please try again.";
          resetOpen = false;
        } finally {
          busy = false;
        }
      }}
    >
      Reset and lose access
    </wa-button>
  </wa-dialog>
{:else if challenge}
  <wa-callout variant="neutral">
    <wa-icon slot="icon" name="envelope"></wa-icon>
    {#if challenge.email.includes("@")}
      A sign-in code was sent to <strong>{challenge.email}</strong>.
    {:else}
      A sign-in code was sent to the email address for <strong>
        {challenge.email}
      </strong>.
    {/if}
  </wa-callout>
  <form
    onsubmit={(event) => {
      event.preventDefault();
      void verifyCode();
    }}
  >
    <wa-otp-input
      label="Sign-in code"
      name="code"
      autocomplete="one-time-code"
      format="######"
      type="numeric"
      required
      value={code}
      oninput={(event: Event) => {
        code = (event.currentTarget as WaOtpInput).value ?? "";
        if (/^\d{6}$/.test(code)) {
          void verifyCode();
        }
      }}
    ></wa-otp-input>
    <div class="actions">
      <wa-button
        type="submit"
        variant="brand"
        loading={busy}
        disabled={busy || !/^\d{6}$/.test(code)}
      >
        Verify and sign in
      </wa-button>
      <wa-button
        appearance="plain"
        disabled={busy || resendSeconds > 0}
        onclick={requestCode}
      >
        Resend code{resendSeconds > 0 ? ` (${resendSeconds}s)` : ""}
      </wa-button>
    </div>
  </form>
{:else}
  <form
    onsubmit={(event) => {
      event.preventDefault();
      void requestCode();
    }}
  >
    <wa-input
      label="Email or existing username"
      name="email"
      type="text"
      autocomplete="username"
      required
      maxlength="320"
      value={email}
      oninput={(event: Event) => {
        email = (event.currentTarget as WaInput).value ?? "";
      }}
    ></wa-input>
    <wa-button type="submit" variant="brand" loading={busy} disabled={busy}>
      Sign-in
    </wa-button>
  </form>
{/if}

<style>
  form {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--wa-space-m);
  }
  wa-input {
    width: 100%;
  }
  wa-otp-input::part(segments) {
    flex-wrap: wrap;
  }
  .actions {
    display: flex;
    flex-wrap: wrap;
    gap: var(--wa-space-2xs);
  }
</style>
