// SPDX-License-Identifier: MIT
import { createElement as h } from "react";
import { getProfileActionKinds } from "./provider-actions.js";
export { getProfileActionKinds } from "./provider-actions.js";

const defaults = Object.freeze({
  control: "AI Control",
  hud: "Activity",
  unknown: "Unknown",
  noAccounts: "No provider accounts",
  remaining: "Remaining",
  knownCost: "Measured cost",
  estimatedCost: "Estimated cost",
  unknownCost: "Unpriced observations",
  cost: "Cost",
  noActivity: "No active work",
  budget: "Budget",
});
const labelsFor = (labels) => ({ ...defaults, ...labels });
const observed = (w) =>
  ["LIVE", "CACHED", "RATE_LIMITED"].includes(w.status) &&
  typeof w.remaining_percent === "number" &&
  Number.isFinite(w.remaining_percent) &&
  w.remaining_percent >= 0 && w.remaining_percent <= 100;
const fresh = (provider) => ["LIVE", "CACHED", "FRESH"].includes(provider.freshness);

function quotaWindow(w, i, provider, labels, locale) {
  const title = w.label || [w.group, w.kind].filter(Boolean).join(" / ");
  const known = fresh(provider) && observed(w);
  const value = known
    ? new Intl.NumberFormat(locale, { maximumFractionDigits: 1, style: "percent" }).format(w.remaining_percent / 100)
    : labels.unknown;
  return h("li", { key: i, className: "iapro-quota-window" },
    h("span", null, title),
    h("span", null, value),
    known ? h("meter", { min: 0, max: 100, value: w.remaining_percent, "aria-label": title + " " + labels.remaining }) : null,
    w.reset_description ? h("small", null, w.reset_description) : null,
  );
}

export function ProviderCard({ provider, labels, locale }) {
  const l = labelsFor(labels);
  return h("article", { className: "iapro-provider", "aria-label": provider.display_name || provider.provider },
    h("h3", null, provider.display_name || provider.provider, " / ", provider.profile),
    h("p", null, [provider.health, provider.availability, provider.capacity_state].filter(Boolean).join(" · ")),
    h("small", null, [provider.source, provider.freshness].filter(Boolean).join(" · ")),
    h("ul", null, (provider.windows || []).map((w, i) => quotaWindow(w, i, provider, l, locale))),
  );
}

function money(value, unknown, locale, currency = "USD") {
  if (!Number.isSafeInteger(value) || value < 0) return unknown;
  return new Intl.NumberFormat(locale, { style: "currency", currency, maximumFractionDigits: 6 }).format(value / 1_000_000);
}

export function CostPanel({ summary, labels, locale, currency = "USD" }) {
  const l = labelsFor(labels);
  return h("section", { className: "iapro-cost", "aria-label": l.cost },
    h("h3", null, l.cost),
    summary == null || ["EMPTY", "ATTRIBUTION_ONLY", "UNKNOWN"].includes(summary.evidence)
      ? h("p", null, l.unknown)
      : h("dl", null,
          h("dt", null, l.knownCost), h("dd", null, summary.evidence === "MEASURED" || summary.known_observation_count > 0 || summary.known_microusd > 0 ? money(summary.known_microusd, l.unknown, locale, currency) : l.unknown),
          summary.estimated_microusd == null ? null : h("dt", null, l.estimatedCost),
          summary.estimated_microusd == null ? null : h("dd", null, money(summary.estimated_microusd, l.unknown, locale, currency)),
          h("dt", null, l.unknownCost), h("dd", null, summary.unknown_observation_count ?? l.unknown),
          h("dt", null, l.budget), h("dd", null, summary.budget_level || l.unknown)),
  );
}

export function AIControl({ state, labels, locale, currency = "USD" }) {
  const l = labelsFor(labels);
  const accounts = state.providers || [];
  return h("section", { className: "iapro-control", "aria-label": l.control },
    h("h2", null, l.control),
    accounts.length === 0 ? h("p", null, l.noAccounts) : accounts.map((provider) =>
      h(ProviderCard, { key: JSON.stringify([provider.provider, provider.profile]), provider, labels: l, locale })),
    h(CostPanel, { summary: state.cost, labels: l, locale, currency }),
  );
}

