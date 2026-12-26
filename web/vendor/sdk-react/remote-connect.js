// SPDX-License-Identifier: MIT
import { createElement as h } from "react";

const defaults = Object.freeze({
  title: "Remote Connect", disabled: "Remote access disabled",
  starting: "Starting secure connection", offline: "Machine offline",
  connecting: "Connecting", verifying: "Verifying machine identity",
  approval: "Awaiting owner approval", connected: "Connected",
  reconnecting: "Reconnecting", revoked: "Device access revoked",
  unsupported: "This device is not supported", error: "Connection unavailable",
  unknown: "Connection status unknown", enable: "Enable remote access",
  disable: "Disable remote access", pair: "Pair a device",
  cancelPair: "Cancel pairing", retry: "Retry connection",
  disconnect: "Disconnect", devices: "Authorized devices",
  empty: "No authorized devices", revoke: "Revoke access",
  active: "Authorized", removed: "Revoked", pairing: "Device pairing",
  compare: "Compare this verification code on both devices before approving.",
  approve: "Approve device", reject: "Reject device", role: "Requested access",
  waiting: "Waiting for confirmation", expires: "Expires at", unknownDevice: "Unknown device",
  machines: "Authorized machines", noMachines: "No authorized machines", machineUnavailable: "Machine list unavailable",
  onlinePresence: "Available for discovery", offlinePresence: "Offline", unknownPresence: "Presence unknown",
  selectMachine: "Select", selectedMachine: "Selected",
  reconnectMessage: "Connection interrupted. Checking whether it can be restored.", retryMessage: "Connection unavailable. Retry when ready.",
});
const states = {
  DISABLED: "disabled", STARTING: "starting", OFFLINE: "offline",
  CONNECTING: "connecting", VERIFYING: "verifying", AWAITING_APPROVAL: "approval",
  CONNECTED: "connected", RECONNECTING: "reconnecting", REVOKED: "revoked",
  UNSUPPORTED: "unsupported", ERROR: "error",
};
const stateActions = {
  DISABLED: [["ENABLE", "enable"]],
  STARTING: [["DISABLE", "disable"]],
  OFFLINE: [["RETRY", "retry"], ["DISABLE", "disable"]],
  CONNECTING: [["DISCONNECT", "disconnect"]],
  VERIFYING: [["DISCONNECT", "disconnect"]],
  AWAITING_APPROVAL: [["CANCEL_PAIRING", "cancelPair"]],
  CONNECTED: [["PAIR", "pair"], ["DISCONNECT", "disconnect"], ["DISABLE", "disable"]],
  RECONNECTING: [["DISCONNECT", "disconnect"]],
  REVOKED: [["PAIR", "pair"]],
  UNSUPPORTED: [],
  ERROR: [["RETRY", "retry"], ["DISABLE", "disable"]],
};
const opaqueID = (value) => typeof value === "string" && /^[A-Za-z0-9_-]{1,128}$/.test(value);
const allowed = (list, action) => Array.isArray(list) && list.includes(action);

function intentButton({ kind, label, intent, enabled, onAction, accessibleLabel }) {
  const blocked = !enabled || typeof onAction !== "function";
  return h("button", {
    key: kind, type: "button", disabled: blocked, "aria-label": accessibleLabel,
    onClick: () => { if (!blocked) onAction(intent); },
  }, label);
}

// Read models are supplied by the host, never inferred from a tunnel URL or
// network availability. Action callbacks are intents, not permission grants.
export function RemoteConnectionStatus({ state, labels, pending = false, onAction }) {
  const l = { ...defaults, ...labels };
  const status = state?.status;
  const known = Object.hasOwn(states, status);
  const actions = known ? stateActions[status] : [];
  return h("section", { className: "iapro-remote-status", "aria-label": l.title, "aria-busy": pending },
    h("h2", null, l.title),
    h("p", { role: "status", "aria-live": "polite", "data-status": known ? status : "UNKNOWN" }, l[known ? states[status] : "unknown"]),
    h("div", { className: "iapro-remote-actions" }, actions.filter(([kind]) => allowed(state?.allowed_actions, kind)).map(([kind, label]) =>
      intentButton({ kind, label: l[label], intent: { kind }, enabled: !pending, onAction }))),
  );
}

