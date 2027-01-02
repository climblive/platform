<script lang="ts">
  import { serialize } from "@awesome.me/webawesome";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/otp-input/otp-input.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import { Breadcrumbs } from "@climblive/lib/components";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import { getTicketQueryOptions } from "@climblive/lib/queries";
  import { useQueryClient } from "@tanstack/svelte-query";
  import { navigate } from "svelte-routing";

  const {
    initialCode = "",
    invalid = false,
  }: { initialCode?: string; invalid?: boolean } = $props();
  const client = useQueryClient();
  let error = $state(invalid);
  let pending = $state(false);

  const submit = async (event: SubmitEvent) => {
    event.preventDefault();
    if (pending) {
      return;
    }
    const code = String(
      serialize(event.currentTarget as HTMLFormElement).code ?? "",
    ).toUpperCase();
    if (/^[A-Z0-9]{8}$/.test(code)) {
      pending = true;
      error = false;
      try {
        await client.fetchQuery({
          ...getTicketQueryOptions(code),
          staleTime: 0,
        });
        navigate(`/${code}`);
      } catch {
        error = true;
      } finally {
        pending = false;
      }
    }
  };
</script>

<main>
  <Breadcrumbs
    items={[{ label: "Scorecards", href: "/" }, { label: "Registration" }]}
  />
  <h2>Register for a competition</h2>
  {#if error}<wa-callout variant="warning" role="alert">
      This registration ticket is invalid or has already been claimed. Claimed
      tickets cannot open scorecards. <a href="/">View your scorecards</a>.
    </wa-callout>{/if}
  <form onsubmit={submit}>
    <wa-otp-input
      required
      label="Registration code"
      hint="Enter the registration code from your printed ticket."
      name="code"
      value={initialCode}
      disabled={pending}
      autosubmit
      case="upper"
      format="####-####"
      type="alphanumeric"
      size="s"
    ></wa-otp-input>
    <wa-button variant="brand" type="submit" loading={pending}>Enter</wa-button>
  </form>
</main>

<style>
  main {
    max-width: 40rem;
    margin-inline: auto;
    padding: var(--wa-space-l);
  }
  h2 {
    font-size: var(--wa-font-size-xl);
  }
  wa-callout {
    margin-block-end: var(--wa-space-m);
  }
  form {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-m);
    margin-block-end: var(--wa-space-l);
  }
  wa-otp-input::part(segments) {
    align-self: stretch;
  }
  wa-otp-input::part(segment) {
    flex: 1;
    min-width: 0;
  }
</style>
