<script lang="ts">
  import RegistrationForm from "@/forms/RegistrationForm.svelte";
  import BasicRegistrationForm from "@/forms/BasicRegistrationForm.svelte";
  import {
    CompetitionStateProvider,
    SplashScreen,
  } from "@climblive/lib/components";
  import {
    getCategoriesQuery,
    getCompetitionQuery,
  } from "@climblive/lib/queries";
  import type { CompetitorRegistrationRequest } from "@climblive/lib/models";
  import { formatDistance } from "date-fns";
  import { onMount, type Snippet } from "svelte";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";

  const {
    competitionId,
    submit,
    pending = false,
    disabled = false,
    basic = false,
    email,
    error = "",
    children: extraActions,
  }: {
    competitionId: string;
    submit: (request: CompetitorRegistrationRequest) => void;
    pending?: boolean;
    disabled?: boolean;
    basic?: boolean;
    email?: string;
    error?: string;
    children?: Snippet;
  } = $props();
  const competition = getCompetitionQuery(() => competitionId, {
    notifyOnChangeProps: "all",
  });
  const categories = getCategoriesQuery(() => competitionId, {
    notifyOnChangeProps: "all",
  });
  let now = $state(Date.now());
  let showSplash = $state(true);
  onMount(() => {
    const timer = setInterval(() => {
      now = Date.now();
    }, 1000);
    return () => clearInterval(timer);
  });
  const tooLate = $derived(
    categories.data?.every(({ timeEnd }) => now > timeEnd.getTime()) ?? false,
  );
  const retention = $derived(
    formatDistance(
      new Date(0),
      new Date((competition.data?.nameRetentionTime ?? 0) / 1_000_000),
    ),
  );
</script>

{#snippet retentionCallout()}
  <wa-callout variant="neutral" size="s">
    <wa-icon slot="icon" name="circle-info"></wa-icon>
    Your name will be stored for {retention} after the competition ends, after which
    it will be removed and your results anonymized.
  </wa-callout>
{/snippet}

{#if showSplash}<SplashScreen onComplete={() => (showSplash = false)} />{:else}
  <section>
    {#if competition.isError || categories.isError}
      <p role="alert">
        Unable to load registration details. Check your connection and try
        again.
      </p>
      {@render extraActions?.()}
    {:else if competition.data && categories.data}
      <h1>{competition.data.name}</h1>
      {#if email}<wa-callout class="message" variant="neutral" size="s">
          <wa-icon slot="icon" name="user"></wa-icon>Linking registration to
          <strong>{email}</strong>
        </wa-callout>{/if}
      {#if error}<p class="message" role="alert">{error}</p>{/if}
      {#if tooLate}<wa-callout class="message" variant="warning">
          <wa-icon slot="icon" name="clock"></wa-icon>
          <strong>Registration is no longer possible</strong><br />All
          categories have ended.
        </wa-callout>{/if}
      {#if basic}
        <BasicRegistrationForm
          {competitionId}
          {submit}
          {pending}
          {now}
          disabled={disabled || tooLate}
          callout={retentionCallout}
          children={extraActions}
        />
      {:else}
        <CompetitionStateProvider {competitionId}>
          {#snippet children({ competitionState })}
            <RegistrationForm
              {competitionId}
              {submit}
              {now}
              data={{}}
              {competitionState}
              callout={retentionCallout}
              disabled={disabled || tooLate || pending}
            >
              <wa-button
                size="s"
                type="submit"
                variant="neutral"
                appearance="accent"
                loading={pending}
                disabled={disabled || tooLate || competitionState === "ENDED"}
              >
                Register
              </wa-button>
              {@render extraActions?.()}
            </RegistrationForm>
          {/snippet}
        </CompetitionStateProvider>
      {/if}
    {:else}<p class="message" role="status">Loading registration…</p>
      {@render extraActions?.()}{/if}
  </section>
{/if}

<style>
  section {
    max-width: 36rem;
    margin-inline: auto;
  }
  h1 {
    font-size: var(--wa-font-size-l);
    padding: var(--wa-space-m);
    padding-block-end: 0;
  }
  .message {
    margin: var(--wa-space-m);
  }
</style>
