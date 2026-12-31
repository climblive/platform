<script lang="ts">
  import BrandedQr from "./BrandedQr.svelte";

  const {
    token,
    path,
    label,
    showLink = true,
  }: {
    token: string;
    path: "/recover" | "/register";
    label: string;
    showLink?: boolean;
  } = $props();
  const link = $derived(
    `${location.origin}${path}#grant=${encodeURIComponent(token)}`,
  );
</script>

<BrandedQr value={link} {label} />
{#if showLink}
  <p>
    <a href={link} target="_blank" rel="noreferrer">
      {path === "/recover" ? "Open recovery link" : "Open registration link"}
    </a>
  </p>
{/if}
