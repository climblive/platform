<script lang="ts">
  import { ResetDevicePage } from "@climblive/lib/components";
  import { sessionActions } from "@climblive/lib/queries";
  import { useQueryClient } from "@tanstack/svelte-query";

  const { basic = false }: { basic?: boolean } = $props();
  const client = useQueryClient();
  const cancelHref = $derived(
    basic
      ? "/failsafe"
      : new URLSearchParams(location.search).get("from") === "kiosk"
        ? "/kiosk"
        : "/",
  );
  const reset = async () => {
    await sessionActions(client).logout();
    client.clear();
    location.replace(cancelHref);
  };
</script>

<ResetDevicePage {reset} {cancelHref} {basic} />
