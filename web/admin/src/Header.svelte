<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import { AppHeader } from "@climblive/lib/components";
  import { getHealthQuery, getSelfQuery } from "@climblive/lib/queries";
  import { onMount } from "svelte";
  import { navigate } from "svelte-routing";
  import Spotlight from "./components/Spotlight.svelte";

  let print = $state(false);

  const selfQuery = $derived(getSelfQuery());
  const self = $derived(selfQuery.data);

  const healthQuery = $derived(self?.admin ? getHealthQuery() : undefined);
  const health = $derived(healthQuery?.data);

  const issues = $derived(
    health?.filter(({ healthy }) => !healthy).length ?? 0,
  );

  onMount(() => {
    const urlParams = new URLSearchParams(window.location.search);
    if (urlParams.get("print") !== null) {
      print = true;
    }
  });
</script>

{#if !print}
  <AppHeader href="/admin/">
    <Spotlight />
    <wa-button
      onclick={() => navigate("./help")}
      size="s"
      variant="neutral"
      appearance="plain"
    >
      <wa-icon name="headset"></wa-icon>
    </wa-button>
    {#if self?.admin}
      <wa-button
        onclick={() => navigate("./health")}
        size="s"
        appearance="plain"
        variant={issues > 0 ? "danger" : "success"}
      >
        <wa-icon name="heart-pulse"></wa-icon>
      </wa-button>
    {/if}
    <wa-button
      size="s"
      appearance="plain"
      onclick={() => navigate("/admin/profile")}
    >
      <wa-icon name="circle-user" label="Account profile"></wa-icon>
    </wa-button>
  </AppHeader>
{/if}
