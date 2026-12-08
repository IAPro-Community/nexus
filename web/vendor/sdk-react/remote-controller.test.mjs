import { test } from "node:test";
import assert from "node:assert/strict";
import { createRemoteConnectController } from "./remote-controller.mjs";

const model = (status = "CONNECTED") => ({
  state: { status, allowed_actions: ["PAIR", "DISCONNECT", "ENABLE", "RETRY"], token: "private fixture" },
  available: true,
  devices: [{ id: "phone", label: "Phone", state: "ACTIVE", allowed_actions: ["REVOKE_DEVICE"], token: "fixture" }],
});

test("explicit refresh, sanitized immutable projection and scoped intents", async () => {
  const calls = [];
  const c = createRemoteConnectController({ read: async () => { calls.push("read"); return model(); }, execute: async a => calls.push(a) });
  assert.deepEqual(calls, []);
  assert.equal(await c.dispatch({ kind: "PAIR" }), false);
  assert.equal(await c.refresh(), true);
  const s = c.getSnapshot();
  assert.deepEqual(s.state.allowed_actions, ["PAIR", "DISCONNECT"]);
  assert.equal(s.state.token, undefined);
  assert.equal(s.devices[0].token, undefined);
  assert.equal(Object.isFrozen(s.devices[0]), true);
  assert.equal(await c.dispatch({ kind: "ENABLE" }), false);
  assert.equal(await c.dispatch({ kind: "REVOKE_DEVICE", device_id: "other" }), false);
  assert.equal(await c.dispatch({ kind: "REVOKE_DEVICE", device_id: "phone", token: "ignored" }), true);
  assert.deepEqual(calls, ["read", { kind: "REVOKE_DEVICE", device_id: "phone" }, "read"]);
});

test("failure clears stale permissions and never repeats mutation", async () => {
  let writes = 0;
  const c = createRemoteConnectController({ read: async () => model(), execute: async () => { writes++; throw Error("private fixture"); } });
  await c.refresh();
  assert.equal(await c.dispatch({ kind: "PAIR" }), false);
  assert.equal(c.getSnapshot().failed, true);
  assert.equal(c.getSnapshot().state, undefined);
  assert.equal(await c.dispatch({ kind: "PAIR" }), false);
  assert.equal(writes, 1);
  assert.equal(await c.refresh(), true);
});

test("concurrent action is rejected; dispose aborts and ignores late results", async () => {
  let finish, signal;
  const c = createRemoteConnectController({ read: async s => { signal = s; return new Promise(r => { finish = r; }); }, execute: async () => {} });
  const reading = c.refresh();
  assert.equal(c.getSnapshot().pending, true);
  assert.equal(await c.refresh(), false);
  assert.equal(await c.dispatch({ kind: "PAIR" }), false);
  c.dispose();
  assert.equal(signal.aborted, true);
  finish(model());
  assert.equal(await reading, false);
  assert.equal(c.getSnapshot().state, undefined);
  assert.equal(await c.refresh(), false);
});

test("pairing intents require exact identity and approval evidence", async () => {
  let pairing = { id: "offer", phase: "APPROVAL", requested_scope: "Viewer", allowed_actions: ["APPROVE_PAIRING", "REJECT_PAIRING"] };
  const actions = [];
  const c = createRemoteConnectController({ read: async () => ({ ...model("AWAITING_APPROVAL"), pairing }), execute: async a => actions.push(a) });
  await c.refresh();
  assert.equal(await c.dispatch({ kind: "APPROVE_PAIRING", pairing_id: "offer" }), false);
  pairing = { ...pairing, verification_code: "123456" };
  await c.refresh();
  assert.equal(await c.dispatch({ kind: "APPROVE_PAIRING", pairing_id: "wrong" }), false);
  assert.equal(await c.dispatch({ kind: "APPROVE_PAIRING", pairing_id: "offer" }), true);
  assert.deepEqual(actions, [{ kind: "APPROVE_PAIRING", pairing_id: "offer" }]);
});

test("a subscriber disposing during the pending notification prevents the side effect", async () => {
  let reads = 0;
  const c = createRemoteConnectController({ read: async () => { reads++; return model(); }, execute: async () => {} });
  c.subscribe(() => { if (c.getSnapshot().pending) c.dispose(); });
  assert.equal(await c.refresh(), false);
  assert.equal(reads, 0);
  assert.equal(c.getSnapshot().pending, false);
});

test("machine selection is explicit, scoped, and reconciled before returning", async () => {
  let selected = "first";
  let status = "OFFLINE";
  const actions = [];
  const c = createRemoteConnectController({
    read: async () => ({ ...model(status), machines_available: true, selected_machine_id: selected, machines: [
      { id: "first", label: "PC", presence: "ONLINE", allowed_actions: ["SELECT_MACHINE"], url: "private fixture" },
      { id: "second", label: "Laptop", presence: "OFFLINE", allowed_actions: ["SELECT_MACHINE"] },
      { id: "third", label: "Other", presence: "UNKNOWN", allowed_actions: [] },
    ] }),
    execute: async action => { actions.push(action); selected = action.machine_id; },
  });
  await c.refresh();
  assert.equal(c.getSnapshot().machines[0].url, undefined);
  assert.equal(await c.dispatch({ kind: "SELECT_MACHINE", machine_id: "first" }), false);
  assert.equal(await c.dispatch({ kind: "SELECT_MACHINE", machine_id: "third" }), false);
  assert.equal(await c.dispatch({ kind: "SELECT_MACHINE", machine_id: "missing" }), false);
  assert.equal(await c.dispatch({ kind: "SELECT_MACHINE", machine_id: "second" }), true);
  assert.equal(c.getSnapshot().selected_machine_id, "second");
  status = "CONNECTED";
  await c.refresh();
  assert.equal(await c.dispatch({ kind: "SELECT_MACHINE", machine_id: "first" }), false);
  assert.deepEqual(actions, [{ kind: "SELECT_MACHINE", machine_id: "second" }]);
});

test("ambiguous machine switch clears actionable read models", async () => {
  const c = createRemoteConnectController({
    read: async () => ({ ...model("OFFLINE"), machines_available: true, selected_machine_id: "first", machines: [
      { id: "first", label: "PC", presence: "ONLINE", allowed_actions: ["SELECT_MACHINE"] },
      { id: "second", label: "Laptop", presence: "UNKNOWN", allowed_actions: ["SELECT_MACHINE"] },
    ] }),
    execute: async () => {},
  });
  await c.refresh();
  assert.equal(await c.dispatch({ kind: "SELECT_MACHINE", machine_id: "second" }), false);
  assert.equal(c.getSnapshot().failed, true);
  assert.equal(c.getSnapshot().machines.length, 0);
  assert.equal(c.getSnapshot().devices.length, 0);
});
