<script lang="ts">
  import type { Snippet } from "svelte";

  interface Props {
    count: number | undefined;
    limit: number;
    label: string;
    children: Snippet;
  }

  const { count, limit, label, children }: Props = $props();
</script>

<div>
  {@render children()}
  {#if count !== undefined}
    <span
      role="status"
      class:near-limit={count > limit * 0.8}
      aria-label={`${label}: ${count.toLocaleString()} of ${limit.toLocaleString()}`}
      title={label}
    >
      {count.toLocaleString()} / {limit.toLocaleString()}
    </span>
  {/if}
</div>

<style>
  div {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-s);
  }

  span {
    color: var(--wa-color-text-quiet);
    font-size: var(--wa-font-size-s);
    white-space: nowrap;

    &.near-limit {
      color: var(--wa-color-danger-on-quiet);
    }
  }
</style>
