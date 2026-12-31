<script lang="ts">
  import ResetDevice from "@/components/ResetDevice.svelte";
  import type { ScorecardSession } from "@/types";
  import "@awesome.me/webawesome/dist/components/breadcrumb/breadcrumb.js";
  import "@awesome.me/webawesome/dist/components/breadcrumb-item/breadcrumb-item.js";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import type WaDialog from "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import "@awesome.me/webawesome/dist/components/input/input.js";
  import "@awesome.me/webawesome/dist/components/option/option.js";
  import "@awesome.me/webawesome/dist/components/select/select.js";
  import type WaSelect from "@awesome.me/webawesome/dist/components/select/select.js";
  import "@awesome.me/webawesome/dist/components/switch/switch.js";
  import type WaSwitch from "@awesome.me/webawesome/dist/components/switch/switch.js";
  import {
    CompetitionStateProvider,
    SaveIndicator,
  } from "@climblive/lib/components";
  import { checked, GenericForm, name, value } from "@climblive/lib/forms";
  import type { CompetitorPatch } from "@climblive/lib/models";
  import {
    getCategoriesQuery,
    getCompetitionQuery,
    getCompetitorQuery,
    patchCompetitorMutation,
    scrubCompetitorMutation,
  } from "@climblive/lib/queries";
  import { SyncedTime, toastError, z } from "@climblive/lib/utils";
  import { formatDistance, isAfter, isBefore } from "date-fns";
  import { getContext, onMount } from "svelte";
  import { navigate } from "svelte-routing";
  import type { Readable } from "svelte/store";
  import Loading from "./Loading.svelte";

  const session = getContext<Readable<ScorecardSession>>("scorecardSession");

  const competitorQuery = $derived(getCompetitorQuery($session.competitorId));
  const categoriesQuery = $derived(getCategoriesQuery($session.competitionId));
  const patchCategory = $derived(
    patchCompetitorMutation($session.competitorId),
  );
  const patchSettings = $derived(
    patchCompetitorMutation($session.competitorId),
  );
  const profileSchema = z.object({ name: z.string().trim().min(1).max(64) });
  const competitionQuery = $derived(
    getCompetitionQuery($session.competitionId),
  );
  const patchCompetitor = $derived(
    patchCompetitorMutation($session.competitorId),
  );
  const scrubCompetitor = $derived(
    scrubCompetitorMutation($session.competitorId),
  );
  const time = new SyncedTime(60_000);

  onMount(() => {
    time.start();

    return () => time.stop();
  });

  let competitor = $derived(competitorQuery.data);
  let competition = $derived(competitionQuery.data);

  const retentionDuration = $derived.by(() => {
    if (!competitor?.scrubBefore) {
      return undefined;
    }

    const now = time.current;

    if (isBefore(competitor.scrubBefore, now)) {
      return undefined;
    }

    return formatDistance(competitor.scrubBefore, now);
  });

  let scrubDialog: WaDialog | undefined = $state();

  const gotoScorecard = () => {
    navigate(`/scorecards/${competitor?.id}`);
  };

  const handleSubmit = (form: CompetitorPatch) => {
    if (!competitor || patchCompetitor.isPending) {
      return;
    }

    patchCompetitor.mutate(
      {
        ...form,
      },
      {
        onSuccess: gotoScorecard,
        onError: (error) =>
          toastError(error, "Failed to save registration data."),
      },
    );
  };

  const handleScrub = () => {
    scrubCompetitor.mutate(undefined, {
      onSuccess: gotoScorecard,
      onError: (error) => toastError(error, "Failed to remove your name."),
    });
  };

  const handleCategoryChange = (event: Event) => {
    const select = event.currentTarget as WaSelect;
    const previousValue = competitor?.categoryId?.toString() ?? "";
    const categoryId = Number(select.value);

    patchCategory.mutate(
      { categoryId },
      {
        onError: (error) => {
          select.value = previousValue;
          toastError(error, "Failed to save category.");
        },
      },
    );
  };

  const handleSettingsChange = (event: Event) => {
    const toggle = event.currentTarget as WaSwitch;
    const previousValue = competitor?.withdrawnFromFinals ?? false;

    patchSettings.mutate(
      { withdrawnFromFinals: toggle.checked },
      {
        onError: (error) => {
          toggle.checked = previousValue;
          toastError(error, "Failed to save settings.");
        },
      },
    );
  };
</script>

