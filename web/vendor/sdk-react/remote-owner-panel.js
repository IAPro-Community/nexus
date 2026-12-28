// SPDX-License-Identifier: MIT
import { createElement as h, useEffect, useRef, useState } from "react";
import { RemoteDeviceList, RemotePairingPanel } from "./remote-connect.js";
import { RemotePairingQRCode } from "./remote-qr.js";

const defaults = Object.freeze({
  title: "Persistent remote access", unavailable: "Owner management unavailable",
  refresh: "Refresh", pair: "Pair a device", scope: "Access permission",
  codeInput: "Code shown on the other device", deviceLabel: "Device name",
  waiting: "Waiting for the device to connect", offerExpired: "Invitation expired",
  localOnly: "Confirm only on this machine after comparing both codes.",
  qrLabel: "Scan to pair a device", error: "Operation unavailable; refresh to reconcile.",
  pendingDecision: "Decision submitted. Waiting for durable enrollment.",
});

function Approval({ item, labels, scopeLabel, busy, decide, cancel, now }) {
  const [comparison, setComparison] = useState("");
  const [name, setName] = useState("");
  const valid = now < item.expires_at;
  const canApprove = valid && comparison === item.verification_code && /^[0-9]{6}$/.test(comparison) &&
    name.trim().length > 0 && new TextEncoder().encode(name.trim()).length <= 128;
  return h("div", { className: "iapro-owner-approval" },
    h("p", null, labels.localOnly),
    h("label", null, labels.codeInput, h("input", { value: comparison, inputMode: "numeric", autoComplete: "off",
      maxLength: 6, disabled: busy || !valid, onChange: e => setComparison(e.target.value) })),
    h("label", null, labels.deviceLabel, h("input", { value: name, maxLength: 128, disabled: busy || !valid,
      onChange: e => setName(e.target.value) })),
    h(RemotePairingPanel, { labels, pending: busy, pairing: {
      id: item.id, phase: "APPROVAL", requested_scope: scopeLabel, verification_code: item.verification_code,
      allowed_actions: valid ? ["REJECT_PAIRING", "CANCEL_PAIRING", ...(canApprove ? ["APPROVE_PAIRING"] : [])] : [],
    }, onAction: action => {
      if (action.kind === "APPROVE_PAIRING" && canApprove) decide(item, comparison, name, true);
      else if (action.kind === "REJECT_PAIRING") decide(item, "", "", false);
      else if (action.kind === "CANCEL_PAIRING") cancel(item.id);
    } }),
  );
}

// The pending queue is consumed before the durable enrollment commits.
// Absence from the queue is NOT evidence of an authorized device. Keep
// tracking the exact candidate until the ledger confirms it or expiry makes
// the result ambiguous. This helper never issues a mutation.
export function reconcileOwnerDecision(decision, state, now) {
  if (!decision) return undefined;
  if (state?.devices?.some(device => device.id === decision.deviceID && device.scope === decision.scope)) return undefined;
  return { ...decision, expired: now >= decision.expiresAt };
}

