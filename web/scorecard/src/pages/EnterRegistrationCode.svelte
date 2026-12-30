<script lang="ts">
  import { serialize } from "@awesome.me/webawesome";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/otp-input/otp-input.js";
  import { FullLogo } from "@climblive/lib/components";

  const submit = (event: SubmitEvent) => {
    event.preventDefault();
    const code = String(
      serialize(event.currentTarget as HTMLFormElement).code ?? "",
    ).toUpperCase();
    if (/^[A-Z0-9]{8}$/.test(code)) {
      location.assign(`/${code}`);
    }
  };
</script>

<main>
  <header><FullLogo /></header>
  <h1>Register for a competition</h1>
  <form onsubmit={submit}>
    <wa-otp-input
      required
      label="Registration code"
      name="code"
      autosubmit
      case="upper"
      format="####-####"
      type="alphanumeric"
      size="s"
    ></wa-otp-input>
    <wa-button variant="brand" type="submit">Enter</wa-button>
  </form>
  <a href="/">Your scorecards</a>
</main>

<style>
  main {
    max-width: 40rem;
    margin-inline: auto;
    padding: var(--wa-space-l);
  }
  header {
    height: var(--wa-font-size-xl);
    margin-block-end: var(--wa-space-xl);
  }
  form {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-m);
    margin-block-end: var(--wa-space-l);
  }
  wa-otp-input::part(segments) {
    flex-wrap: wrap;
  }
</style>
