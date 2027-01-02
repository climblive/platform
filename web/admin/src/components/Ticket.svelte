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
  <div class="left">
    <h1>{competitionName}</h1>
    <span class="link">
      Register at {location.protocol}//{location.host}
      using your registration code:
    </span>
    <div class="bottom">
      <span class="code"><RegistrationCode code={registrationCode} /></span>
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
    </div>
  </div>
  <QrCode {registrationCode} width={80}></QrCode>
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
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: var(--wa-space-m);
    break-inside: avoid;

    & .left {
      flex-grow: 1;
      display: flex;
      flex-direction: column;
      gap: var(--wa-space-xs);
    }
    & .bottom {
      display: flex;
      justify-content: space-between;
      align-items: center;
      gap: var(--wa-space-xs);
      margin-block-start: auto;
    }
    & h1 {
      font-size: var(--wa-font-size-l);
      margin: 0;
    }

    & .link {
      font-size: var(--wa-font-size-s);
    }

    & .code {
      font-size: var(--wa-font-size-xl);
      font-weight: var(--wa-font-weight-bold);
      font-family: monospace;
      letter-spacing: 0.2rem;
    }

    & .ticket-number {
      writing-mode: vertical-rl;
      font-size: var(--wa-font-size-xs);
      color: var(--wa-color-text-quiet);
      font-family: monospace;
      flex-shrink: 0;
    }

    & > :global(.qr) {
      flex-shrink: 0;
    }
  }

  section.preview {
    margin: 0;
  }
  .scan-hint {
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
