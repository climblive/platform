<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import { EmptyState } from "@climblive/lib/components";
  import { getSelfQuery } from "@climblive/lib/queries";
  import { getContext } from "svelte";
  import { navigate } from "svelte-routing";
  import type { Writable } from "svelte/store";
  import CreateOrganizer from "./CreateOrganizer.svelte";

  const selfQuery = $derived(getSelfQuery());

  const self = $derived(selfQuery.data);

  const selectedOrganizer =
    getContext<Writable<number | undefined>>("selectedOrganizer");

  $effect(() => {
    if (self === undefined) {
      return;
    }

    if (!self.organizers.some(({ id }) => id === $selectedOrganizer)) {
      $selectedOrganizer = undefined;
    }

    if ($selectedOrganizer === undefined && self.organizers.length > 0) {
      $selectedOrganizer = self.organizers[0].id;
    }

    if ($selectedOrganizer !== undefined) {
      setTimeout(() => {
        navigate(`/admin/organizers/${$selectedOrganizer}/competitions`, {
          replace: true,
        });
      });
    }
  });
</script>

{#if self?.organizers.length === 0}
  <EmptyState
    title="No organizers"
    description="Create an organizer or ask a co-organizer for an invite to join."
  >
    {#snippet actions()}
      <CreateOrganizer>
        {#snippet children({ createOrganizer })}
          <wa-button
            variant="neutral"
            appearance="accent"
            onclick={createOrganizer}
          >
            Create organizer
          </wa-button>
        {/snippet}
      </CreateOrganizer>
    {/snippet}
  </EmptyState>
{/if}
