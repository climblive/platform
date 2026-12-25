<script lang="ts">
  import { serialize } from "@awesome.me/webawesome";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import "@awesome.me/webawesome/dist/components/otp-input/otp-input.js";
  import { FullLogo, SplashScreen } from "@climblive/lib/components";
  import { myScorecardsQueryOptions } from "@climblive/lib/queries";
  import { createQuery } from "@tanstack/svelte-query";
  import ResetDevice from "@/components/ResetDevice.svelte";
  import ScorecardLink from "@/components/ScorecardLink.svelte";
  let form = $state<HTMLFormElement>();
  let showSplash = $state(true);
  const scorecards = createQuery(myScorecardsQueryOptions);
  const submit = (event: SubmitEvent) => {
    event.preventDefault();
    if (!form) {
      return;
    }
    const code = String(serialize(form).code ?? "").toUpperCase();
    if (/^[A-Z0-9]{8}$/.test(code)) {
      location.assign(`/${code}`);
    }
  };
</script>

{#if showSplash}<SplashScreen onComplete={() => (showSplash = false)} />
{:else}
  <main>
    <header><FullLogo /></header>
    {#if scorecards.data?.length}
      <h2>Your scorecards</h2>
      <ul>
        {#each scorecards.data as scorecard (scorecard.id)}
          <li><ScorecardLink competitor={scorecard} /></li>
        {/each}
      </ul>
    {/if}
    <form bind:this={form} onsubmit={submit}>
      <wa-otp-input
        required
        label="Registration code"
        hint="Register with an unused 8 digit ticket. Tickets cannot restore access."
        name="code"
        autosubmit
        case="upper"
        format="####-####"
        type="alphanumeric"
        size="s"
      >
        <wa-icon name="ticket" slot="start"></wa-icon>
      </wa-otp-input>
      <wa-button variant="neutral" type="submit" size="s">Enter</wa-button>
    </form>
    <p>
      Already registered on another device? Keep that device’s session. Existing
      ticket codes cannot recover a scorecard.
    </p>
    <ResetDevice />
    <p>Looking for the <a href="/admin">admin</a> page?</p>
  </main>
{/if}

<style>
  main {
    display: flex;
    flex-direction: column;
    padding: var(--wa-space-l);
    gap: var(--wa-space-s);
    min-height: 100vh;
  }
  header {
    margin-block-start: 20vh;
    height: var(--wa-font-size-xl);
    margin-block-end: var(--wa-space-m);
  }
  h2 {
    font-size: var(--wa-font-size-m);
  }
  form {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-s);
  }
  p {
    font-size: var(--wa-font-size-s);
    color: var(--wa-color-text-quiet);
  }
  wa-otp-input::part(segments) {
    flex-wrap: wrap;
  }
</style>
