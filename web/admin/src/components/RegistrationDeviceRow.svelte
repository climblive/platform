<script lang="ts">
  import "@awesome.me/webawesome/dist/components/input/input.js";
  import "@awesome.me/webawesome/dist/components/callout/callout.js";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import "@awesome.me/webawesome/dist/components/dropdown/dropdown.js";
  import "@awesome.me/webawesome/dist/components/dropdown-item/dropdown-item.js";
  import type WaDropdownItem from "@awesome.me/webawesome/dist/components/dropdown-item/dropdown-item.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import { serialize, type WaSelectEvent } from "@awesome.me/webawesome";
  import type { RegistrationDevice } from "@climblive/lib/models";
  import { deviceActions } from "@climblive/lib/queries";
  import { useQueryClient } from "@tanstack/svelte-query";

  const { device }: { device: RegistrationDevice } = $props();
  const formId = $props.id();
  const actions = deviceActions(useQueryClient());
  let error = $state("");
  let pending = $state(false);
  let dialog = $state<"rename" | "revoke">();
  const rename = async (event: SubmitEvent) => {
    event.preventDefault();
    const name = String(
      serialize(event.currentTarget as HTMLFormElement).name ?? "",
    );
    pending = true;
    error = "";
    try {
      await actions.rename(device.competitionId, device.identityId, name);
      dialog = undefined;
    } catch {
      error = "Could not rename this kiosk.";
    } finally {
      pending = false;
    }
  };
  const revoke = async () => {
    pending = true;
    error = "";
    try {
      await actions.revoke(device.competitionId, device.identityId);
      dialog = undefined;
    } catch {
      error = "Could not revoke this kiosk.";
    } finally {
      pending = false;
    }
  };
</script>

<wa-dropdown
  onwa-select={(event: WaSelectEvent) => {
    const value = (event.detail.item as WaDropdownItem).value;
    if (value === "rename" || value === "revoke") {
      error = "";
      dialog = value;
    }
  }}
>
  <wa-button slot="trigger" size="s" appearance="plain" disabled={pending}>
    <wa-icon name="ellipsis-vertical" label={`Actions for ${device.name}`}
    ></wa-icon>
  </wa-button>
  <wa-dropdown-item value="rename">
    <wa-icon slot="icon" name="pen"></wa-icon>Rename
  </wa-dropdown-item>
  <wa-dropdown-item
    value="revoke"
    variant="danger"
    disabled={!!device.revokedAt}
  >
    <wa-icon slot="icon" name="ban"></wa-icon>Revoke
  </wa-dropdown-item>
</wa-dropdown>
<wa-dialog
  label="Rename kiosk"
  open={dialog === "rename"}
  onwa-after-hide={() => (dialog = undefined)}
>
  <form id={formId} onsubmit={rename}>
    <wa-input
      name="name"
      label="Device name"
      value={device.name}
      maxlength="64"
      required
    ></wa-input>
    {#if error}<wa-callout variant="warning" role="alert">
        {error}
      </wa-callout>{/if}
  </form>
  <wa-button
    slot="footer"
    appearance="plain"
    onclick={() => (dialog = undefined)}
  >
    Cancel
  </wa-button>
  <wa-button
    slot="footer"
    type="submit"
    form={formId}
    variant="brand"
    loading={pending}
  >
    Save
  </wa-button>
</wa-dialog>
<wa-dialog
  label="Revoke kiosk"
  open={dialog === "revoke"}
  onwa-after-hide={() => (dialog = undefined)}
>
  Revoke <strong>{device.name}</strong>? This kiosk will no longer be able to
  register competitors.
  {#if error}<wa-callout variant="warning" role="alert">
      {error}
    </wa-callout>{/if}
  <wa-button
    slot="footer"
    appearance="plain"
    onclick={() => (dialog = undefined)}
  >
    Cancel
  </wa-button>
  <wa-button slot="footer" variant="danger" loading={pending} onclick={revoke}>
    Revoke
  </wa-button>
</wa-dialog>

<style>
  wa-dialog {
    white-space: normal;
  }
  form {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-m);
  }
</style>
