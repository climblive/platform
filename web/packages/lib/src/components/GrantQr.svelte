<script lang="ts">
  import BrandedQr from "./BrandedQr.svelte";
  import "@awesome.me/webawesome/dist/components/copy-button/copy-button.js";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";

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
  <wa-copy-button
    value={link}
    copy-label={path === "/recover"
      ? "Copy recovery link"
      : "Copy registration link"}
  >
    <wa-button type="button" size="s" appearance="plain">
      <wa-icon slot="start" name="copy"></wa-icon>Copy as link
    </wa-button>
  </wa-copy-button>
{/if}
