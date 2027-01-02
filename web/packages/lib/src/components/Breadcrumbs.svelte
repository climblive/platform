<script lang="ts">
  import "@awesome.me/webawesome/dist/components/breadcrumb/breadcrumb.js";
  import "@awesome.me/webawesome/dist/components/breadcrumb-item/breadcrumb-item.js";

  const {
    items,
    inset = false,
  }: {
    items: { label: string; href?: string; onclick?: () => void }[];
    inset?: boolean;
  } = $props();
</script>

<wa-breadcrumb label="Breadcrumbs" class:inset>
  {#each items as item, index (index)}
    <wa-breadcrumb-item
      href={item.href}
      onclick={item.onclick
        ? (event: Event) => {
            event.preventDefault();
            item.onclick?.();
          }
        : undefined}
    >
      {item.label}
    </wa-breadcrumb-item>
  {/each}
</wa-breadcrumb>

<style>
  wa-breadcrumb {
    display: block;
  }
  .inset {
    margin: var(--wa-space-m);
  }
</style>
