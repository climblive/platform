<script lang="ts">
  import { RegistrationCode } from "@climblive/lib/components";
  import QrCode from "./QrCode.svelte";

  type Props = {
    competitionName: string;
    registrationCode: string;
    ticketNumber: number;
  };

  let { competitionName, registrationCode, ticketNumber }: Props = $props();
</script>

<section>
  <header>
    <h1>{competitionName}</h1>
    <span>Registration ticket</span>
  </header>
  <div class="details">
    <span class="label">Secret registration code</span>
    <strong class="code"><RegistrationCode code={registrationCode} /></strong>
    <p>
      Scan the QR code or enter your code at<br />
      <strong>{location.protocol}//{location.host}</strong>
    </p>
    <small>Keep this ticket secret. This code is yours alone.</small>
  </div>
  <aside>
    <QrCode {registrationCode} width={80}></QrCode>
    <span class="ticket-number">
      #{ticketNumber.toString().padStart(6, "0")}
    </span>
  </aside>
</section>

<style>
  section {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 32mm;
    width: 100%;
    margin-block-end: 3mm;
    border: 1px solid #222;
    border-radius: var(--wa-border-radius-m);
    overflow: hidden;
    background: white;
    color: #222;
    break-inside: avoid;
    print-color-adjust: exact;
    -webkit-print-color-adjust: exact;
  }

  header {
    grid-column: 1 / -1;
    display: grid;
    grid-template-columns: subgrid;
    align-items: center;
    background: var(--wa-color-brand-30);
    color: white;
    border-block-end: 1px solid #222;

    & h1 {
      margin: 0;
      padding: var(--wa-space-xs) var(--wa-space-m);
      font-size: var(--wa-font-size-s);
      font-weight: var(--wa-font-weight-bold);
      overflow-wrap: anywhere;
    }

    & span {
      padding: var(--wa-space-xs);
      font-family: var(--wa-font-family-code);
      font-size: var(--wa-font-size-2xs);
      text-align: center;
      text-transform: uppercase;
      letter-spacing: 0.08em;
    }
  }

  .details {
    padding: var(--wa-space-s) var(--wa-space-m);

    & .label {
      display: block;
      font-family: var(--wa-font-family-code);
      font-size: var(--wa-font-size-2xs);
      text-transform: uppercase;
      letter-spacing: 0.12em;
    }

    & .code {
      display: block;
      font-family: var(--wa-font-family-code);
      font-size: var(--wa-font-size-2xl);
      letter-spacing: 0.08em;
    }

    & p {
      margin: var(--wa-space-xs) 0;
      font-size: var(--wa-font-size-xs);
      overflow-wrap: anywhere;
    }

    & small {
      font-size: var(--wa-font-size-2xs);
    }
  }

  aside {
    display: flex;
    flex-direction: column;
    justify-content: center;
    align-items: center;
    gap: var(--wa-space-xs);
    padding: var(--wa-space-s);
    border-inline-start: 1px dashed #777;

    & .ticket-number {
      font-family: var(--wa-font-family-code);
      font-size: var(--wa-font-size-2xs);
      letter-spacing: 0.08em;
    }
  }
</style>
