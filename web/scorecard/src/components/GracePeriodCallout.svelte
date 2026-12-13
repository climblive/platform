<script lang="ts">
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import { SyncedTime } from "@climblive/lib/utils";
  import { formatDistance } from "date-fns";
  import { onMount } from "svelte";

  interface Props {
    endTime: Date;
  }

  const { endTime }: Props = $props();
  const time = new SyncedTime(1_000);
  const timeRemaining = $derived(formatDistance(endTime, time.current));

  onMount(() => {
    time.start();

    return () => time.stop();
  });
</script>

<wa-callout variant="neutral" size="s">
  <wa-icon slot="icon" name="circle-info"></wa-icon>
  <strong>Climbing has ended</strong><br />
  You can still register or correct your results for
  <span role="timer" aria-label="Time left to register results" aria-live="off">
    {timeRemaining}
  </span>.
</wa-callout>
