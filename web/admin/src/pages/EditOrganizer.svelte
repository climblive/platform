<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import type WaDialog from "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import "@awesome.me/webawesome/dist/components/input/input.js";
  import { GenericForm, name } from "@climblive/lib/forms";
  import { patchOrganizerMutation } from "@climblive/lib/queries";
  import { toastError, z } from "@climblive/lib/utils";
  import { type Snippet } from "svelte";

  type Props = {
    organizerId: number;
    currentName: string;
    children: Snippet<[{ editOrganizer: () => void }]>;
  };

  let dialog: WaDialog | undefined = $state();
  const formSchema = z.object({ name: z.string().trim().min(1).max(32) });

  const { organizerId, currentName, children }: Props = $props();

  const patchOrganizer = $derived(patchOrganizerMutation(organizerId));

  const handleOpen = () => {
    if (dialog) {
      dialog.open = true;
    }
  };

  const handleCancel = () => {
    if (dialog) {
      dialog.open = false;
    }
  };

  const handleSubmit = ({ name }: { name: string }) => {
    patchOrganizer.mutate(
      { name },
      {
        onSuccess: () => {
          handleCancel();
        },
        onError: (error) =>
          toastError(error, "Failed to update organizer name."),
      },
    );
  };
</script>

<div>
  {@render children({ editOrganizer: handleOpen })}

  <wa-dialog bind:this={dialog} label="Edit organizer">
    <GenericForm schema={formSchema} submit={handleSubmit}>
      <wa-input {@attach name("name")} value={currentName} label="Name" required
      ></wa-input>

      <div class="controls">
        <wa-button appearance="plain" onclick={handleCancel} type="button">
          Cancel
        </wa-button>
        <wa-button
          variant="neutral"
          appearance="accent"
          type="submit"
          loading={patchOrganizer.isPending}
        >
          Save
        </wa-button>
      </div>
    </GenericForm>
  </wa-dialog>
</div>

<style>
  .controls {
    display: flex;
    justify-content: flex-end;
    gap: var(--wa-space-xs);
    margin-top: var(--wa-space-m);
  }
</style>
