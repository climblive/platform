<script lang="ts" module>
  const nanosecondsInDay = 24 * 60 * 60 * 1_000_000_000;

  export const defaultNameRetentionTime = 30 * nanosecondsInDay;

  const retentionOptions = [
    { label: "14 days", value: 14 * nanosecondsInDay },
    { label: "30 days", value: defaultNameRetentionTime },
    { label: "90 days", value: 90 * nanosecondsInDay },
  ];
</script>

<script lang="ts">
  import "@awesome.me/webawesome/dist/components/radio-group/radio-group.js";
  import "@awesome.me/webawesome/dist/components/radio/radio.js";
  import { name, value } from "@climblive/lib/forms";

  interface Props {
    nameRetentionTime?: number;
    disabled?: boolean;
  }

  let {
    nameRetentionTime = defaultNameRetentionTime,
    disabled = false,
  }: Props = $props();
</script>

<wa-radio-group
  size="s"
  {@attach name("nameRetentionTime")}
  {@attach value(nameRetentionTime)}
  orientation="horizontal"
  label="Retention time"
  hint="How long competitor names are retained after the competition ends before results are anonymized."
  {disabled}
  required
>
  {#each retentionOptions as option (option.value)}
    <wa-radio value={String(option.value)}>{option.label}</wa-radio>
  {/each}

  {#if !retentionOptions.some(({ value }) => value === nameRetentionTime)}
    <wa-radio value={String(nameRetentionTime)}>
      {Math.floor(nameRetentionTime / nanosecondsInDay)} days
    </wa-radio>
  {/if}
</wa-radio-group>
