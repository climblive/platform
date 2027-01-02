<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import { SignOutDialog } from "@climblive/lib/components";
  import {
    currentIdentityQueryOptions,
    sessionActions,
  } from "@climblive/lib/queries";
  import { createQuery, useQueryClient } from "@tanstack/svelte-query";

  const { basic = false }: { basic?: boolean } = $props();
  const client = useQueryClient();
  const identity = createQuery(currentIdentityQueryOptions);
  let open = $state(false);
  const activate = () => {
    if (identity.data?.email) {
      open = true;
    } else {
      location.assign(basic ? "/failsafe/reset" : "/reset");
    }
  };
  const signOut = async () => {
    await sessionActions(client).logout();
    client.clear();
    location.assign(basic ? "/failsafe" : "/");
  };
</script>

{#if identity.data}
  <wa-button size="s" appearance="plain" onclick={activate}>
    <wa-icon
      name="right-from-bracket"
      label={identity.data.email ? "Sign out" : "Reset device"}
    ></wa-icon>
  </wa-button>
  {#if open}<SignOutDialog
      bind:open
      email={identity.data.email}
      {signOut}
    />{/if}
{/if}
