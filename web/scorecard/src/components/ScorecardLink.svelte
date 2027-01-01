<script lang="ts">
  import { ScorecardLink } from "@climblive/lib/components";
  import type { Competitor } from "@climblive/lib/models";
  const {
    competitor,
    basic = false,
  }: { competitor: Competitor; basic?: boolean } = $props();
</script>

<ScorecardLink {competitor} {basic} />
