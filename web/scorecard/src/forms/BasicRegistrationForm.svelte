<script lang="ts">
  import type { CompetitorRegistrationRequest } from "@climblive/lib/models";
  import { getCategoriesQuery } from "@climblive/lib/queries";
  import type { Snippet } from "svelte";

  const {
    competitionId,
    submit,
    pending = false,
    disabled = false,
    now = Date.now(),
    callout,
    children,
  }: {
    competitionId: string;
    submit: (request: CompetitorRegistrationRequest) => void;
    pending?: boolean;
    disabled?: boolean;
    now?: number;
    callout?: Snippet;
    children?: Snippet;
  } = $props();
  const categories = $derived(getCategoriesQuery(competitionId));
  const handleSubmit = (event: SubmitEvent) => {
    event.preventDefault();
    if (pending || disabled) {
      return;
    }
    const data = new FormData(event.currentTarget as HTMLFormElement);
    submit({
      name: String(data.get("name")),
      categoryId: Number(data.get("categoryId")),
      withdrawnFromFinals: false,
    });
  };
</script>

<form onsubmit={handleSubmit}>
  <fieldset disabled={disabled || pending}>
    <label>Name <input name="name" required maxlength="64" /></label>
    {@render callout?.()}
    <label>
      Category
      <select name="categoryId" required>
        {#each categories.data ?? [] as category (category.id)}
          <option
            value={category.id}
            disabled={now > category.timeEnd.getTime()}
          >
            {category.name}
          </option>
        {/each}
      </select>
    </label>
    <button type="submit">Register</button>
  </fieldset>
  {@render children?.()}
</form>

<style>
  fieldset {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-s);
    padding: var(--wa-space-m);
  }
</style>
