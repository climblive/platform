<script lang="ts">
  import SvgQR from "@svelte-put/qr/svg/QR.svelte";
  import logo from "../assets/logo.svg";

  const {
    value,
    label,
    size = 384,
  }: { value: string; label: string; size?: number } = $props();
</script>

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
  style="background: white; max-width: 100%; height: auto; display: block; margin-inline: auto;"
/>
