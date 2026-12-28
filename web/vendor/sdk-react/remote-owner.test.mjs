import test from "node:test";
import assert from "node:assert/strict";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { createRemoteOwnerClient, RemoteOwnerPanel, REMOTE_OWNER_PATH } from "./index.js";
const id = "a".repeat(43), device = "b".repeat(43);
const expiry = () => Math.floor(Date.now() / 1000) + 120;
const origin = "https://connect.example.org";

test("owner client only uses the explicit local API and never retries decisions", async () => {
  const calls = [];
  const pending = { id, device_id: device, requested_scope: "viewer", verification_code: "123456", expires_at: expiry() };
  const api = createRemoteOwnerClient(async (path, init) => {
    calls.push({ path, init });
    if (path.endsWith("state")) return { pairable: true, devices: [], pending: [pending] };
    if (path.endsWith("offer")) return { id, expires_at: expiry(), launcher_url: origin + "/#rc1=fixture" };
    if (path.endsWith("decision")) return { accepted: true };
  }, origin);
  const state = await api.read();
  assert.equal(state.pairable, true);
  assert.equal((await api.offer("viewer")).id, id);
  await assert.rejects(api.decide(pending, "654321", "Phone", true));
  assert.equal(calls.length, 2);
  await api.decide(pending, "123456", " Phone ", true);
  assert.deepEqual(JSON.parse(calls[2].init.body), { id, device_id: device, scope: "viewer", compared_code: "123456", label: "Phone", approve: true });
  await api.cancel(id);
  await api.revoke(device);
  assert.deepEqual(calls.map(c => c.path), ["state", "offer", "decision", "cancel", "revoke"].map(p => REMOTE_OWNER_PATH + p));
  assert.ok(calls.every(c => c.init.cache === "no-store"));
});

test("owner client fails closed for malformed models, foreign QR origins and unconfirmed decisions", async () => {
  const api = createRemoteOwnerClient(async path => {
    if (path.endsWith("state")) return { pairable: true, devices: [{ id: "invalid" }], pending: [] };
    if (path.endsWith("offer")) return { id, expires_at: expiry(), launcher_url: "https://other.example/#rc1=fixture" };
    return {};
  }, origin);
  await assert.rejects(api.read());
  await assert.rejects(api.offer("viewer"));
  await assert.rejects(api.decide({ id, device_id: device, requested_scope: "viewer", verification_code: "123456", expires_at: expiry() }, "123456", "Phone", true));
});

test("owner panel has no network or secret rendering during SSR", () => {
  const forbidden = () => assert.fail("render must not perform I/O");
  const html = renderToStaticMarkup(createElement(RemoteOwnerPanel, { client: { read: forbidden }, scopes: [{ value: "viewer", label: "Read only" }],
    labels: { title: "Owner settings" } }));
  assert.match(html, /Owner settings/);
  assert.doesNotMatch(html, /#rc1=|Approve device/);
});

test("an accepted owner decision remains unconfirmed until the exact durable grant appears", async () => {
  const { reconcileOwnerDecision } = await import("./remote-owner-panel.js");
  const decision = { deviceID: device, scope: "viewer", expiresAt: 200 };
  const empty = { devices: [], pending: [] };
  assert.deepEqual(reconcileOwnerDecision(decision, empty, 100), { ...decision, expired: false });
  assert.deepEqual(reconcileOwnerDecision(decision, { devices: [{ id, scope: "viewer" }] }, 100), { ...decision, expired: false });
  assert.deepEqual(reconcileOwnerDecision(decision, { devices: [{ id: device, scope: "controller" }] }, 100), { ...decision, expired: false });
  assert.deepEqual(reconcileOwnerDecision(decision, undefined, 201), { ...decision, expired: true });
  assert.equal(reconcileOwnerDecision(decision, { devices: [{ id: device, scope: "viewer" }] }, 201), undefined);
});
