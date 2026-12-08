import test from "node:test";
import assert from "node:assert/strict";
import { createElement as h } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { RemoteConnectionStatus, RemotePairingPanel, RemoteDeviceList, RemoteMachinePicker, RemoteReconnectBanner } from "./index.js";

function elements(node, type) {
  if (node == null || typeof node !== "object") return [];
  if (Array.isArray(node)) return node.flatMap(n => elements(n, type));
  return [...(node.type === type ? [node] : []), ...elements(node.props?.children, type)];
}
const click = node => node.props.onClick();

test("only host-authorized state-compatible intents are emitted", () => {
  const actions = [];
  const props = { state: { status: "OFFLINE", allowed_actions: ["RETRY", "ENABLE", "PAIR"] },
    onAction: a => actions.push(a) };
  const html = renderToStaticMarkup(h(RemoteConnectionStatus, props));
  assert.match(html, /Machine offline/);
  assert.doesNotMatch(html, /Enable remote access|Pair a device/);
  assert.equal(actions.length, 0);
  const buttons = elements(RemoteConnectionStatus(props), "button");
  assert.equal(buttons.length, 1);
  click(buttons[0]);
  assert.deepEqual(actions, [{ kind: "RETRY" }]);
  click(elements(RemoteConnectionStatus({ ...props, pending: true }), "button")[0]);
  assert.equal(actions.length, 1);
  assert.match(renderToStaticMarkup(h(RemoteConnectionStatus, { state: { status: "toString" } })), /Connection status unknown/);
});

test("pairing approval requires a valid comparison code and explicit permission", () => {
  const actions = [];
  const pairing = { id: "fixture", phase: "APPROVAL", verification_code: "123456",
    requested_scope: "Viewer", device_label: "<phone>", allowed_actions: ["APPROVE_PAIRING", "REJECT_PAIRING"] };
  const props = { pairing, onAction: a => actions.push(a) };
  const html = renderToStaticMarkup(h(RemotePairingPanel, props));
  assert.match(html, /123456/);
  assert.match(html, /&lt;phone&gt;/);
  assert.match(html, /Viewer/);
  assert.equal(actions.length, 0);
  assert.doesNotMatch(renderToStaticMarkup(h(RemotePairingPanel, { ...props, pairing: { ...pairing, verification_code: "invalid" } })), /Approve device/);
  assert.doesNotMatch(renderToStaticMarkup(h(RemotePairingPanel, { ...props, pairing: { ...pairing, allowed_actions: [] } })), /Approve device/);
  click(elements(RemotePairingPanel(props), "button")[0]);
  assert.deepEqual(actions, [{ kind: "APPROVE_PAIRING", pairing_id: "fixture" }]);
  const offer = renderToStaticMarkup(h(RemotePairingPanel, { pairing: { ...pairing, phase: "OFFER" },
    pairingContent: h("span", null, "QR slot") }));
  assert.match(offer, /QR slot/);
  assert.doesNotMatch(offer, /Approve device/);
});

test("revoked devices and unavailable lists cannot emit actions", () => {
  const actions = [];
  const props = { devices: [
    { id: "one", label: "Phone", state: "ACTIVE", allowed_actions: ["REVOKE_DEVICE"] },
    { id: "two", label: "Old phone", state: "REVOKED", allowed_actions: ["REVOKE_DEVICE"] },
  ], onAction: a => actions.push(a) };
  const buttons = elements(RemoteDeviceList(props), "button");
  assert.equal(buttons.length, 1);
  click(buttons[0]);
  assert.deepEqual(actions, [{ kind: "REVOKE_DEVICE", device_id: "one" }]);
  assert.equal(elements(RemoteDeviceList({ ...props, available: false }), "button").length, 0);
  assert.match(renderToStaticMarkup(h(RemoteDeviceList, props)), /Revoked/);
});

test("machine presence is distinct from authentication; selecting emits an intent", () => {
  const actions = [];
  const props = { available: true, selectedMachineId: "first", machines: [
    { id: "first", label: "PC", presence: "ONLINE", allowed_actions: ["SELECT_MACHINE"] },
    { id: "second", label: "Laptop", presence: "OFFLINE", allowed_actions: ["SELECT_MACHINE"] },
    { id: "third", label: "Other", presence: "UNKNOWN", allowed_actions: [] },
  ], onAction: a => actions.push(a) };
  const html = renderToStaticMarkup(h(RemoteMachinePicker, props));
  assert.match(html, /Available for discovery/);
  assert.match(html, /Selected/);
  assert.doesNotMatch(html, />Connected</);
  const buttons = elements(RemoteMachinePicker(props), "button");
  assert.equal(buttons.length, 1);
  click(buttons[0]);
  assert.deepEqual(actions, [{ kind: "SELECT_MACHINE", machine_id: "second" }]);
  assert.equal(elements(RemoteMachinePicker({ ...props, available: false }), "button").length, 0);
  assert.equal(elements(RemoteMachinePicker({ ...props, machines: [...props.machines, props.machines[0]] }), "button").length, 0);
});

test("reconnect banner displays only observed state and explicit actions", () => {
  const actions = [];
  const props = { state: { status: "RECONNECTING", allowed_actions: ["DISCONNECT", "RETRY"] }, onAction: a => actions.push(a) };
  const html = renderToStaticMarkup(h(RemoteReconnectBanner, props));
  assert.match(html, /Connection interrupted/);
  assert.doesNotMatch(html, /Retry connection/);
  assert.equal(actions.length, 0);
  click(elements(RemoteReconnectBanner(props), "button")[0]);
  assert.deepEqual(actions, [{ kind: "DISCONNECT" }]);
  assert.equal(RemoteReconnectBanner({ state: { status: "REVOKED" } }), null);
});
