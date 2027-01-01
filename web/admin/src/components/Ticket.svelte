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
      using your secret registration code:
    </span>
    <span class="code"><RegistrationCode code={registrationCode} /></span>
  </div>
  <QrCode {registrationCode} width={80}></QrCode>
  <span class="scan-hint">
    <span>...or scan me!</span>
    <svg viewBox="0 0 28 32" aria-hidden="true">
      <path
        d="M22 2v12q0 12-17 12m6-6-6 6 6 5"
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
  section {
    width: 18cm;
    border: var(--wa-border-width-s) var(--wa-border-style)
      var(--wa-color-brand-border-normal);
    border-radius: var(--wa-border-radius-s);
    margin-block: var(--wa-space-m);
    padding: var(--wa-space-s);
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: var(--wa-space-m);

    & .left {
      flex-grow: 1;
      display: flex;
      flex-direction: column;
      gap: var(--wa-space-xs);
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

    :global(& > svg) {
      flex-shrink: 0;
    }
  }

  section:nth-of-type(7n) {
    break-after: page;
  }
  section.preview {
    margin: 0;
  }
  .scan-hint {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--wa-space-2xs);
    font-size: var(--wa-font-size-xs);
    flex-shrink: 0;
  }
  .scan-hint span {
    writing-mode: vertical-rl;
  }
  .scan-hint svg {
    width: 1.5rem;
    height: 2rem;
  }
</style>
