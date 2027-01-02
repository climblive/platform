<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import "@awesome.me/webawesome/dist/components/stepper/stepper.js";
  import "@awesome.me/webawesome/dist/components/step/step.js";
  import {
    Breadcrumbs,
    GrantQr,
    ScorecardPreview,
    useEvents,
  } from "@climblive/lib/components";
  import { competitorAccessUpdatedEventSchema } from "@climblive/lib/models";
  import { toastError, toast } from "@climblive/lib/utils";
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
  const actions = recoveryActions(useQueryClient());
  const { subscribeEvents, unsubscribeEvents } = useEvents();
  const watchAccess = () => {
    if (!competitor.data) {
      return;
    }
    const subscription = subscribeEvents(
      [
        {
          competitionId: competitor.data.competitionId,
          competitorId,
          eventTypes: { COMPETITOR_ACCESS_UPDATED: {} },
        },
      ],
      (_, event) => {
        const update = competitorAccessUpdatedEventSchema.parse(
          JSON.parse(event.data),
        );
        if (
          update.competitorId === competitorId &&
          update.granted &&
          step === "qr"
        ) {
          step = "complete";
          grant = undefined;
        }
      },
    );
    return () => unsubscribeEvents(subscription);
  };
  const backPath = $derived(
    `/admin/competitions/${competitor.data?.competitionId}/competitors/${competitorId}`,
  );
  let step = $state("verify");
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
    if (step !== "qr" || pending) {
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
  const copyLink = async () => {
    if (expired) {
      await generate();
      return;
    }
    if (!grant || pending) {
      return;
    }
    try {
      await navigator.clipboard.writeText(
        `${location.origin}/recover#grant=${encodeURIComponent(grant.token)}`,
      );
      toast({
        title: "Recovery link copied",
        message: "",
        icon: "copy",
        variant: "success",
      });
    } catch (reason) {
      toastError(reason, "Unable to copy the recovery link.");
    }
  };
</script>

<section class="recovery" {@attach watchAccess}>
  <Breadcrumbs
    items={[
      { label: "Competitor", href: backPath },
      { label: "Restore access" },
    ]}
  />
  <h2>Restore access</h2>
  <wa-stepper
    label="Restore access"
    orientation="horizontal"
    size="s"
    linear
    active={step}
  >
    <wa-step name="verify" completed={step !== "verify"}>
      Verify identity
    </wa-step>
    <wa-step name="qr" completed={step === "complete"}>
      Have competitor scan QR code
    </wa-step>
    <wa-step name="complete" completed={step === "complete"}>
      Access restored
    </wa-step>
  </wa-stepper>
  {#if competitor.isError || competition.isError || categories.isError}
    <wa-callout variant="warning" role="alert">
      Unable to load competitor details. Check your access and connection.
    </wa-callout>
  {:else if !competitor.data || !competition.data || !categories.data}<p
      role="status"
    >
      Loading competitor…
    </p>
  {:else if step === "verify"}
    <wa-callout variant="neutral">
      <wa-icon slot="icon" name="circle-info"></wa-icon>
      Verify the competitor’s identity before restoring access. Ask them to confirm
      their name and competition details.
    </wa-callout>
    <ScorecardPreview competitor={competitor.data} linked={false} />
    <footer>
      <wa-button size="s" appearance="plain" onclick={() => navigate(backPath)}>
        Cancel
      </wa-button>
      <wa-button
        size="s"
        variant="brand"
        onclick={() => {
          step = "qr";
          void generate();
        }}
      >
        Continue
      </wa-button>
    </footer>
  {:else if step === "complete"}
    <wa-callout variant="success">
      <wa-icon slot="icon" name="circle-check"></wa-icon>The competitor has
      regained access to their scorecard.
    </wa-callout>
    <ScorecardPreview competitor={competitor.data} linked={false} />
  {:else}
    {#if error}<wa-callout variant="warning" role="alert">
        {error}
      </wa-callout>{/if}
    {#if pending && !grant}<span role="status">
        Generating recovery QR…
      </span>{/if}
    {#if grant}
      <button
        class="qr-content"
        class:expired
        disabled={pending}
        onclick={copyLink}
        aria-label={expired
          ? "Generate new recovery QR code"
          : "Copy recovery link"}
      >
        {#key grant.token}<GrantQr
            token={grant.token}
            path="/recover"
            label={expired
              ? "Expired recovery QR code"
              : "Competitor recovery QR code"}
            showLink={false}
          />{/key}
      </button>
    {:else if !pending}
      <wa-button size="s" onclick={generate}>Try again</wa-button>
    {/if}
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
  h2,
  p {
    margin: 0;
  }
  h2 {
    font-size: var(--wa-font-size-xl);
  }
  wa-stepper {
    font-size: var(--wa-font-size-s);
  }
  .qr-content {
    display: block;
    border: 0;
    padding: 0;
    background: transparent;
    width: min(100%, 384px);
    align-self: center;
    cursor: pointer;
  }
  .expired {
    filter: grayscale(1);
    opacity: 0.55;
  }
  footer {
    display: flex;
    justify-content: flex-end;
    gap: var(--wa-space-2xs);
    flex-wrap: wrap;
  }
</style>
