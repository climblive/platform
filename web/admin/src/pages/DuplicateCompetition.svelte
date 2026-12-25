<script lang="ts">
  import NameRetentionInput from "@/components/NameRetentionInput.svelte";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/checkbox/checkbox.js";
  import "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import { GenericForm, name } from "@climblive/lib/forms";
  import type { CompetitionDuplicationRequest } from "@climblive/lib/models";
  import {
    duplicateCompetitionMutation,
    getCategoriesQuery,
    getProblemsQuery,
  } from "@climblive/lib/queries";
  import { toastError, z } from "@climblive/lib/utils";
  import type { Snippet } from "svelte";
  import { navigate } from "svelte-routing";

  type Props = {
    competitionId: string;
    competitionName: string;
    open?: boolean;
    onClose?: () => void;
    children?: Snippet<[{ duplicateCompetition: () => void }]>;
  };

  let {
    competitionId,
    competitionName,
    children: trigger,
    onClose,
    ...rest
  }: Props = $props();

  let open = $derived(rest.open);

  const formSchema = z.object({
    includeProblems: z.coerce.boolean().default(false),
    includeCategories: z.coerce.boolean().default(false),
    nameRetentionTime: z.coerce.number(),
  });

  const duplicateCompetition = $derived(
    duplicateCompetitionMutation(competitionId),
  );

  const problemsQuery = $derived(
    getProblemsQuery(competitionId, { enabled: () => !!open }),
  );
  const categoriesQuery = $derived(
    getCategoriesQuery(competitionId, { enabled: () => !!open }),
  );

  const handleDuplication = () => {
    open = true;
  };

  const handleCancel = () => {
    open = false;
  };

  const confirmDuplication = (request: CompetitionDuplicationRequest) => {
    if (duplicateCompetition.isPending) {
      return;
    }

    duplicateCompetition.mutate(request, {
      onSuccess: (duplicate) => {
        handleCancel();
        navigate(`/admin/competitions/${duplicate.id}`);
      },
      onError: (error) => {
        toastError(error, "Failed to duplicate competition.");
      },
    });
  };
</script>

<GenericForm schema={formSchema} submit={confirmDuplication}>
  {#snippet children(form)}
    {#if trigger}
      {@render trigger({ duplicateCompetition: handleDuplication })}
    {/if}

    <wa-dialog
      label="Duplicate competition"
      {open}
      onwa-after-hide={() => {
        open = false;
        onClose?.();
      }}
    >
      {#if open}
        <div class="content">
          <p>
            You are about to create a copy of the competition <strong>
              {competitionName}
            </strong>. Tickets, results and raffles will not be copied.
          </p>
          <wa-checkbox {@attach name("includeProblems")} checked>
            {#if problemsQuery.data?.length === 1}
              Copy 1 problem
            {:else}
              Copy all {problemsQuery.data
                ? `${problemsQuery.data.length} `
                : ""}problems
            {/if}
          </wa-checkbox>
          <wa-checkbox {@attach name("includeCategories")} checked>
            {#if categoriesQuery.data?.length === 1}
              Copy 1 category
            {:else}
              Copy all {categoriesQuery.data
                ? `${categoriesQuery.data.length} `
                : ""}categories
            {/if}
          </wa-checkbox>
          <NameRetentionInput />
        </div>
      {/if}
      <wa-button slot="footer" appearance="plain" onclick={handleCancel}>
        Cancel
      </wa-button>
      <wa-button
        slot="footer"
        variant="warning"
        onclick={() => form.requestSubmit()}
        loading={duplicateCompetition.isPending}
      >
        Duplicate
        <wa-icon slot="start" name="copy"></wa-icon>
      </wa-button>
    </wa-dialog>
  {/snippet}
</GenericForm>

<style>
  wa-dialog {
    white-space: normal;
  }

  .content {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-m);
  }

  p {
    margin: 0;
  }
</style>
