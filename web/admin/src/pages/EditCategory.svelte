<script lang="ts">
  import Loader from "@/components/Loader.svelte";
  import Redirect from "@/components/Redirect.svelte";
  import CategoryForm, { formSchema } from "@/forms/CategoryForm.svelte";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import type { CategoryPatch } from "@climblive/lib/models";
  import {
    getCategoryQuery,
    patchCategoryMutation,
  } from "@climblive/lib/queries";
  import { toastError } from "@climblive/lib/utils";
  import { navigate, useLocation } from "svelte-routing";

  interface Props {
    categoryId: number;
  }

  let { categoryId }: Props = $props();
  const location = useLocation();

  const categoryQuery = $derived(getCategoryQuery(categoryId));
  const patchCategory = $derived(patchCategoryMutation(categoryId));

  const category = $derived(categoryQuery.data);
  const canonicalPath = $derived(
    category
      ? `/admin/competitions/${category.competitionId}/categories/${categoryId}/edit`
      : undefined,
  );

  const handleSubmit = async (patch: CategoryPatch) => {
    patchCategory.mutate(patch, {
      onSuccess: (category) =>
        navigate(`/admin/competitions/${category.competitionId}#categories`),
      onError: (error) => toastError(error, "Failed to save category."),
    });
  };
</script>

{#if canonicalPath && $location.pathname !== canonicalPath}
  <Redirect to={`${canonicalPath}${$location.search}${$location.hash ?? ""}`} />
{:else if category === undefined}
  <Loader />
{:else}
  <CategoryForm submit={handleSubmit} data={category} schema={formSchema}>
    <div class="controls">
      <wa-button
        size="s"
        type="button"
        appearance="plain"
        onclick={() =>
          navigate(`/admin/competitions/${category.competitionId}#categories`)}
      >
        Cancel
      </wa-button>
      <wa-button
        size="s"
        type="submit"
        loading={patchCategory.isPending}
        variant="neutral"
      >
        Save
      </wa-button>
    </div>
  </CategoryForm>
{/if}

<style>
  .controls {
    display: flex;
    gap: var(--wa-space-xs);
    justify-content: right;
  }
</style>