export function HUD({ state, labels, locale, currency = "USD" }) {
  const l = labelsFor(labels);
  const focus = state.primary || { kind: "EMPTY" };
  // Focus is chosen by the backend; never recalculate quota or routing here.
  return h("section", { className: "iapro-hud", "aria-label": l.hud },
    h("h2", null, l.hud),
    h("p", { role: "status" }, focus.kind === "EMPTY" ? l.noActivity : [focus.kind, focus.id].filter(Boolean).join(" · ")),
    h(AIControl, { state, labels: l, locale, currency }),
  );
}

// ProviderManager is a controlled UI. Its host owns authorization, forms,
// confirmation, network calls, credentials, pending state and error feedback.
// Rendering or discovery never triggers an action.
export function ProviderManager({ catalog = [], profiles = [], labels, pending = false, onAction, available = true }) {
  const l = {
    manager: "Provider accounts", unavailable: "Provider catalog unavailable",
    empty: "No provider accounts", create: "Add account", edit: "Edit",
    enable: "Enable", disable: "Disable", login: "Sign in", logout: "Sign out",
    refresh: "Refresh", unverified: "Unverified", signedOut: "Signed out",
    authenticated: "Authenticated (last observed)", disabled: "Disabled",
    ...labels,
  };
  const byID = new Map(catalog.map((entry) => [entry.id, entry]));
  const blocked = pending || !available || typeof onAction !== "function";
  const action = (kind, profile, provider) => () => {
    if (blocked) return;
    onAction(profile
      ? { kind, provider: profile.provider, profile: profile.id, revision: profile.revision }
      : { kind, provider });
  };
  const button = (kind, label, profile, provider) =>
    h("button", { key: kind, type: "button", disabled: blocked, onClick: action(kind, profile, provider) }, label);
  return h("section", { className: "iapro-provider-manager", "aria-label": l.manager, "aria-busy": pending },
    h("h2", null, l.manager),
    !available ? h("p", { role: "status" }, l.unavailable) : null,
    h("div", { className: "iapro-provider-catalog" }, available ? catalog.filter((entry) => entry.can_create === true).map((entry) =>
      h("article", { key: entry.id },
        h("h3", null, entry.display_name || entry.id),
        button("CREATE", l.create, null, entry.id))) : null),
    profiles.length === 0 ? h("p", null, l.empty) : h("ul", null, profiles.map((profile) => {
      const entry = byID.get(profile.provider);
      const state = !profile.enabled ? l.disabled
        : profile.state === "AUTHENTICATED" ? l.authenticated
        : profile.state === "SIGNED_OUT" ? l.signedOut : l.unverified;
      const actionLabels = { EDIT: l.edit, DISABLE: l.disable, ENABLE: l.enable,
        LOGIN: l.login, LOGOUT: l.logout, REFRESH: l.refresh };
      const actions = getProfileActionKinds(profile, entry, available).map((kind) =>
        button(kind, actionLabels[kind], profile));
      return h("li", { key: JSON.stringify([profile.provider, profile.id]) },
        h("h3", null, profile.label),
        h("p", null, entry?.display_name || profile.provider, " · ", state),
        h("div", { className: "iapro-profile-actions" }, actions));
    })),
  );
}

export { RemoteConnectionStatus, RemotePairingPanel, RemoteDeviceList, RemoteMachinePicker, RemoteReconnectBanner } from "./remote-connect.js";

export { createRemoteConnectController } from "./remote-controller.mjs";
export { RemoteConnectProvider, useRemoteConnect } from "./remote-connect-context.js";

export { RemotePairingQRCode } from "./remote-qr.js";

export { RemoteConnectLauncher } from "./remote-launcher.js";

export { RemoteMobileLauncher } from "./remote-mobile.js";

export { createRemoteOwnerClient, REMOTE_OWNER_PATH } from "./remote-owner-client.mjs";
export { RemoteOwnerPanel } from "./remote-owner-panel.js";
