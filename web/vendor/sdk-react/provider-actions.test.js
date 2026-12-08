import assert from "node:assert/strict";
import { test } from "node:test";
import { getProfileActionKinds } from "./provider-actions.js";

const entry = { id: "codex", capabilities: { login: true, logout: true } };
const profile = {
  provider: "codex", id: "account-1", revision: "9007199254740993", enabled: true,
  allowed_actions: ["EDIT", "ENABLE", "DISABLE", "LOGIN", "LOGOUT", "REFRESH"]
};

test("profile actions preserve order and opaque revision", () => {
  assert.deepEqual(getProfileActionKinds(profile, entry), ["EDIT", "DISABLE", "LOGIN", "LOGOUT", "REFRESH"]);
  assert.deepEqual(getProfileActionKinds({ ...profile, enabled: false }, entry), ["EDIT", "ENABLE", "LOGOUT"]);
  assert.deepEqual(getProfileActionKinds({ ...profile, allowed_actions: ["LOGIN"] }, entry), ["LOGIN"]);
});

test("missing catalog, unavailable, stale or mismatched profile fails closed", () => {
  for (const revision of ["", "0", "01", "1.5", 1, null]) {
    assert.deepEqual(getProfileActionKinds({ ...profile, revision }, entry), []);
  }
  assert.deepEqual(getProfileActionKinds(profile, undefined), []);
  assert.deepEqual(getProfileActionKinds(profile, entry, false), []);
  assert.deepEqual(getProfileActionKinds(profile, { ...entry, id: "other" }), []);
  assert.deepEqual(getProfileActionKinds(profile, { id: "codex" }), ["EDIT", "DISABLE", "REFRESH"]);
  assert.deepEqual(getProfileActionKinds({ ...profile, allowed_actions: [] }, entry), []);
});