// No QR payload, token, private key or endpoint is accepted by these DTOs.
// The host renders an audited QR surface in pairingContent and supplies only
// a human-comparison code and a sanitized label in a pending approval.
export function RemotePairingPanel({ pairing, pairingContent, labels, pending = false, onAction }) {
  const l = { ...defaults, ...labels };
  const valid = opaqueID(pairing?.id) && ["OFFER", "APPROVAL"].includes(pairing?.phase);
  const compare = valid && typeof pairing.verification_code === "string" && /^[0-9]{6,8}$/.test(pairing.verification_code);
  const approval = valid && pairing.phase === "APPROVAL" && compare && typeof pairing.requested_scope === "string" && pairing.requested_scope.length > 0;
  const button = (kind, label, permitted = true) => allowed(pairing?.allowed_actions, kind) && permitted
    ? intentButton({ kind, label, intent: { kind, pairing_id: pairing.id }, enabled: !pending, onAction }) : null;
  return h("section", { className: "iapro-remote-pairing", "aria-label": l.pairing, "aria-busy": pending },
    h("h2", null, l.pairing),
    !valid ? h("p", { role: "status" }, l.waiting) : null,
    valid && pairing.phase === "OFFER" ? pairingContent ?? null : null,
    approval ? h("p", null, pairing.device_label || l.unknownDevice, " · ", l.role, ": ", pairing.requested_scope) : null,
    compare ? h("p", null, l.compare, " ", h("strong", { className: "iapro-remote-verification-code" }, pairing.verification_code)) : null,
    valid && typeof pairing.expires_label === "string" ? h("p", null, l.expires, " ", pairing.expires_label) : null,
    valid ? h("div", { className: "iapro-remote-actions" },
      button("APPROVE_PAIRING", l.approve, approval),
      button("REJECT_PAIRING", l.reject, pairing.phase === "APPROVAL"),
      button("CANCEL_PAIRING", l.cancelPair),
    ) : null,
  );
}

// Revocation is an intent only. The host must confirm and atomically enforce
// revocation of all live sessions and discovery grants. A revoked row cannot
// emit a second revocation request or grant access.
export function RemoteDeviceList({ devices = [], labels, pending = false, available = true, onAction }) {
  const l = { ...defaults, ...labels };
  const rows = devices.filter(device => opaqueID(device?.id) && ["ACTIVE", "REVOKED"].includes(device.state));
  return h("section", { className: "iapro-remote-devices", "aria-label": l.devices, "aria-busy": pending },
    h("h2", null, l.devices),
    !available ? h("p", { role: "status" }, l.error) : rows.length === 0 ? h("p", null, l.empty) :
      h("ul", null, rows.map(device =>
        h("li", { key: device.id, className: "iapro-remote-device" },
          h("h3", null, device.label || l.unknownDevice),
          h("p", null, device.state === "ACTIVE" ? l.active : l.removed, device.scope_label ? " · " + device.scope_label : ""),
          device.state === "ACTIVE" && allowed(device.allowed_actions, "REVOKE_DEVICE")
            ? intentButton({ kind: "REVOKE_DEVICE", label: l.revoke,
                intent: { kind: "REVOKE_DEVICE", device_id: device.id }, enabled: !pending, onAction }) : null,
        ))),
  );
}

// A presence observation is not authenticated connectivity. Selecting a
// machine is only an intent; never navigate to or open an endpoint here.
export function RemoteMachinePicker({ machines = [], selectedMachineId, available = false, labels, pending = false, onAction }) {
  const l = { ...defaults, ...labels };
  const rows = machines.filter(machine => opaqueID(machine?.id) && ["ONLINE", "OFFLINE", "UNKNOWN"].includes(machine.presence));
  const unique = new Set(rows.map(machine => machine.id)).size === rows.length;
  const presence = { ONLINE: l.onlinePresence, OFFLINE: l.offlinePresence, UNKNOWN: l.unknownPresence };
  return h("section", { className: "iapro-remote-machines", "aria-label": l.machines, "aria-busy": pending },
    h("h2", null, l.machines),
    !available || !unique ? h("p", { role: "status" }, l.machineUnavailable) : rows.length === 0 ? h("p", null, l.noMachines) :
      h("ul", null, rows.map(machine => {
        const selected = machine.id === selectedMachineId;
        return h("li", { key: machine.id, className: "iapro-remote-machine", "data-selected": selected ? "true" : "false" },
          h("h3", null, machine.label || l.unknownDevice),
          h("p", null, presence[machine.presence]),
          selected ? h("span", null, l.selectedMachine) : allowed(machine.allowed_actions, "SELECT_MACHINE") ?
            intentButton({ kind: "SELECT_MACHINE", label: l.selectMachine,
              intent: { kind: "SELECT_MACHINE", machine_id: machine.id }, enabled: !pending, onAction,
              accessibleLabel: l.selectMachine + " — " + (machine.label || l.unknownDevice) }) : null);
      })),
  );
}

// The adapter owns reconnect policy and backoff. The banner displays observed
// state and offers only an explicit authorized retry; it starts no timers.
export function RemoteReconnectBanner({ state, labels, pending = false, onAction }) {
  const l = { ...defaults, ...labels };
  if (!["RECONNECTING", "OFFLINE", "ERROR"].includes(state?.status)) return null;
  const reconnecting = state.status === "RECONNECTING";
  return h("section", { className: "iapro-remote-reconnect", "aria-label": l.reconnecting, "aria-busy": pending },
    h("p", { role: "status" }, reconnecting ? l.reconnectMessage : l.retryMessage),
    reconnecting ? (allowed(state.allowed_actions, "DISCONNECT") ?
      intentButton({ kind: "DISCONNECT", label: l.disconnect, intent: { kind: "DISCONNECT" }, enabled: !pending, onAction }) : null) :
      (allowed(state.allowed_actions, "RETRY") ?
        intentButton({ kind: "RETRY", label: l.retry, intent: { kind: "RETRY" }, enabled: !pending, onAction }) : null),
  );
}
