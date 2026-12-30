<script lang="ts">
  import { BrandedQr } from "@climblive/lib/components";

  const {
    registrationCode,
    width,
  }: { registrationCode: string; width: number } = $props();
</script>

<BrandedQr
  value={`${location.origin}/${registrationCode}`}
  size={width}
  label="Ticket registration QR code"
/>
