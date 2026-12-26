// SPDX-License-Identifier: MIT
// Shared client for the LOCAL owner API. The product supplies an already
// authenticated, CSRF-aware JSON transport. No raw fetch, cookies or retries.
export const REMOTE_OWNER_PATH = "/api/v1/remote-connect/owner/";
const opaque = v => typeof v === "string" && /^[A-Za-z0-9_-]{43}$/.test(v);
const code = v => typeof v === "string" && /^[0-9]{6}$/.test(v);
const scope = v => typeof v === "string" && /^[a-z][a-z0-9_.:-]{0,63}$/.test(v);
const safeLabel = v => typeof v === "string" && v.trim().length > 0 && new TextEncoder().encode(v.trim()).length <= 128 && !/[\u0000-\u001f\u007f-\u009f]/.test(v);
const timestamp = v => Number.isSafeInteger(v) && v > 0;
const fail = () => { throw new Error("remote owner operation unavailable"); };
const unique = rows => new Set(rows.map(r => r.id)).size === rows.length;

export function createRemoteOwnerClient(request, expectedOrigin) {
  if (typeof request !== "function") throw new TypeError("local owner transport required");
  const origin = new URL(expectedOrigin);
  if (origin.protocol !== "https:" || origin.origin !== expectedOrigin) throw new TypeError("trusted launcher origin required");
  const post = (path, body, signal) => request(REMOTE_OWNER_PATH + path, {
    method: "POST", body: JSON.stringify(body), signal, cache: "no-store",
  });
  return Object.freeze({
    expectedOrigin,
    async read(signal) {
      const value = await request(REMOTE_OWNER_PATH + "state", { method: "GET", signal, cache: "no-store" });
      if (typeof value?.pairable !== "boolean" || !Array.isArray(value.devices) || value.devices.length > 256 ||
          !Array.isArray(value.pending) || value.pending.length > 8) return fail();
      const devices = value.devices.map(d => {
        if (!opaque(d?.id) || !safeLabel(d.label) || !scope(d.scope) || !timestamp(d.created_at)) return fail();
        return { id: d.id, label: d.label, scope: d.scope, created_at: d.created_at };
      });
      const pending = value.pending.map(p => {
        if (!opaque(p?.id) || !opaque(p.device_id) || !scope(p.requested_scope) ||
            !code(p.verification_code) || !timestamp(p.expires_at)) return fail();
        return { id: p.id, device_id: p.device_id, requested_scope: p.requested_scope,
          verification_code: p.verification_code, expires_at: p.expires_at };
      });
      if (!unique(devices) || !unique(pending)) return fail();
      return { pairable: value.pairable, devices, pending };
    },
    async offer(requestedScope, signal) {
      if (!scope(requestedScope)) return fail();
      const value = await post("offer", { scope: requestedScope }, signal);
      if (!opaque(value?.id) || !timestamp(value.expires_at) || value.expires_at <= Date.now() / 1000 ||
          value.expires_at > Math.floor(Date.now() / 1000) + 300 || typeof value.launcher_url !== "string" ||
          value.launcher_url.length > 1400 || !value.launcher_url.startsWith(expectedOrigin + "/#rc1=") ||
          !/^[A-Za-z0-9_-]+$/.test(value.launcher_url.slice((expectedOrigin + "/#rc1=").length))) return fail();
      return { id: value.id, expires_at: value.expires_at, launcher_url: value.launcher_url };
    },
    async decide(pending, comparedCode, label, approve, signal) {
      if (!opaque(pending?.id) || !opaque(pending.device_id) || !scope(pending.requested_scope) ||
          !timestamp(pending.expires_at) || pending.expires_at <= Date.now() / 1000 || typeof approve !== "boolean" ||
          (approve && (!code(comparedCode) || comparedCode !== pending.verification_code || !safeLabel(label)))) return fail();
      const value = await post("decision", { id: pending.id, device_id: pending.device_id, scope: pending.requested_scope,
        compared_code: approve ? comparedCode : "", label: approve ? label.trim() : "", approve }, signal);
      if (value?.accepted !== true) return fail();
    },
    async cancel(id, signal) {
      if (!opaque(id)) return fail();
      await post("cancel", { id }, signal);
    },
    async revoke(id, signal) {
      if (!opaque(id)) return fail();
      await post("revoke", { device_id: id }, signal);
    },
  });
}
