// SPDX-License-Identifier: MIT
// Framework-neutral view controller. The adapter owns transport, authentication,
// local authorization and revocation. UI intents are never proof of permission.
const stateActions = Object.freeze({
  DISABLED: ["ENABLE"], STARTING: ["DISABLE"], OFFLINE: ["RETRY", "DISABLE"],
  CONNECTING: ["DISCONNECT"], VERIFYING: ["DISCONNECT"], AWAITING_APPROVAL: ["CANCEL_PAIRING"],
  CONNECTED: ["PAIR", "DISCONNECT", "DISABLE"], RECONNECTING: ["DISCONNECT"],
  REVOKED: ["PAIR"], UNSUPPORTED: [], ERROR: ["RETRY", "DISABLE"],
});
const id = value => typeof value === "string" && /^[A-Za-z0-9_-]{1,128}$/.test(value);
const label = value => typeof value === "string" ? value.slice(0, 160).replace(/[\u0000-\u001f\u007f]/g, "") : "";
const filter = (values, permitted) => Object.freeze(permitted.filter(value => Array.isArray(values) && values.includes(value)));
const switchable = status => ["DISABLED", "OFFLINE", "ERROR", "REVOKED"].includes(status);
const EMPTY = Object.freeze({ state: undefined, pairing: undefined, devices: Object.freeze([]), machines: Object.freeze([]), machines_available: false, selected_machine_id: undefined, available: false, pending: false, failed: false });

function project(model) {
  const status = model?.state?.status;
  if (!Object.hasOwn(stateActions, status)) throw new Error("invalid remote model");
  const state = Object.freeze({ status, allowed_actions: filter(model.state.allowed_actions, stateActions[status]) });
  let pairing;
  const p = model.pairing;
  if (id(p?.id) && ["OFFER", "APPROVAL"].includes(p.phase)) {
    const code = typeof p.verification_code === "string" && /^[0-9]{6,8}$/.test(p.verification_code) ? p.verification_code : undefined;
    const scope = label(p.requested_scope);
    const actions = p.phase === "APPROVAL" ? ["REJECT_PAIRING", "CANCEL_PAIRING", ...(code && scope ? ["APPROVE_PAIRING"] : [])] : ["CANCEL_PAIRING"];
    pairing = Object.freeze({ id: p.id, phase: p.phase, verification_code: code, requested_scope: scope,
      device_label: label(p.device_label), expires_label: label(p.expires_label), allowed_actions: filter(p.allowed_actions, actions) });
  }
  const available = model.available === true && Array.isArray(model.devices);
  const seen = new Set();
  const devices = available ? model.devices.filter(d => id(d?.id) && ["ACTIVE", "REVOKED"].includes(d.state)).map(d => {
    if (seen.has(d.id)) throw new Error("duplicate remote device");
    seen.add(d.id);
    return Object.freeze({ id: d.id, label: label(d.label), state: d.state, scope_label: label(d.scope_label),
      allowed_actions: filter(d.allowed_actions, d.state === "ACTIVE" ? ["REVOKE_DEVICE"] : []) });
  }) : [];
  const machinesAvailable = model.machines_available === true && Array.isArray(model.machines);
  const machineIDs = new Set();
  const machines = machinesAvailable ? model.machines.filter(m => id(m?.id) && ["ONLINE", "OFFLINE", "UNKNOWN"].includes(m.presence)).map(m => {
    if (machineIDs.has(m.id)) throw new Error("duplicate remote machine");
    machineIDs.add(m.id);
    return Object.freeze({ id: m.id, label: label(m.label), presence: m.presence,
      allowed_actions: filter(m.allowed_actions, switchable(status) && !pairing ? ["SELECT_MACHINE"] : []) });
  }) : [];
  const selected = model.selected_machine_id;
  if (machinesAvailable && selected !== undefined && !machineIDs.has(selected)) throw new Error("invalid selected machine");
  return Object.freeze({ state, pairing, devices: Object.freeze(devices), available,
    machines: Object.freeze(machines), machines_available: machinesAvailable,
    selected_machine_id: machinesAvailable ? selected : undefined, pending: false, failed: false });
}

function authorized(snapshot, input) {
  if (!input || typeof input.kind !== "string") return null;
  const kind = input.kind;
  if (kind === "SELECT_MACHINE") {
    const m = snapshot.machines.find(m => m.id === input.machine_id);
    return snapshot.machines_available && m?.id !== snapshot.selected_machine_id &&
      m?.allowed_actions.includes(kind) ? { kind, machine_id: m.id } : null;
  }
  if (kind === "REVOKE_DEVICE") {
    const d = snapshot.devices.find(d => d.id === input.device_id);
    return snapshot.available && d?.allowed_actions.includes(kind) ? { kind, device_id: d.id } : null;
  }
  if (["APPROVE_PAIRING", "REJECT_PAIRING", "CANCEL_PAIRING"].includes(kind) && input.pairing_id !== undefined) {
    const p = snapshot.pairing;
    return p?.id === input.pairing_id && p.allowed_actions.includes(kind) ? { kind, pairing_id: p.id } : null;
  }
  if (input.pairing_id !== undefined || input.device_id !== undefined || input.machine_id !== undefined) return null;
  return snapshot.state?.allowed_actions.includes(kind) ? { kind } : null;
}

// Creation and subscription have no side effects. Start with refresh() after
// an explicit host lifecycle event. No automatic pairing, retry or escalation.
// The adapter must recheck every intent and reconcile ambiguous external effects.
export function createRemoteConnectController(adapter) {
  if (typeof adapter?.read !== "function" || typeof adapter?.execute !== "function") throw new TypeError("remote adapter required");
  let snapshot = EMPTY;
  let active;
  let closed = false;
  const listeners = new Set();
  const publish = next => {
    snapshot = next;
    for (const notify of [...listeners]) {
      try { notify(); } catch { /* view errors must not alter the adapter lifecycle */ }
    }
  };
  async function run(intent) {
    if (closed || active) return false;
    const operation = new AbortController();
    active = operation;
    publish(Object.freeze({ ...snapshot, pending: true }));
    try {
      if (closed || operation.signal.aborted) return false;
      if (intent) await adapter.execute(Object.freeze(intent), operation.signal);
      if (closed || operation.signal.aborted) return false;
      const model = await adapter.read(operation.signal);
      if (closed || operation.signal.aborted) return false;
      const next = project(model);
      if (intent?.kind === "SELECT_MACHINE" && next.selected_machine_id !== intent.machine_id) {
        throw new Error("machine selection not reconciled");
      }
      active = undefined;
      publish(next);
      return true;
    } catch {
      // Never expose raw transport errors or retain actionable stale state after
      // an ambiguous mutation. The operator can explicitly refresh to reconcile.
      if (!closed && !operation.signal.aborted) {
        active = undefined;
        publish(Object.freeze({ ...EMPTY, failed: true }));
      }
      return false;
    } finally {
      if (active === operation) active = undefined;
    }
  }
  return Object.freeze({
    getSnapshot: () => snapshot,
    getServerSnapshot: () => EMPTY,
    subscribe(notify) {
      if (closed) return () => {};
      listeners.add(notify);
      return () => listeners.delete(notify);
    },
    refresh: () => run(null),
    dispatch(input) {
      if (closed || active) return Promise.resolve(false);
      const intent = authorized(snapshot, input);
      return intent ? run(intent) : Promise.resolve(false);
    },
    dispose() {
      if (closed) return;
      closed = true;
      active?.abort();
      active = undefined;
      publish(EMPTY);
      listeners.clear();
    },
  });
}
