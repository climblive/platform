<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/checkbox/checkbox.js";
  import type WaCheckbox from "@awesome.me/webawesome/dist/components/checkbox/checkbox.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import "@awesome.me/webawesome/dist/components/stepper/stepper.js";
  import "@awesome.me/webawesome/dist/components/step/step.js";
  import {
    CompetitorName,
    GrantQr,
    LabeledText,
  } from "@climblive/lib/components";
  import type { SignedToken } from "@climblive/lib/models";
  import {
    getCompetitorQuery,
    getCompetitionQuery,
    getCategoriesQuery,
    recoveryActions,
  } from "@climblive/lib/queries";
  import { useQueryClient } from "@tanstack/svelte-query";
  import { onMount } from "svelte";
  import { navigate } from "svelte-routing";

  const { competitorId }: { competitorId: number } = $props();
  const competitor = getCompetitorQuery(() => competitorId);
  const competition = getCompetitionQuery(
    () => competitor.data?.competitionId ?? "",
    { enabled: () => !!competitor.data },
  );
  const categories = getCategoriesQuery(
    () => competitor.data?.competitionId ?? "",
    { enabled: () => !!competitor.data },
  );
  const category = $derived(
    categories.data?.find(({ id }) => id === competitor.data?.categoryId),
  );
  const actions = recoveryActions(useQueryClient());
  const backPath = $derived(
    `/admin/competitions/${competitor.data?.competitionId}/competitors/${competitorId}`,
  );
  let step = $state("verify");
  let verified = $state(false);
  let grant = $state<SignedToken>();
  let pending = $state(false);
  let error = $state("");
  let now = $state(Date.now());
  const expired = $derived(!!grant && now >= grant.expiresAt.getTime());
  onMount(() => {
    const timer = setInterval(() => {
      now = Date.now();
    }, 1000);
    return () => {
      clearInterval(timer);
      grant = undefined;
    };
  });
  const generate = async () => {
    if (!verified || step !== "qr" || pending) {
      return;
    }
    pending = true;
    error = "";
    try {
      grant = await actions.issue(competitorId);
      now = Date.now();
    } catch {
      error =
        "Unable to generate a recovery code. Check your connection and competition access.";
    } finally {
      pending = false;
    }
  };
</script>

<section class="recovery">
  <h1>Restore competitor access</h1>
  <wa-stepper
    label="Restore competitor access"
    orientation="horizontal"
    size="s"
    linear
    active={step}
  >
    <wa-step name="verify" completed={step === "qr"}>Verify identity</wa-step>
    <wa-step name="qr">Recovery QR</wa-step>
  </wa-stepper>
  {#if competitor.isError || competition.isError || categories.isError}
    <p role="alert">
      Unable to load competitor details. Check your access and connection.
    </p>
  {:else if !competitor.data || !competition.data || !categories.data}<p
      role="status"
    >
      Loading competitor…
    </p>
  {:else if step === "verify"}
    <wa-callout variant="warning">
      <wa-icon slot="icon" name="triangle-exclamation"></wa-icon>
      Verify the competitor’s identity before restoring access. Ask them to confirm
      their name and competition details.
    </wa-callout>
    <h2>
      <CompetitorName
        id={competitor.data.id}
        name={competitor.data.name}
        scrubbedAt={competitor.data.scrubbedAt}
      />
    </h2>
    <LabeledText label="Competition">{competition.data.name}</LabeledText>
    <LabeledText label="Category">
      {category?.name ?? "No category"}
    </LabeledText>
    <wa-checkbox
      checked={verified}
      onchange={(event: Event) => {
        verified = (event.currentTarget as WaCheckbox).checked;
      }}
    >
      I have verified this competitor’s identity
    </wa-checkbox>
    <footer>
      <wa-button size="s" appearance="plain" onclick={() => navigate(backPath)}>
        Cancel
      </wa-button>
      <wa-button
        size="s"
        variant="brand"
        disabled={!verified}
        onclick={() => {
          step = "qr";
        }}
      >
        Continue
      </wa-button>
    </footer>
  {:else}
    {#if expired}
      <wa-callout variant="warning">
        <wa-icon slot="icon" name="clock"></wa-icon>This QR code has expired.
        Generate another code if needed.
      </wa-callout>
    {:else}
      <wa-callout variant="warning">
        <wa-icon slot="icon" name="triangle-exclamation"></wa-icon>Only show
        this QR code to the verified competitor. Anyone with the code can
        restore access during its two-minute lifetime. Multiple devices may scan
        it.
      </wa-callout>
    {/if}
    {#if error}<p role="alert">{error}</p>{/if}
    {#if grant}
      <div class="qr-content" class:expired>
        {#key grant.token}<GrantQr
            token={grant.token}
            path="/recover"
            label={expired
              ? "Expired recovery QR code"
              : "Competitor recovery QR code"}
            showLink={!expired}
          />{/key}
      </div>
    {/if}
    <footer>
      <wa-button
        size="s"
        appearance="plain"
        disabled={pending}
        onclick={() => {
          step = "verify";
          grant = undefined;
        }}
      >
        Back
      </wa-button>
      <wa-button size="s" loading={pending} onclick={generate}>
        {grant ? "Regenerate" : "Generate recovery QR"}
      </wa-button>
      <wa-button
        size="s"
        variant="brand"
        disabled={!grant || pending}
        onclick={() => {
          grant = undefined;
          navigate(backPath);
        }}
      >
        Done
      </wa-button>
    </footer>
  {/if}
</section>

<style>
  .recovery {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-m);
    max-width: 40rem;
    margin-inline: auto;
  }
  h1,
  h2 {
    margin: 0;
  }
  wa-stepper {
    font-size: var(--wa-font-size-s);
  }
  .qr-content {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-s);
  }
  .expired {
    filter: grayscale(1) blur(1.25px);
    opacity: 0.55;
  }
  footer {
    display: flex;
    justify-content: flex-end;
    gap: var(--wa-space-2xs);
    flex-wrap: wrap;
  }
</style>
