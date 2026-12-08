// SPDX-License-Identifier: MIT
// Presentation eligibility only. The host must authorize every mutation.
export function getProfileActionKinds(profile, entry, available = true) {
  if (!available || !entry || entry.id !== profile.provider ||
      typeof profile.revision !== "string" || !/^[1-9][0-9]*$/.test(profile.revision)) return [];
  const allowed = new Set(profile.allowed_actions || []);
  const caps = entry.capabilities || {};
  const actions = [];
  if (allowed.has("EDIT")) actions.push("EDIT");
  if (profile.enabled && allowed.has("DISABLE")) actions.push("DISABLE");
  if (!profile.enabled && allowed.has("ENABLE")) actions.push("ENABLE");
  if (profile.enabled && caps.login && allowed.has("LOGIN")) actions.push("LOGIN");
  if (caps.logout && allowed.has("LOGOUT")) actions.push("LOGOUT");
  if (profile.enabled && allowed.has("REFRESH")) actions.push("REFRESH");
  return actions;
}
