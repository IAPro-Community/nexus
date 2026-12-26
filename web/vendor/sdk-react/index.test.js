import test from "node:test";
import assert from "node:assert/strict";
import { createElement as h } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { AIControl, HUD, ProviderCard, ProviderManager } from "./index.js";

const provider = {
  provider: "codex", profile: "a", health: "HEALTHY", availability: "AVAILABLE",
  capacity_state: "HEALTHY", freshness: "LIVE",
  windows: [
    { kind: "5h", status: "LIVE", remaining_percent: 0 },
    { kind: "weekly", status: "UNKNOWN", remaining_percent: null },
  ],
};

test("measured zero differs from unknown and stale", () => {
  const html = renderToStaticMarkup(h(ProviderCard, { provider, locale: "en-US" }));
  assert.match(html, /0%/);
  assert.match(html, /Unknown/);
  assert.equal((html.match(/<meter/g) || []).length, 1);
  const stale = renderToStaticMarkup(h(ProviderCard, { provider: { ...provider, freshness: "STALE" } }));
  assert.doesNotMatch(stale, /<meter/);
});

test("cost evidence and backend focus are not fabricated", () => {
  const state = { providers: [], primary: { kind: "ALERT", id: "critical" }, cost: { evidence: "ATTRIBUTION_ONLY", known_microusd: 0 } };
  const html = renderToStaticMarkup(h(HUD, { state, labels: { unknown: "Sem evidência" } }));
  assert.match(html, /ALERT · critical/);
  assert.match(html, /Sem evidência/);
  assert.doesNotMatch(html, /\$0/);
  assert.match(renderToStaticMarkup(h(AIControl, { state: {} })), /No provider accounts/);
});

test("partial and estimated zero do not claim measured zero", () => {
  const state = { providers: [], cost: { evidence: "ESTIMATED", known_microusd: 0, estimated_microusd: 1000000 } };
  const html = renderToStaticMarkup(h(AIControl, { state, locale: "en-US" }));
  assert.match(html, /Measured cost<\/dt><dd>Unknown/);
  assert.match(html, /Estimated cost<\/dt><dd>\$1.00/);
});

test("provider manager exposes only explicit host-authorized capabilities and never acts on render", () => {
  const catalog = [{ id: "fixture", display_name: "Fixture", can_create: true, capabilities: { login: true, logout: false } }];
  const profiles = [{ id: "p", provider: "fixture", label: "Work", enabled: true, state: "UNVERIFIED",
    revision: "9007199254740993", allowed_actions: ["LOGIN", "LOGOUT", "EDIT", "DISABLE"] }];
  const calls = [];
  const props = { catalog, profiles, onAction: (a) => calls.push(a) };
  const html = renderToStaticMarkup(h(ProviderManager, props));
  assert.match(html, /Add account/);
  assert.match(html, /Sign in/);
  assert.doesNotMatch(html, /Sign out/);
  assert.equal(calls.length, 0);
  assert.doesNotMatch(renderToStaticMarkup(h(ProviderManager, { ...props, available: false })), /Sign in|Add account/);
  assert.doesNotMatch(renderToStaticMarkup(h(ProviderManager, { ...props, profiles: [{ ...profiles[0], revision: 1 }] })), /Sign in/);
  assert.match(renderToStaticMarkup(h(ProviderManager, { ...props, pending: true })), /disabled=""/);
});
