<script lang="ts">
  import ClimbingHold from "./ClimbingHold.svelte";
  import type { HoldShape } from "./holdShapes";

  interface Props {
    primary: string | undefined;
    secondary?: string | undefined;
    outlined?: boolean;
    shape?: HoldShape;
  }

  let { primary, secondary, outlined = false, shape }: Props = $props();
</script>

{#if shape}
  <ClimbingHold {shape} {primary} {secondary} />
{:else}
  <div class="indicator" class:outlined>
    <div class="fill" class:checkerboard={primary === undefined}>
      {#if primary || secondary}
        <svg viewBox="0 0 100 100">
          {#if primary}
            <circle cx="50" cy="50" r="50" fill={primary} />
          {/if}
          {#if secondary}
            <path d="M0,50 a1,1 0 0,0 100,0" fill={secondary} />
          {/if}
        </svg>
      {/if}
    </div>
  </div>
{/if}

<style>
  .indicator {
    height: var(--height, 100%);
    width: var(--width, 100%);
    border-radius: var(--wa-border-radius-pill);
    overflow: hidden;
    position: relative;
  }

  .indicator::after {
    content: "";
    position: absolute;
    inset: 0;
    border-radius: var(--wa-border-radius-pill);
    outline: var(--wa-form-control-border-width)
      var(--wa-form-control-border-style) var(--wa-form-control-border-color);
    outline-offset: calc(-1 * var(--wa-form-control-border-width));
    pointer-events: none;
  }

  .fill {
    height: 100%;
    width: 100%;
  }

  .outlined svg {
    padding: calc(2 * var(--wa-form-control-border-width));
  }

  .checkerboard {
    background-image:
      linear-gradient(
        45deg,
        var(--wa-color-neutral-fill-normal) 25%,
        transparent 25%
      ),
      linear-gradient(
        45deg,
        transparent 75%,
        var(--wa-color-neutral-fill-normal) 75%
      ),
      linear-gradient(
        45deg,
        transparent 75%,
        var(--wa-color-neutral-fill-normal) 75%
      ),
      linear-gradient(
        45deg,
        var(--wa-color-neutral-fill-normal) 25%,
        transparent 25%
      );
    background-size: 8px 8px;
    background-position:
      0 0,
      0 0,
      -4px -4px,
      4px 4px;
  }

  svg {
    display: block;
    height: 100%;
    width: 100%;
    transform: rotate(-45deg);
  }
</style>
