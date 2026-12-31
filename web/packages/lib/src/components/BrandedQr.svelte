<script lang="ts">
  import SvgQR from "@svelte-put/qr/svg/QR.svelte";
  import logo from "../assets/logo.svg";

  const {
    value,
    label,
    size = 384,
  }: { value: string; label: string; size?: number } = $props();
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
    anchorOuterFill="#000000"
    moduleFill="#000000"
    anchorInnerFill="#ea384c"
    style="background: white; width: 100%; height: auto; display: block;"
  />
  <img src={logo} alt="" />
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
    width: 6%;
    height: 6%;
    padding: 1%;
    background: white;
    left: 50%;
    top: 50%;
    transform: translate(-50%, -50%);
  }
</style>