{#if !competitor || !competition}
  <Loading />
{:else}
  <CompetitionStateProvider
    competitionId={competition.id}
    categoryId={competitor.categoryId}
  >
    {#snippet children({ competitionState })}
      {@const disabled =
        competitor.scrubbedAt !== undefined || competitionState === "ENDED"}

      <div class="profile-page">
        <wa-breadcrumb>
          <wa-breadcrumb-item
            href={`/scorecards/${competitor.id}`}
            onclick={(event: MouseEvent) => {
              event.preventDefault();
              gotoScorecard();
            }}
          >
            <wa-icon slot="start" name="clipboard-list"></wa-icon>
            Scorecard
          </wa-breadcrumb-item>
          <wa-breadcrumb-item>Settings</wa-breadcrumb-item>
        </wa-breadcrumb>

        <section aria-labelledby="profile-heading">
          <h2 id="profile-heading">Profile</h2>
          <GenericForm schema={profileSchema} submit={handleSubmit}>
            <fieldset class="profile-fields">
              <wa-input
                size="s"
                {@attach name("name")}
                label="Name"
                type="text"
                required
                value={competitor.name}
                {disabled}
              ></wa-input>
              <wa-button
                size="s"
                type="submit"
                loading={patchCompetitor.isPending}
                variant="neutral"
                appearance="accent"
                {disabled}
              >
                Save
              </wa-button>
            </fieldset>
          </GenericForm>
        </section>

        <section aria-labelledby="category-heading">
          <div class="section-heading">
            <h2 id="category-heading">Category</h2>
            {#if patchCategory.isSuccess}
              <SaveIndicator />
            {/if}
          </div>
          <fieldset>
            <wa-select
              size="s"
              label="Category"
              required
              {@attach value(competitor.categoryId)}
              disabled={disabled ||
                patchCategory.isPending ||
                !categoriesQuery.data}
              onchange={handleCategoryChange}
            >
              {#each categoriesQuery.data ?? [] as category (category.id)}
                <wa-option
                  value={category.id}
                  disabled={isAfter(new Date(), category.timeEnd)}
                  label={category.name}
                >
                  {category.name}
                  {#if category.description}
                    <small>{category.description}</small>
                  {/if}
                </wa-option>
              {/each}
            </wa-select>
          </fieldset>
        </section>

        <section aria-labelledby="settings-heading">
          <div class="section-heading">
            <h2 id="settings-heading">Settings</h2>
            {#if patchSettings.isSuccess}
              <SaveIndicator />
            {/if}
          </div>
          <fieldset>
            <wa-switch
              size="s"
              hint="If you do not wish to participate in the finals, you can give up your spot."
              disabled={disabled || patchSettings.isPending}
              {@attach checked(competitor.withdrawnFromFinals)}
              onchange={handleSettingsChange}
            >
              Opt out of finals
            </wa-switch>
          </fieldset>
        </section>

        {#if !competitor.scrubbedAt}
          <section aria-labelledby="privacy-heading">
            <h2 id="privacy-heading">Privacy</h2>
            <wa-callout variant="neutral" size="s">
              <wa-icon slot="icon" name="circle-info"></wa-icon>
              {#if retentionDuration}
                Your name will be kept stored for {retentionDuration} from now, after
                which it will be removed and your results anonymized.
              {:else}
                Your name will be removed and your results anonymized shortly.
              {/if}
            </wa-callout>
            {#if !!competitor.name}
              <wa-button
                class="scrub-button"
                size="s"
                type="button"
                variant="danger"
                appearance="outlined"
                onclick={() => {
                  if (scrubDialog) {
                    scrubDialog.open = true;
                  }
                }}
              >
                <wa-icon slot="start" name="user-secret"></wa-icon>
                Remove my name
              </wa-button>
            {/if}
          </section>
        {/if}
        <section aria-labelledby="advanced-heading">
          <h2 id="advanced-heading">Advanced</h2>
          <p>
            Resetting removes this device’s scorecard access. You do not need to
            reset it to edit your profile or register for another competition.
          </p>
          <ResetDevice inline />
        </section>
      </div>
    {/snippet}
  </CompetitionStateProvider>

  <wa-dialog bind:this={scrubDialog} label="Remove your name">
    Your name will be <strong>permanently</strong> removed and your results will
    be anonymized. This action cannot be undone.
    <br /><br />
    Be aware that without a name, you will lose your chance at finals and you cannot
    take part in any prize raffles.
    <wa-button
      size="s"
      slot="footer"
      appearance="plain"
      onclick={() => {
        if (scrubDialog) {
          scrubDialog.open = false;
        }
      }}
    >
      Cancel
    </wa-button>
    <wa-button
      size="s"
      slot="footer"
      variant="danger"
      loading={scrubCompetitor.isPending}
      onclick={handleScrub}
    >
      <wa-icon slot="start" name="user-secret"></wa-icon>
      Remove my name anyway
    </wa-button>
  </wa-dialog>
{/if}

<style>
  .profile-page {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-l);
    padding: var(--wa-space-m);
  }

  section {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-s);
  }

  .section-heading {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--wa-space-s);
  }

  h2 {
    margin: 0;
    font-size: var(--wa-font-size-l);
  }

  fieldset {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-s);
    margin: 0;
  }

  .profile-fields {
    flex-direction: row;
    align-items: end;

    wa-input {
      flex: 1;
      min-width: 0;
    }
  }

  .scrub-button {
    align-self: start;
  }
</style>
