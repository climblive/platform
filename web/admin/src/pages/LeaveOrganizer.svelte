<script lang="ts">
  import type { WaHideEvent } from "@awesome.me/webawesome";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import { getSelfQuery, leaveOrganizerMutation } from "@climblive/lib/queries";
  import { toastError } from "@climblive/lib/utils";
  import { isAxiosError } from "axios";
  import type { Snippet } from "svelte";
  import { navigate } from "svelte-routing";

  type Props = {
    organizerId: number;
    organizerName: string;
    children: Snippet<[{ leaveOrganizer: () => void }]>;
  };

  const { organizerId, organizerName, children }: Props = $props();

  let open = $state(false);
  const selfQuery = $derived(getSelfQuery());
  const leaveOrganizer = $derived(leaveOrganizerMutation(organizerId));

  const confirmLeave = async () => {
    try {
      await leaveOrganizer.mutateAsync(undefined);
      const nextOrganizer = selfQuery.data?.organizers.find(
        ({ id }) => id !== organizerId,
      );
      open = false;
      navigate(
        nextOrganizer
          ? `/admin/organizers/${nextOrganizer.id}/competitions`
          : "/admin",
        { replace: true },
      );
    } catch (error) {
      const message =
        isAxiosError(error) && error.response?.status === 409
          ? "You cannot leave as the last member of an organizer."
          : "Failed to leave organizer.";
      toastError(error, message);
    }
  };
</script>

{@render children({ leaveOrganizer: () => (open = true) })}

<wa-dialog
  label="Leave organizer"
  {open}
  onwa-hide={(event: WaHideEvent) => {
    if (leaveOrganizer.isPending) {
      event.preventDefault();
    }
  }}
  onwa-after-hide={() => (open = false)}
>
  You will lose access to <strong>{organizerName}</strong> and its competitions.
  You will need a new invite to rejoin.

  <wa-button
    slot="footer"
    appearance="plain"
    disabled={leaveOrganizer.isPending}
    onclick={() => (open = false)}
  >
    Cancel
  </wa-button>
  <wa-button
    slot="footer"
    variant="danger"
    loading={leaveOrganizer.isPending}
    onclick={confirmLeave}
  >
    <wa-icon slot="start" name="right-from-bracket"></wa-icon>
    Leave organizer
  </wa-button>
</wa-dialog>
