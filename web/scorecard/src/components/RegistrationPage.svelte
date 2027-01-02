<script lang="ts">
  import RegistrationForm from "@/forms/RegistrationForm.svelte";
  import BasicRegistrationForm from "@/forms/BasicRegistrationForm.svelte";
  import {
    CompetitionStateProvider,
    SplashScreen,
    Breadcrumbs,
  } from "@climblive/lib/components";
  import {
    getCategoriesQuery,
    getCompetitionQuery,
    currentIdentityQueryOptions,
    myScorecardsQueryOptions,
  } from "@climblive/lib/queries";
  import type { CompetitorRegistrationRequest } from "@climblive/lib/models";
  import { formatDistance } from "date-fns";
  import { onMount, type Snippet } from "svelte";
  import { createQuery, useQueryClient } from "@tanstack/svelte-query";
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
    alreadyRegistered = false,
    children: extraActions,
  }: {
    competitionId: string;
    submit: (request: CompetitorRegistrationRequest) => void;
    pending?: boolean;
    disabled?: boolean;
    basic?: boolean;
    email?: string;
    error?: string;
    alreadyRegistered?: boolean;
    children?: Snippet;
  } = $props();
  const competition = getCompetitionQuery(() => competitionId);
  const categories = getCategoriesQuery(() => competitionId);
  const client = useQueryClient();
  const identity = createQuery(currentIdentityQueryOptions);
  const scorecards = createQuery(() => ({
    ...myScorecardsQueryOptions(client),
    enabled: !!identity.data,
  }));
  const existing = $derived(
    scorecards.data?.find(
      (scorecard) => scorecard.competitionId === competitionId,
    ),
  );
  const duplicate = $derived(alreadyRegistered || !!existing);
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
    <Breadcrumbs
      inset
      items={[
        { label: "Scorecards", href: basic ? "/failsafe" : "/" },
        { label: "Registration" },
      ]}
    />
    {#if competition.isError || categories.isError}
      <wa-callout variant="warning" role="alert">
        Unable to load registration details. Check your connection and try
        again.
      </wa-callout>
      {@render extraActions?.()}
    {:else if competition.data && categories.data}
      <h2>{competition.data.name}</h2>
      {#if duplicate}
        <wa-callout class="message" variant="neutral">
          You are already registered for this competition.
          <a
            href={existing
              ? `${basic ? "/failsafe" : ""}/scorecards/${existing.id}`
              : basic
                ? "/failsafe"
                : "/"}
          >
            View your scorecard
          </a>.
        </wa-callout>
        {@render extraActions?.()}
      {:else if identity.isPending || (identity.data && scorecards.isPending)}
        <p class="message" role="status">Checking your registrations…</p>
      {:else if identity.data && scorecards.isError}
        <wa-callout class="message" variant="warning" role="alert">
          Unable to check your registrations. Check your connection and try
          again.
        </wa-callout>
      {:else}
        {#if email}<wa-callout class="message" variant="neutral" size="s">
            <wa-icon slot="icon" name="user"></wa-icon>Linking registration to
            <strong>{email}</strong>
          </wa-callout>{/if}
        {#if error}<wa-callout class="message" variant="warning" role="alert">
            {error}
          </wa-callout>{/if}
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
  h2 {
    font-size: var(--wa-font-size-xl);
    padding: var(--wa-space-m);
    padding-block-end: 0;
  }
  .message {
    margin: var(--wa-space-m);
  }
</style>
