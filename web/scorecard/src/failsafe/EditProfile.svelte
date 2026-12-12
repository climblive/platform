<script lang="ts">
  import {
    getCategoriesQuery,
    getCompetitorQuery,
    getCompetitionQuery,
    patchCompetitorMutation,
    registerCompetitorMutation,
    scrubCompetitorMutation,
  } from "@climblive/lib/queries";
  import { maskScrubbedName, SyncedTime, z } from "@climblive/lib/utils";
  import { add, formatDistance, isBefore } from "date-fns";
  import { onMount } from "svelte";

  type Props = {
    competitionId: number;
    competitorId: number;
  };

  const { competitionId, competitorId }: Props = $props();

  let form: HTMLFormElement | undefined = $state();
  let showInfo = $state(false);

  const competitorQuery = $derived(getCompetitorQuery(competitorId));
  const competitionQuery = $derived(getCompetitionQuery(competitionId));
  const categoriesQuery = $derived(getCategoriesQuery(competitionId));
  const patchCompetitor = $derived(patchCompetitorMutation(competitorId));
  const registerCompetitor = $derived(registerCompetitorMutation(competitorId));
  const scrubCompetitor = $derived(scrubCompetitorMutation(competitorId));
  const time = new SyncedTime(60_000);
  onMount(() => {
    time.start();
    return () => time.stop();
  });

  let competitor = $derived(competitorQuery.data);
  let competition = $derived(competitionQuery.data);
  let categories = $derived(categoriesQuery.data);
  let selectedCategory = $derived(
    categories?.find(({ id }) => id === competitor?.categoryId),
  );

  const retentionDuration = $derived.by(() =>
    competitor?.scrubBefore && !isBefore(competitor.scrubBefore, time.current)
      ? formatDistance(competitor.scrubBefore, time.current)
      : undefined,
  );
  const registrationRetentionDuration = $derived.by(() => {
    const base = new Date(0);
    return formatDistance(
      add(base, {
        minutes: (competition?.nameRetentionTime ?? 0) / 60_000_000_000,
      }),
      base,
    );
  });

  const handleSubmit = (event: SubmitEvent) => {
    event.preventDefault();

    if (!form || !competitor) {
      return;
    }

    const formData = new FormData(form);
    const name = formData.get("name")?.toString().trim();
    const categoryId = formData.get("categoryId")?.toString().trim();

    if (name && categoryId) {
      const result = z.string().trim().min(1).max(64).safeParse(name);
      if (!result.success) {
        window.alert(result.error.issues[0].message);
        return;
      }

      const request = { name: result.data, categoryId: Number(categoryId) };
      const options = {
        onError: () => window.alert("Failed to save registration data."),
      };

      if (competitor.entered) {
        patchCompetitor.mutate(request, options);
      } else {
        registerCompetitor.mutate(
          { ...request, withdrawnFromFinals: false },
          options,
        );
      }
    }
  };

  const handleScrub = () => {
    if (
      !window.confirm(
        "Your name will be permanently removed and your results will be anonymized. This action cannot be undone.\n\nBe aware that without a name, you will lose your chance at finals and you cannot take part in any prize raffles.",
      )
    ) {
      return;
    }

    scrubCompetitor.mutate(undefined, {
      onSuccess: () => window.location.reload(),
      onError: () => window.alert("Failed to remove your name."),
    });
  };
</script>

{#if categories && competitor}
  <form onsubmit={handleSubmit} bind:this={form}>
    <div class="name-row">
      <input
        required
        placeholder="Name"
        name="name"
        type="text"
        value={competitor.scrubbedAt !== undefined
          ? `Unknown Crusher ${maskScrubbedName(competitor.id)}`
          : competitor.name}
        aria-label="Name"
        disabled={competitor.scrubbedAt !== undefined}
      />
      {#if competitor.entered && !competitor.scrubbedAt}
        <button type="button" onclick={() => (showInfo = !showInfo)}>
          Info
        </button>
      {/if}
    </div>
    {#if !competitor.entered && competition}
      <p class="info">
        Your name will be stored for {registrationRetentionDuration} after the competition
        ends, after which it will be removed and your results anonymized.
      </p>
    {:else if showInfo}
      <p class="info">
        {#if retentionDuration}
          Your name will be kept stored for {retentionDuration} from now, after which
          it will be removed and your results anonymized.
        {:else}
          Your name will be removed and your results anonymized shortly.
        {/if}
      </p>
    {/if}
    <select
      name="categoryId"
      required
      value={selectedCategory?.id}
      aria-label="Category"
      disabled={competitor.scrubbedAt !== undefined}
    >
      {#each categories as category (category.id)}
        <option value={category.id}>{category.name}</option>
      {/each}
    </select>
    <div class="actions">
      {#if competitor.name}<button
          type="button"
          disabled={scrubCompetitor.isPending}
          onclick={handleScrub}
        >
          Remove my name
        </button>{/if}
      <button
        type="submit"
        disabled={competitor.scrubbedAt !== undefined ||
          patchCompetitor.isPending ||
          registerCompetitor.isPending ||
          scrubCompetitor.isPending}
      >
        {competitor.entered ? "Update" : "Register"}
      </button>
    </div>
  </form>
{/if}

<style>
  .info {
    padding: var(--wa-space-s);
    border: 1px solid;
    border-radius: 0.25rem;
    margin: 0;
  }

  form {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-m);
  }

  .name-row,
  .actions {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
  }

  .name-row input {
    flex-grow: 1;
  }

  .actions {
    justify-content: space-between;
  }
</style>
