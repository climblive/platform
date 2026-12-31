<script lang="ts">
  import type { SignedToken } from "../models";
  import GrantQr from "./GrantQr.svelte";

  const { grant, showLink = true }: { grant: SignedToken; showLink?: boolean } =
    $props();
</script>

<GrantQr
  token={grant.token}
  path="/register"
  label="Dynamic registration QR code"
  {showLink}
/>
