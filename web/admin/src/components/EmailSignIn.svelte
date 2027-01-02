<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/input/input.js";
  import "@awesome.me/webawesome/dist/components/otp-input/otp-input.js";
  import type WaOtpInput from "@awesome.me/webawesome/dist/components/otp-input/otp-input.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import type WaInput from "@awesome.me/webawesome/dist/components/input/input.js";
  import { getContext, onMount } from "svelte";
  import { isAxiosError } from "axios";
  import type { EmailSignInChallenge } from "@climblive/lib/models";
  import type { Authenticator } from "../authenticator.svelte";
  import { Breadcrumbs } from "@climblive/lib/components";

  const auth = getContext<Authenticator>("authenticator");
  let email = $state("");
  let code = $state("");
  let challenge = $state<EmailSignInChallenge>();
  let busy = $state(false);
  let error = $state<string>();
  let now = $state(Date.now());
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
    if (busy || auth.errorMessage) {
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
    if (busy || auth.errorMessage || !challenge || !/^\d{6}$/.test(code)) {
      return;
    }
    busy = true;
    error = undefined;
    try {
      await auth.verifyCode({
        email: challenge.email,
        id: challenge.id,
        code,
      });
    } catch (reason) {
      showError(reason);
    } finally {
      busy = false;
    }
  };

  const back = () => {
    if (busy) {
      return;
    }
    challenge = undefined;
    code = "";
    error = undefined;
  };
</script>

{#if challenge}<Breadcrumbs
    items={[
      { label: "Sign in", href: "/admin/", onclick: back },
      { label: "Verification code" },
    ]}
  />{/if}
<h2>{challenge ? "Enter verification code" : "Sign in"}</h2>
{#if error || auth.errorMessage}
  <wa-callout variant="warning" role="alert">
    <wa-icon slot="icon" name="triangle-exclamation"></wa-icon>
    {error ?? auth.errorMessage}
  </wa-callout>
{/if}
{#if challenge}
  <p>
    {#if challenge.email.includes("@")}
      Enter the verification code sent to <strong>{challenge.email}</strong>.
    {:else}
      Enter the verification code sent to the email address for <strong>
        {challenge.email}
      </strong>.
    {/if}
  </p>
  <form
    onsubmit={(event) => {
      event.preventDefault();
      void verifyCode();
    }}
  >
    <fieldset disabled={busy || !!auth.errorMessage}>
      <wa-otp-input
        label="Verification code"
        size="l"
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
          Continue
        </wa-button>
      </div>
    </fieldset>
    <footer>
      <wa-button
        appearance="plain"
        variant="brand"
        disabled={busy || resendSeconds > 0}
        onclick={requestCode}
      >
        Send new code{resendSeconds > 0 ? ` (${resendSeconds}s)` : ""}
      </wa-button>
    </footer>
  </form>
{:else}
  <p>
    Enter your email address or existing username to receive a verification
    code.
  </p>
  <form
    onsubmit={(event) => {
      event.preventDefault();
      void requestCode();
    }}
  >
    <fieldset disabled={busy || !!auth.errorMessage}>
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
          disabled={busy || !!auth.errorMessage}
        >
          Sign-in
        </wa-button>
      </div>
    </fieldset>
  </form>
{/if}

<style>
  h2 {
    margin: var(--wa-space-l) 0 var(--wa-space-s);
    font-size: var(--wa-font-size-xl);
  }
  p {
    margin: 0 0 var(--wa-space-l);
  }
  strong {
    overflow-wrap: anywhere;
  }
  wa-callout {
    margin-block-start: var(--wa-space-m);
    margin-block-end: var(--wa-space-m);
  }
  fieldset {
    margin: 0;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-m);
  }
  wa-input {
    width: 100%;
  }
  wa-otp-input::part(label) {
    display: none;
  }
  wa-otp-input::part(segments) {
    align-self: stretch;
  }
  wa-otp-input::part(segment) {
    flex: 1;
    min-width: 0;
  }
  .actions {
    display: grid;
  }
  footer {
    display: flex;
    justify-content: flex-end;
    gap: var(--wa-space-xs);
    margin-block-start: var(--wa-space-s);
  }
  footer wa-button::part(base) {
    padding-inline: 0;
  }
</style>
