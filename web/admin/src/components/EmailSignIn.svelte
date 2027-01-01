<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/input/input.js";
  import "@awesome.me/webawesome/dist/components/otp-input/otp-input.js";
  import type WaOtpInput from "@awesome.me/webawesome/dist/components/otp-input/otp-input.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/toast/toast.js";
  import "@awesome.me/webawesome/dist/components/toast-item/toast-item.js";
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
  let noticeOpen = $state(false);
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
    if (busy || anonymous || auth.errorMessage) {
      return;
    }
    busy = true;
    noticeOpen = false;
    error = undefined;
    try {
      challenge = await auth.requestCode(challenge?.email ?? email);
      code = "";
      now = Date.now();
      noticeOpen = true;
    } catch (reason) {
      showError(reason);
    } finally {
      busy = false;
    }
  };

  const verifyCode = async () => {
    if (
      busy ||
      anonymous ||
      auth.errorMessage ||
      !challenge ||
      !/^\d{6}$/.test(code)
    ) {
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

{#if auth.identity && !auth.identity.email}
  <wa-callout variant="warning">
    <wa-icon slot="icon" name="triangle-exclamation"></wa-icon>
    This device has anonymous scorecard access and must be reset before you can proceed
    to sign in as an organizer.
    <p class="reset-action">
      <wa-button size="s" onclick={() => location.assign("/admin/reset")}>
        Reset device
      </wa-button>
    </p>
  </wa-callout>
{/if}
{#if error || auth.errorMessage}
  <wa-callout variant="warning" role="alert">
    <wa-icon slot="icon" name="triangle-exclamation"></wa-icon>
    {error ?? auth.errorMessage}
  </wa-callout>
{/if}
{#if challenge}
  <wa-toast placement="top-center">
    {#if noticeOpen}
      {#key challenge.id}
        <wa-toast-item
          duration={0}
          variant="neutral"
          size="s"
          onwa-after-hide={(event: Event) => {
            if (event.target === event.currentTarget) {
              noticeOpen = false;
            }
          }}
        >
          <wa-icon slot="icon" name="envelope"></wa-icon>
          {#if challenge.email.includes("@")}
            A sign-in code was sent to <strong>{challenge.email}</strong>.
          {:else}
            A sign-in code was sent to the email address for <strong>
              {challenge.email}
            </strong>.
          {/if}
          <wa-button
            size="s"
            appearance="plain"
            disabled={busy || anonymous || resendSeconds > 0}
            onclick={requestCode}
          >
            Resend code{resendSeconds > 0 ? ` (${resendSeconds}s)` : ""}
          </wa-button>
        </wa-toast-item>
      {/key}
    {/if}
  </wa-toast>
  <form
    onsubmit={(event) => {
      event.preventDefault();
      void verifyCode();
    }}
  >
    <fieldset disabled={busy || anonymous || !!auth.errorMessage}>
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
          Verify
        </wa-button>
      </div>
    </fieldset>
  </form>
{:else}
  <form
    onsubmit={(event) => {
      event.preventDefault();
      void requestCode();
    }}
  >
    <fieldset disabled={busy || anonymous || !!auth.errorMessage}>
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
      <div class="actions">
        <wa-button
          type="submit"
          variant="brand"
          loading={busy}
          disabled={busy || anonymous || !!auth.errorMessage}
        >
          Sign-in
        </wa-button>
      </div>
    </fieldset>
  </form>
{/if}

<style>
  .reset-action {
    margin: var(--wa-space-s) 0 0;
  }
  wa-callout {
    margin-block-start: var(--wa-space-m);
    margin-block-end: var(--wa-space-m);
  }
  fieldset {
    margin: 0;
    display: flex;
    flex-direction: column;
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
    justify-content: flex-end;
  }
  wa-toast-item wa-button {
    display: block;
    width: max-content;
    margin-inline-start: auto;
    margin-block-start: var(--wa-space-2xs);
  }
  wa-toast-item::part(content) {
    min-width: 0;
    overflow-wrap: anywhere;
  }
</style>
