<script lang="ts">
  import { holdShapes, type HoldShape } from "./holdShapes";

  interface Props {
    shape: HoldShape;
    primary: string | undefined;
    secondary?: string;
  }

  const { shape, primary, secondary }: Props = $props();
  const id = $props.id();
  const geometry = $derived(holdShapes[shape]);
</script>

<svg viewBox="0 0 100 100" aria-hidden="true" focusable="false">
  <defs>
    <linearGradient
      id="{id}-color"
      gradientUnits="userSpaceOnUse"
      x1="20"
      y1="20"
      x2="80"
      y2="80"
    >
      <stop
        offset="50%"
        stop-color={primary ?? "var(--wa-color-neutral-fill-normal)"}
      />
      <stop
        offset="50%"
        stop-color={secondary ??
          primary ??
          "var(--wa-color-neutral-fill-normal)"}
      />
    </linearGradient>
  </defs>
  <path
    d={geometry.outline}
    fill="url(#{id}-color)"
    fill-rule="evenodd"
    stroke="var(--wa-color-neutral-border-loud)"
    stroke-width="1.5"
    stroke-linejoin="round"
  />
  <path
    d={geometry.shadow}
    fill="black"
    fill-opacity="0.16"
    fill-rule="evenodd"
  />
  <path
    d={geometry.ridge}
    fill="none"
    stroke="white"
    stroke-opacity="0.35"
    stroke-width="2"
    stroke-linecap="round"
    stroke-linejoin="round"
  />
  {#each geometry.holes as hole (hole)}
    <circle
      cx={hole.x}
      cy={hole.y}
      r={hole.r}
      fill="#25252b"
      stroke="white"
      stroke-opacity="0.45"
      stroke-width="1.5"
    />
  {/each}
</svg>

<style>
  svg {
    display: block;
    height: var(--height, 100%);
    width: var(--width, 100%);
    flex-shrink: 0;
  }
</style>
