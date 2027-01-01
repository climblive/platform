<script lang="ts">
  import type { Ticket as TicketModel } from "@climblive/lib/models";
  import { onMount } from "svelte";
  import Ticket from "./Ticket.svelte";

  const {
    ticket,
    competitionName,
  }: { ticket: TicketModel; competitionName: string } = $props();
  let viewport: HTMLDivElement;
  let paper: HTMLDivElement;
  let scale = $state(1);
  let height = $state(0);
  onMount(() => {
    const observer = new ResizeObserver(() => {
      scale = Math.min(1, viewport.clientWidth / paper.offsetWidth);
      height = paper.offsetHeight * scale;
    });
    observer.observe(viewport);
    observer.observe(paper);
    return () => observer.disconnect();
  });
</script>

<div
  class="viewport"
  bind:this={viewport}
  style:height={height ? `${height}px` : undefined}
>
  <div
    class="paper wa-light"
    bind:this={paper}
    style:transform={`scale(${scale})`}
  >
    <Ticket
      {competitionName}
      registrationCode={ticket.registrationCode}
      ticketNumber={ticket.number}
      preview
    />
  </div>
</div>

<style>
  .viewport {
    display: flex;
    justify-content: center;
    align-items: flex-start;
    overflow: hidden;
  }
  .paper {
    width: max-content;
    flex-shrink: 0;
    transform-origin: top center;
    color-scheme: light;
    color: var(--wa-color-text-normal);
    background: var(--wa-color-surface-default);
  }
</style>