// Only explicit UI intents cause mutations. One in-flight request, read-only
// polling, cancellation on unmount/client replacement, and no mutation retry.
// No secret is kept in storage, href, logs, state projection, or telemetry.
export function RemoteOwnerPanel({ client, scopes, labels, pollMs = 1500 }) {
  const l = { ...defaults, ...labels };
  const [view, setView] = useState({ state: undefined, offer: undefined, failed: false, busy: false, submitted: undefined });
  const [selected, setSelected] = useState("");
  const [now, setNow] = useState(() => Math.floor(Date.now() / 1000));
  const current = useRef(null);
  useEffect(() => {
    const life = { closed: false, operation: null, offer: undefined };
    current.current = life;
    setView({ state: undefined, offer: undefined, failed: false, busy: false, submitted: undefined });
    const read = async () => {
      if (life.closed || life.operation) return;
      const op = new AbortController();
      life.operation = op;
      try {
        const state = await client.read(op.signal);
        if (life.closed || op.signal.aborted) return;
        const clock = Math.floor(Date.now() / 1000);
        setNow(clock);
        if (!state.pairable || life.offer?.expires_at <= clock ||
            state.pending.some(p => p.id === life.offer?.id)) life.offer = undefined;
        setView(prev => ({ state, offer: life.offer, failed: false, busy: false,
          submitted: reconcileOwnerDecision(prev.submitted, state, clock) }));
      } catch {
        if (!life.closed && !op.signal.aborted) {
          life.offer = undefined;
          setView(prev => ({ state: undefined, offer: undefined, failed: true, busy: false,
            submitted: reconcileOwnerDecision(prev.submitted, undefined, Math.floor(Date.now() / 1000)) }));
        }
      } finally {
        if (life.operation === op) life.operation = null;
      }
    };
    life.read = read;
    void read();
    const timer = setInterval(() => { setNow(Math.floor(Date.now() / 1000)); void read(); }, Math.max(1000, pollMs));
    return () => {
      life.closed = true;
      life.offer = undefined;
      life.operation?.abort();
      clearInterval(timer);
      if (current.current === life) current.current = null;
    };
  }, [client, pollMs]);

  const run = async (effect, submitted) => {
    const life = current.current;
    if (!life || life.closed || life.operation || view.failed || !view.state) return;
    const op = new AbortController();
    life.operation = op;
    setView(prev => ({ ...prev, busy: true }));
    try {
      await effect(op.signal, life);
      if (life.closed || op.signal.aborted) return;
      // Persist a submitted decision in the UI before attempting the next
      // read, which may fail or race the asynchronous enrollment.
      if (submitted) setView(prev => ({ ...prev, submitted }));
      const state = await client.read(op.signal);
      if (life.closed || op.signal.aborted) return;
      const clock = Math.floor(Date.now() / 1000);
      setNow(clock);
      if (!state.pairable || life.offer?.expires_at <= clock ||
          state.pending.some(p => p.id === life.offer?.id)) life.offer = undefined;
      setView(prev => ({ state, offer: life.offer, failed: false, busy: false,
        submitted: reconcileOwnerDecision(submitted || prev.submitted, state, clock) }));
    } catch {
      if (!life.closed && !op.signal.aborted) {
        life.offer = undefined;
        setView(prev => ({ state: undefined, offer: undefined, failed: true, busy: false,
          submitted: reconcileOwnerDecision(prev.submitted, undefined, Math.floor(Date.now() / 1000)) }));
      }
    } finally {
      if (life.operation === op) life.operation = null;
    }
  };
  const activeScope = scopes.find(s => s.value === selected) || scopes[0];
  const scopeLabel = value => scopes.find(s => s.value === value)?.label || value;
  const offer = view.offer?.expires_at > now && view.state?.pairable ? view.offer : undefined;
  const cancel = id => void run(async (signal, life) => {
    await client.cancel(id, signal);
    if (life.offer?.id === id) life.offer = undefined;
  });
  const decide = (item, code, name, approve) => {
    if (approve && view.submitted && now < view.submitted.expiresAt) return;
    void run(async signal => {
    await client.decide(item, code, name, approve, signal);
    }, approve ? { deviceID: item.device_id, scope: item.requested_scope, expiresAt: item.expires_at } : undefined);
  };
  const devices = (view.state?.devices || []).map(d => ({ id: d.id, label: d.label,
    state: "ACTIVE", scope_label: scopeLabel(d.scope), allowed_actions: ["REVOKE_DEVICE"] }));
  return h("section", { className: "iapro-remote-owner", "aria-label": l.title, "aria-busy": view.busy },
    h("h2", null, l.title),
    view.failed ? h("p", { role: "alert" }, l.error) : null,
    !view.state?.pairable ? h("p", { role: "status" }, l.unavailable) : null,
    h("button", { type: "button", disabled: view.busy, onClick: () => void current.current?.read() }, l.refresh),
    view.state?.pairable && !offer ? h("div", null,
      h("label", null, l.scope, h("select", { value: activeScope?.value || "", disabled: view.busy,
        onChange: e => setSelected(e.target.value) }, scopes.map(s => h("option", { key: s.value, value: s.value }, s.label)))),
      h("button", { type: "button", disabled: view.busy || !activeScope, onClick: () => void run(async (signal, life) => {
        life.offer = await client.offer(activeScope.value, signal);
      }) }, l.pair)) : null,
    offer ? h(RemotePairingPanel, { labels: l, pending: view.busy, pairing: { id: offer.id, phase: "OFFER", allowed_actions: ["CANCEL_PAIRING"] },
      pairingContent: h(RemotePairingQRCode, { offerURL: offer.launcher_url, expectedOrigin: client.expectedOrigin,
        expiresAt: offer.expires_at, now, label: l.qrLabel, unavailableLabel: l.offerExpired }),
      onAction: a => { if (a.kind === "CANCEL_PAIRING") cancel(offer.id); } }) : null,
    ...(view.state?.pending || []).filter(p => p.expires_at > now).map(p => h(Approval, {
      key: p.id, item: p, labels: l, scopeLabel: scopeLabel(p.requested_scope),
      busy: view.busy || (!!view.submitted && now < view.submitted.expiresAt), decide, cancel, now,
    })),
    view.submitted ? h("p", { role: view.submitted.expired || now >= view.submitted.expiresAt ? "alert" : "status" },
      view.submitted.expired || now >= view.submitted.expiresAt ? l.error : l.pendingDecision) : null,
    h(RemoteDeviceList, { labels: l, devices, available: !!view.state, pending: view.busy,
      onAction: a => { if (a.kind === "REVOKE_DEVICE") void run(signal => client.revoke(a.device_id, signal)); } }),
  );
}
