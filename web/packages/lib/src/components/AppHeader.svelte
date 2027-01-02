<script lang="ts">
  import type { Snippet } from "svelte";
  import FullLogo from "./FullLogo.svelte";

  const { href = "/", children }: { href?: string; children?: Snippet } =
    $props();
</script>

<header>
  <div class="content">
    <a {href} aria-label="ClimbLive home"><FullLogo size="medium" /></a>
    {#if children}<nav aria-label="Account and app actions">
        {@render children()}
      </nav>{/if}
  </div>
</header>

<style>
  header {
    background: var(--wa-color-surface-lowered);
  }
  .content {
    box-sizing: border-box;
    max-width: 1024px;
    min-height: 3.5rem;
    margin-inline: auto;
    padding-inline: var(--wa-space-m);
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--wa-space-xs);
  }
  a {
    color: var(--wa-color-text-normal);
    flex-shrink: 0;
  }
  nav {
    display: flex;
    align-items: center;
    gap: var(--wa-space-2xs);
  }
  @media print {
    header {
      display: none;
    }
  }
</style>
