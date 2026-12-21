<script lang="ts">
  import "@awesome.me/webawesome/dist/components/progress-ring/progress-ring.js";
  import type { Snippet } from "svelte";

  interface Props {
    count: number | undefined;
    limit: number;
    label: string;
    size?: "s" | "m";
    children: Snippet;
  }

  const { count, limit, label, size = "m", children }: Props = $props();
</script>

<div class="actions" class:small={size === "s"}>
  {@render children()}
  {#if count !== undefined}
    <div
      class="usage"
      role="status"
      class:near-limit={count > limit * 0.8}
      aria-label={`${label}: ${count.toLocaleString()} of ${limit.toLocaleString()}`}
      title={label}
    >
      <wa-progress-ring
        value={Math.min(100, Math.max(0, (count / limit) * 100))}
        aria-hidden="true"
      ></wa-progress-ring>
      <span class="details">
        <span>{label}</span>
        <span class="count">
          <strong>{count.toLocaleString()}</strong> / {limit.toLocaleString()}
        </span>
      </span>
    </div>
  {/if}
</div>

<style>
  .actions {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-s);

    &.small {
      font-size: var(--wa-font-size-s);
    }
  }

  .usage {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    height: var(--wa-form-control-height);
    padding-inline: var(--wa-space-xs);
    background: var(--wa-color-surface-lowered);
    border: var(--wa-border-width-s) var(--wa-border-style)
      var(--wa-color-neutral-border-quiet);
    border-radius: var(--wa-form-control-border-radius);
    color: var(--wa-color-text-quiet);
    white-space: nowrap;

    &.near-limit {
      wa-progress-ring {
        --indicator-color: var(--wa-color-danger-fill-loud);
      }

      .count,
      strong {
        color: var(--wa-color-danger-on-quiet);
      }
    }
  }

  wa-progress-ring {
    --size: calc(var(--wa-form-control-height) - var(--wa-space-xs));
    --track-width: 3px;
    --indicator-color: var(--wa-color-neutral-fill-loud);
    flex-shrink: 0;
  }

  .details {
    display: flex;
    flex-direction: column;
    font-size: var(--wa-font-size-xs);
    line-height: var(--wa-line-height-condensed);
  }

  strong {
    color: var(--wa-color-text-normal);
    font-weight: var(--wa-font-weight-semibold);
  }
</style>
