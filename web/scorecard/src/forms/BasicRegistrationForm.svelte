<script lang="ts">
  import type { CompetitorRegistrationRequest } from "@climblive/lib/models";
  import { getCategoriesQuery } from "@climblive/lib/queries";

  const {
    competitionId,
    submit,
    pending = false,
    disabled = false,
  }: {
    competitionId: string;
    submit: (request: CompetitorRegistrationRequest) => void;
    pending?: boolean;
    disabled?: boolean;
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
    <label>
      Category
      <select name="categoryId" required>
        {#each categories.data ?? [] as category (category.id)}
          <option value={category.id}>{category.name}</option>
        {/each}
      </select>
    </label>
    <button type="submit">Register</button>
  </fieldset>
</form>
