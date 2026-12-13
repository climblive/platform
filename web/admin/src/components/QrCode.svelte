<script lang="ts">
  import logoUrl from "@/assets/logo.svg";
  import SvgQR from "@svelte-put/qr/svg/QR.svelte";

  type Props = {
    width: number;
    fill?: string;
  } & (
    | { registrationCode: string; url?: never }
    | { url: string; registrationCode?: never }
  );

  const { registrationCode, url, width, fill = "black" }: Props = $props();
</script>

<SvgQR
  data={url ?? `${location.origin}/${registrationCode}`}
  {width}
  margin={0}
  shape="circle"
  errorCorrectionLevel="Q"
  logo={logoUrl}
  anchorOuterFill={fill}
  moduleFill={fill}
  anchorInnerFill="#ea384c"
/>
