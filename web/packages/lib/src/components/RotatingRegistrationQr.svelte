<script lang="ts">
  import { onMount } from "svelte";
  import type { SignedToken } from "../models";
  import {
    registrationStream,
    type RegistrationConnection,
  } from "../utils/registrationStream";
  import RegistrationQr from "./RegistrationQr.svelte";
  import "@awesome.me/webawesome/dist/components/badge/badge.js";

  const { competitionId }: { competitionId: string } = $props();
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
  <h2>Scan to register</h2>
  <p role="status" aria-live="polite">
    {#if connection === "connected"}<wa-badge variant="success">
        Connected
      </wa-badge>
    {:else if connection === "stopped"}Registration stopped. Ask the organizer
      for help.
    {:else if connection === "paused"}Offline
    {:else}{connection === "connecting" ? "Connecting" : "Reconnecting"}…{/if}
  </p>
  {#if grant}<RegistrationQr {grant} showLink={false} />{/if}
</section>

<style>
  section {
    text-align: center;
  }
</style>
