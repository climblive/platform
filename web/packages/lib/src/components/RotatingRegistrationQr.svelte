<script lang="ts">
  import { onMount } from "svelte";
  import type { SignedToken } from "../models";
  import {
    registrationStream,
    type RegistrationConnection,
  } from "../utils/registrationStream";
  import RegistrationQr from "./RegistrationQr.svelte";
  import "@awesome.me/webawesome/dist/components/badge/badge.js";

  const {
    competitionId,
    competitionName,
  }: { competitionId: string; competitionName?: string } = $props();
  let grant = $state<SignedToken>();
  let connection = $state<RegistrationConnection>("connecting");
  onMount(() =>
    registrationStream(competitionId, (state, token) => {
      connection = state;
      grant = token;
    }),
  );
</script>

<section aria-label="Live registration">
  <header>
    {#if competitionName}<h1>{competitionName}</h1>{/if}
    <span aria-live="polite">
      <wa-badge
        variant={connection === "connected"
          ? "success"
          : connection === "paused"
            ? "danger"
            : "warning"}
      >
        {#if connection === "connected"}Connected
        {:else if connection === "stopped"}Registration stopped
        {:else if connection === "paused"}Offline
        {:else}{connection === "connecting"
            ? "Connecting"
            : "Reconnecting"}…{/if}
      </wa-badge>
    </span>
  </header>
  <h2>Scan to register</h2>
  <div class="code">
    {#if grant}<RegistrationQr {grant} showLink={false} />{/if}
  </div>
</section>

<style>
  section {
    text-align: center;
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-s);
    min-height: 0;
  }
  header {
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: var(--wa-space-s);
    flex-wrap: wrap;
  }
  h1 {
    margin: 0;
    font-size: var(--wa-font-size-xl);
  }
  h2 {
    margin: 0;
    flex-shrink: 0;
    font-size: var(--wa-font-size-m);
    font-weight: var(--wa-font-weight-normal);
  }
  .code {
    container-type: size;
    height: 384px;
    min-height: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    --qr-width: min(100cqw, 100cqh);
  }
</style>
