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
  const maskId = $props.id();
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
    anchorOuterFill="#000000"
    moduleFill="#000000"
    anchorInnerFill="#ea384c"
    style="background: white; width: 100%; height: auto; display: block;"
  >
    {#snippet svg({ attributes, innerHTML })}
      <svg
        {...attributes}
        data-qr-value={value}
        role="img"
        aria-label={label}
        width={size}
        style="background: white; width: 100%; height: auto; display: block;"
      >
        <defs>
          <mask id={maskId}>
            <rect width="100%" height="100%" fill="white" /><rect
              x="43%"
              y="43%"
              width="14%"
              height="14%"
              fill="black"
            />
          </mask>
        </defs>
        <g mask={`url(#${maskId})`}>{@html innerHTML}</g>
        <image
          class="logo"
          href={logo}
          x="44%"
          y="44%"
          width="12%"
          height="12%"
        />
      </svg>
    {/snippet}
  </SvgQR>
</span>

<style>
  .qr {
    display: block;
    width: var(--qr-width, 100%);
    margin-inline: auto;
  }
</style>
