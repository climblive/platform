<script lang="ts">
  import { RegistrationCode } from "@climblive/lib/components";
  import QrCode from "./QrCode.svelte";

  type Props = {
    competitionName: string;
    registrationCode: string;
    ticketNumber: number;
    preview?: boolean;
  };

  let {
    competitionName,
    registrationCode,
    ticketNumber,
    preview = false,
  }: Props = $props();
</script>

<section class:preview>
  <h1>{competitionName}</h1>
  <span class="link">
    Register at {location.protocol}//{location.host}
    using your registration code:
  </span>
  <span class="code"><RegistrationCode code={registrationCode} /></span>
  <QrCode {registrationCode} width={128}></QrCode>
  <span class="scan-hint">
    <span>Scan me!</span>
    <svg viewBox="0 0 42 32" aria-hidden="true">
      <path
        d="M2 25Q9 5 36 8m-7-6 7 6-7 6"
        fill="none"
        stroke="currentColor"
        stroke-width="2"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
    </svg>
  </span>
  <span class="ticket-number">#{ticketNumber.toString().padStart(6, "0")}</span>
</section>

<style>
  @font-face {
    font-family: "Caveat";
    font-style: normal;
    font-weight: 600;
    font-display: swap;
    src: url("../assets/caveat-scan-me.ttf") format("truetype");
  }
  section {
    width: 18cm;
    border: var(--wa-border-width-s) var(--wa-border-style)
      var(--wa-color-brand-border-normal);
    border-radius: var(--wa-border-radius-s);
    background: var(--wa-color-surface-default);
    margin-block: var(--wa-space-m);
    padding: var(--wa-space-s);
    display: grid;
    grid-template-columns: minmax(0, 1fr) max-content 8rem max-content;
    grid-template-rows: max-content max-content 1fr;
    align-items: center;
    column-gap: var(--wa-space-xs);
    row-gap: var(--wa-space-2xs);
    break-inside: avoid;

    & h1 {
      grid-area: 1 / 1 / 2 / 3;
      font-size: var(--wa-font-size-l);
      margin: 0;
    }

    & .link {
      grid-area: 2 / 1 / 3 / 3;
      font-size: var(--wa-font-size-s);
    }

    & .code {
      grid-area: 3 / 1;
      align-self: start;
      font-size: var(--wa-font-size-xl);
      font-weight: var(--wa-font-weight-bold);
      font-family: monospace;
      letter-spacing: 0.2rem;
    }

    & .ticket-number {
      grid-area: 1 / 4 / 4 / 5;
      writing-mode: vertical-rl;
      font-size: var(--wa-font-size-xs);
      color: var(--wa-color-text-quiet);
      font-family: monospace;
      flex-shrink: 0;
    }

    & > :global(.qr) {
      grid-area: 1 / 3 / 4 / 4;
    }
  }

  section.preview {
    margin: 0;
  }
  .scan-hint {
    grid-area: 3 / 2;
    align-self: start;
    display: flex;
    align-items: center;
    gap: var(--wa-space-2xs);
    font-family: "Caveat", cursive;
    font-weight: 600;
    font-size: var(--wa-font-size-xl);
    white-space: nowrap;
  }
  .scan-hint svg {
    width: 2.625rem;
    height: 2rem;
  }
</style>
