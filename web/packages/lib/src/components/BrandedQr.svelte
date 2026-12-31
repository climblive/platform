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

<span class="qr" style:max-width={`${size}px`}>
  <SvgQR
    data={value}
    data-qr-value={value}
    role="img"
    aria-label={label}
    width={size}
    margin={4}
    shape="circle"
    errorCorrectionLevel="Q"
    logo={printed ? logo : undefined}
    anchorOuterFill="#000000"
    moduleFill="#000000"
    anchorInnerFill="#ea384c"
    style="background: white; width: 100%; height: auto; display: block;"
  />
  {#if !printed}<img src={logo} alt="" />{/if}
</span>

<style>
  .qr {
    position: relative;
    display: block;
    width: 100%;
    margin-inline: auto;
  }
  img {
    position: absolute;
    width: 12%;
    height: 12%;
    padding: 1%;
    background: white;
    left: 50%;
    top: 50%;
    transform: translate(-50%, -50%);
  }
</style>
