<script lang="ts">
  import type { ScorecardSession } from "@/types";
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
  import { SyncedTime, toastUnexpectedError, z } from "@climblive/lib/utils";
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
  const profileSchema = z.object({ name: z.string().min(1) });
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
    navigate(`/${competitor?.registrationCode}`);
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
        onError: () =>
          toastUnexpectedError("Failed to save registration data."),
      },
    );
  };

  const handleScrub = () => {
    scrubCompetitor.mutate(undefined, {
      onSuccess: gotoScorecard,
      onError: () => toastUnexpectedError("Failed to remove your name."),
    });
  };

  const handleCategoryChange = (event: Event) => {
    const select = event.currentTarget as WaSelect;
    const previousValue = competitor?.categoryId?.toString() ?? "";
    const categoryId = Number(select.value);

    patchCategory.mutate(
      { categoryId },
      {
        onError: () => {
          select.value = previousValue;
          toastUnexpectedError("Failed to save category.");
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
        onError: () => {
          toggle.checked = previousValue;
          toastUnexpectedError("Failed to save settings.");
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
        <a
          class="back-link"
          href={`/${competitor.registrationCode}`}
          onclick={(event) => {
            event.preventDefault();
            gotoScorecard();
          }}
        >
          <wa-icon name="arrow-left"></wa-icon>
          Back to scorecard
        </a>

        <section aria-labelledby="profile-heading">
          <h2 id="profile-heading">Profile</h2>
          <GenericForm schema={profileSchema} submit={handleSubmit}>
            <fieldset>
              <wa-input
                size="s"
                {@attach name("name")}
                label="Name"
                type="text"
                required
                value={competitor.name}
                {disabled}
              ></wa-input>
              <div class="controls">
                <wa-button
                  size="s"
                  type="submit"
                  loading={patchCompetitor.isPending}
                  variant="neutral"
                  appearance="accent"
                  {disabled}
                  >Save
                </wa-button>
              </div>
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
              onchange={handleSettingsChange}>Opt out of finals</wa-switch
            >
          </fieldset>
        </section>

        {#if !competitor.scrubbedAt}
          <section aria-labelledby="privacy-heading">
            <h2 id="privacy-heading">Privacy</h2>
            <wa-callout variant="neutral" size="s">
              <wa-icon slot="icon" name="circle-info"></wa-icon>
              <div class="privacy-content">
                <div>
                  {#if retentionDuration}
                    Your name will be kept stored for {retentionDuration} from now,
                    after which it will be removed and your results anonymized.
                  {:else}
                    Your name will be removed and your results anonymized
                    shortly.
                  {/if}
                </div>
                {#if !!competitor.name}
                  <wa-button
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
              </div>
            </wa-callout>
          </section>
        {/if}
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
      }}>Cancel</wa-button
    >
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

  .back-link {
    align-self: start;
    display: inline-flex;
    align-items: center;
    gap: var(--wa-space-xs);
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

  .controls {
    display: flex;
    flex-wrap: wrap;
    justify-content: end;
    gap: var(--wa-space-xs);
  }

  .privacy-content {
    display: flex;
    flex-direction: column;
    align-items: start;
    gap: var(--wa-space-s);
  }
</style>
