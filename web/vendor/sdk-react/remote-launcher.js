// SPDX-License-Identifier: MIT
import { createElement as h } from "react";
import { useRemoteConnect } from "./remote-connect-context.js";
import { RemoteConnectionStatus, RemotePairingPanel, RemoteDeviceList, RemoteMachinePicker, RemoteReconnectBanner } from "./remote-connect.js";

// Shared launcher presentation, not a session authority or network client.
// Product supplies branding, approved pairing content and an existing
// RemoteConnectProvider. No network, key creation or enrollment on render.
export function RemoteConnectLauncher({
  productName, labels, pairingOffer, showDevices = false,
  refreshLabel = "Refresh connection status",
  refreshError = "Connection status could not be verified. Refresh to try again.",
}) {
  const { snapshot, refresh, dispatch } = useRemoteConnect();
  const { state, pending, failed, machines, machines_available, selected_machine_id, pairing, devices, available } = snapshot;
  const actions = { labels, pending, onAction: dispatch };
  // A QR/offer slot belongs to a particular pairing ID. Never render old
  // bootstrap material for a replacement or completed pairing.
  const offer = pairing?.phase === "OFFER" && pairingOffer?.pairingId === pairing.id
    ? pairingOffer.content : null;
  return h("main", { className: "iapro-remote-launcher", "aria-busy": pending },
    h("header", { className: "iapro-remote-launcher-header" },
      h("h1", null, productName),
      h("button", { type: "button", disabled: pending, onClick: () => { if (!pending) void refresh(); } }, refreshLabel)),
    failed ? h("p", { role: "alert" }, refreshError) : null,
    h(RemoteConnectionStatus, { ...actions, state }),
    // Reconnect copy without duplicate action buttons: status owns actions.
    state ? h(RemoteReconnectBanner, { labels, pending, state: { ...state, allowed_actions: [] } }) : null,
    h(RemoteMachinePicker, { ...actions, machines, selectedMachineId: selected_machine_id, available: machines_available }),
    pairing ? h(RemotePairingPanel, { ...actions, pairing, pairingContent: offer }) : null,
    showDevices ? h(RemoteDeviceList, { ...actions, devices, available }) : null);
}
