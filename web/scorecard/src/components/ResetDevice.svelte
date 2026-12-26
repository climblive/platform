<script lang="ts">
  import { sessionActions } from "@climblive/lib/queries";
  import { useQueryClient } from "@tanstack/svelte-query";
  const client = useQueryClient();
  let error = $state(false);
  const reset = async () => {
    if (
      !window.confirm(
        "Reset this device? Anonymous competition access will be lost on this device. Your results will remain, but you will need organizer-assisted recovery when available. This also signs out any named account on this device.",
      )
    ) {
      return;
    }
    try {
      await sessionActions(client).logout();
      client.clear();
      location.assign(
        location.pathname.startsWith("/failsafe") ? "/failsafe" : "/",
      );
    } catch {
      error = true;
    }
  };
</script>

<details>
  <summary>Device options</summary>
  <button type="button" onclick={reset}>Reset this device</button>
  {#if error}<p role="alert">
      Could not reset this device. Please try again.
    </p>{/if}
</details>
