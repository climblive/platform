<script lang="ts">
  import { onMount } from "svelte";
  import { navigate } from "svelte-routing";

  const { to }: { to: string } = $props();

  onMount(() => {
    navigate(to, { replace: true });
  });
</script>
