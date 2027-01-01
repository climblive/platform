<script lang="ts">
  import SvgQR from "@svelte-put/qr/svg/QR.svelte";
  import logo from "../assets/logo.svg";

  const {
    value,
    label,
    size = 384,
    printed = false,
  }: {
    value: string;
    label: string;
    size?: number;
    printed?: boolean;
  } = $props();
</script>

<span class="qr" class:printed style:max-width={`${size}px`}>
  <SvgQR
    data={value}
    data-qr-value={value}
    role="img"
    aria-label={label}
    width={size}
    margin={4}
    shape="circle"
    errorCorrectionLevel="Q"
    {logo}
    anchorOuterFill="#000000"
    moduleFill="#000000"
    anchorInnerFill="#ea384c"
    style="background: white; width: 100%; height: auto; display: block;"
  />
</span>

<style>
  .qr {
    display: block;
    width: 100%;
    margin-inline: auto;
  }
  .qr:not(.printed) :global(image.logo) {
    transform-box: fill-box;
    transform-origin: center;
    transform: scale(0.5);
  }
</style>
