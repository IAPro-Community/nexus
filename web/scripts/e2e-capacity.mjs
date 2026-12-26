#!/usr/bin/env node
// Capacity Monitor API E2E (no browser required).
//
// Exercises the T6 surface against an isolated `nexus web` server:
// unauthenticated denial, CSRF negative, empty-not-healthy status,
// preferences validation + round-trip, ack/snooze lifecycle, history.
// Usage: node scripts/e2e-capacity.mjs (requires ./nexus binary: make build)
import assert from 'node:assert/strict';
import { startFixtureServer, terminateProcess } from './e2e-fixture.mjs';

let cookies = [];
let seenSetCookie = [];
function storeCookies(res) {
  const raw = res.headers.getSetCookie ? res.headers.getSetCookie() : [];
  for (const entry of raw) {
    seenSetCookie.push(entry);
    const pair = entry.split(';', 1)[0];
    const name = pair.split('=', 1)[0];
    cookies = cookies.filter((c) => !c.startsWith(`${name}=`));
    cookies.push(pair);
  }
}
let originHeader = '';
async function api(origin, method, path, { body, csrf } = {}) {
  const headers = { Accept: 'application/json' };
  // Browsers always send Origin: exercise the CheckOrigin path instead of
  // the lenient no-Origin path.
  headers.Origin = originHeader || origin;
  if (cookies.length > 0) headers.Cookie = cookies.join('; ');
  if (csrf) headers['X-CSRF-Token'] = csrf;
  let payload;
  if (body !== undefined) {
    headers['Content-Type'] = 'application/json';
    payload = JSON.stringify(body);
  }
  const res = await fetch(`${origin}${path}`, { method, headers, body: payload });
  storeCookies(res);
  let data = null;
  try {
    data = await res.json();
  } catch {}
  return { status: res.status, data };
}

async function main() {
  const { server, bootstrapUrl } = await startFixtureServer();
  try {
    const origin = new URL(bootstrapUrl).origin;
    originHeader = origin;

    // 1. Unauthenticated capacity endpoints are denied (auth before CSRF).
    {
      const res = await api(origin, 'GET', '/api/v1/capacity/status');
      assert.equal(res.status, 401, 'capacity status without session must be 401');
    }
    {
      const res = await api(origin, 'GET', '/api/v1/capacity/history');
      assert.equal(res.status, 401, 'capacity history without session must be 401');
    }
    {
      const res = await api(origin, 'POST', '/api/v1/capacity/ack', { body: { fingerprint: 'x' } });
      assert.equal(res.status, 401, 'capacity ack without session must be 401');
    }
    {
      const res = await api(origin, 'GET', '/api/v1/capacity/preferences');
      assert.equal(res.status, 401, 'capacity preferences without session must be 401');
    }
    {
      const res = await api(origin, 'PATCH', '/api/v1/capacity/preferences', {
        body: { notify_quota_low: true },
      });
      assert.equal(res.status, 401, 'notification categories without session must be 401');
    }
    {
      const res = await api(origin, 'POST', '/api/v1/capacity/snooze', {
        body: { fingerprint: 'x' },
      });
      assert.equal(res.status, 401, 'capacity snooze without session must be 401');
    }

    // Diagnostics and exports are equally protected before bootstrap.
    for (const endpoint of [
      '/api/v1/providers/public-status',
      '/api/v1/usage/local',
      '/api/v1/manager/usage?days=7',
      '/api/v1/capacity/pace.csv',
      '/api/v1/cost/observations.csv',
    ]) {
      const res = await api(origin, 'GET', endpoint);
      assert.equal(res.status, 401, `unauthenticated access to ${endpoint} must be denied`);
    }

    // Bootstrap exchange (same as the web client initSession).
    const fragment = new URL(bootstrapUrl).hash.replace(/^#/, '');
    const token = new URLSearchParams(fragment).get('nexus_bootstrap') || '';
    assert.ok(token, 'bootstrap URL must carry nexus_bootstrap fragment');
    {
      const res = await api(origin, 'POST', '/api/v1/auth/bootstrap', { body: { token } });
      assert.equal(res.status, 200, `bootstrap exchange: ${res.status}`);
    }
    const session = await api(origin, 'GET', '/api/v1/session');
    assert.equal(session.status, 200);
    const csrf = session.data?.csrf_token;
    assert.ok(csrf, 'session must issue a CSRF token');
    assert.ok(
      seenSetCookie.some((entry) => /httponly/i.test(entry)),
      'session cookies must be HttpOnly',
    );
    assert.ok(
      seenSetCookie.some((entry) => /samesite=strict/i.test(entry)),
      'session cookies must be SameSite=Strict',
    );
    // 2. CSRF negative: state-changing calls without token are rejected.
    {
      const res = await api(origin, 'POST', '/api/v1/capacity/ack', { body: { fingerprint: 'x' } });
      assert.equal(res.status, 403, 'ack without CSRF must be 403');
    }
    {
      const prefs = (await api(origin, 'GET', '/api/v1/capacity/preferences', { csrf })).data;
      const res = await api(origin, 'PUT', '/api/v1/capacity/preferences', { body: prefs });
      assert.equal(res.status, 403, 'preferences PUT without CSRF must be 403');
    }
    {
      const res = await api(origin, 'PATCH', '/api/v1/capacity/preferences', {
        body: { notify_quota_low: true },
      });
      assert.equal(res.status, 403, 'notification category PATCH without CSRF must be 403');
    }
    {
      const future = new Date(Date.now() + 3600_000).toISOString();
      const res = await api(origin, 'POST', '/api/v1/capacity/snooze', {
        body: { fingerprint: 'alert-e2e-1', until: future },
      });
      assert.equal(res.status, 403, 'snooze without CSRF must be 403');
    }

    // 3. Fresh status: enabled defaults, empty resources (unknown, never
    // healthy), monitored count consistent.
    {
      const res = await api(origin, 'GET', '/api/v1/capacity/status', { csrf });
      assert.equal(res.status, 200);
      assert.equal(res.data.enabled, true);
      assert.deepEqual(res.data.resources, []);
      assert.equal(res.data.monitored_resources, 0);
      assert.ok(res.data.preferences, 'preferences embedded in status');
      assert.equal(res.data.preferences.notify_action_required, true);
      assert.equal(res.data.preferences.notify_quota_exhausted, true);
      assert.equal(res.data.preferences.notify_quota_low, false);
    }

    // 4. History starts empty.
    {
      const res = await api(origin, 'GET', '/api/v1/capacity/history?limit=10', { csrf });
      assert.equal(res.status, 200);
      assert.deepEqual(res.data, []);
    }

    // 5. Preferences reject hysteresis inversion, accept valid round-trip
    // with thresholds and background flag verified.
    {
      const current = (await api(origin, 'GET', '/api/v1/capacity/preferences', { csrf })).data;
      const bad = await api(origin, 'PUT', '/api/v1/capacity/preferences', {
        csrf,
        body: {
          ...current,
          warning_threshold: 5,
          critical_threshold: 10,
          exhausted_threshold: 0,
          recovery_threshold: 25,
        },
      });
      assert.equal(bad.status, 400, 'inverted thresholds must be 400');
      const ok = await api(origin, 'PUT', '/api/v1/capacity/preferences', {
        csrf,
        body: {
          ...current,
          warning_threshold: 20,
          critical_threshold: 10,
          exhausted_threshold: 0,
          recovery_threshold: 25,
          reminder_interval_seconds: 1800,
          background_enabled: false,
        },
      });
      assert.equal(ok.status, 200);
      assert.equal(ok.data.reminder_interval_seconds, 1800);
      assert.equal(ok.data.warning_threshold, 20);
      assert.equal(ok.data.critical_threshold, 10);
      assert.equal(ok.data.background_enabled, false);
      const categoryPatch = await api(origin, 'PATCH', '/api/v1/capacity/preferences', {
        csrf,
        body: { notify_quota_low: true },
      });
      assert.equal(categoryPatch.status, 200);
      assert.equal(categoryPatch.data.notify_quota_low, true);
      assert.equal(categoryPatch.data.notify_action_required, true);
      assert.equal(categoryPatch.data.warning_threshold, 20);
      const preferencesAfterPatch = (
        await api(origin, 'GET', '/api/v1/capacity/preferences', { csrf })
      ).data;
      assert.equal(preferencesAfterPatch.notify_quota_low, true, 'category patch must persist');
      assert.equal(
        preferencesAfterPatch.background_enabled,
        false,
        'category patch preserves monitor state',
      );
    }

    // 6. Ack lifecycle echoes the fingerprint.
    {
      const missing = await api(origin, 'POST', '/api/v1/capacity/ack', { csrf, body: {} });
      assert.equal(missing.status, 400, 'ack without fingerprint must be 400');
      const acked = await api(origin, 'POST', '/api/v1/capacity/ack', {
        csrf,
        body: { fingerprint: 'alert-e2e-1' },
      });
      assert.equal(acked.status, 200);
      assert.equal(acked.data.acked, true);
      assert.equal(acked.data.fingerprint, 'alert-e2e-1');
    }

    // 7. Snooze lifecycle: past and malformed rejected, 30-day cap enforced,
    // future recorded, empty clears.
    {
      const past = new Date(Date.now() - 3600_000).toISOString();
      const bad = await api(origin, 'POST', '/api/v1/capacity/snooze', {
        csrf,
        body: { fingerprint: 'alert-e2e-1', until: past },
      });
      assert.equal(bad.status, 400, 'past snooze must be 400');
      const malformed = await api(origin, 'POST', '/api/v1/capacity/snooze', {
        csrf,
        body: { fingerprint: 'alert-e2e-1', until: 'tomorrow-ish' },
      });
      assert.equal(malformed.status, 400, 'malformed until must be 400');
      const tooFar = new Date(Date.now() + 31 * 86400_000).toISOString();
      const capped = await api(origin, 'POST', '/api/v1/capacity/snooze', {
        csrf,
        body: { fingerprint: 'alert-e2e-1', until: tooFar },
      });
      assert.equal(capped.status, 400, 'snooze past 30 days must be 400');
      const boundary = new Date(Date.now() + 30 * 86400_000 - 60_000).toISOString();
      const edge = await api(origin, 'POST', '/api/v1/capacity/snooze', {
        csrf,
        body: { fingerprint: 'alert-e2e-1', until: boundary },
      });
      assert.equal(edge.status, 200, 'snooze inside 30 days must be 200');
      const future = new Date(Date.now() + 3600_000).toISOString();
      const set = await api(origin, 'POST', '/api/v1/capacity/snooze', {
        csrf,
        body: { fingerprint: 'alert-e2e-1', until: future },
      });
      assert.equal(set.status, 200);
      assert.ok(set.data.snoozed_until, 'future snooze recorded');
      const cleared = await api(origin, 'POST', '/api/v1/capacity/snooze', {
        csrf,
        body: { fingerprint: 'alert-e2e-1', until: '' },
      });
      assert.equal(cleared.status, 200);
      assert.ok(cleared.data.snoozed_until == null, 'cleared snooze reads back null/absent');
    }

    // 8. Public incident status and the local token counters. The fixture sets
    // NEXUS_LOCAL_USAGE=off, so host transcripts are never read here.
    {
      const incidents = await api(origin, 'GET', '/api/v1/providers/public-status');
      assert.equal(incidents.status, 200, 'authenticated public incident status must be readable');
      assert.ok(Array.isArray(incidents.data), 'independent public status is an array');
      for (const incident of incidents.data) {
        assert.ok(['none', 'minor', 'major', 'critical', 'UNKNOWN'].includes(incident.indicator));
      }

      const local = '/api/v1/usage/local';
      const summary = await api(origin, 'GET', local);
      assert.equal(summary.status, 200, 'local token totals must be readable');
      assert.equal(summary.data.enabled, true, 'local token counting is on by default');
      assert.equal(summary.data.messages, 0, 'the fixture must never read host transcripts');
      const denied = await api(origin, 'PUT', local, { body: { enabled: false } });
      assert.equal(denied.status, 403, 'changing the preference requires CSRF');
      const invalid = await api(origin, 'PUT', local, { csrf, body: {} });
      assert.equal(invalid.status, 400, 'the preference must be explicit');
      const disabled = await api(origin, 'PUT', local, { csrf, body: { enabled: false } });
      assert.equal(disabled.status, 200, 'counting can be turned off');
      const reread = await api(origin, 'GET', local);
      assert.equal(reread.data.enabled, false, 'the preference must persist');
      const purgeNoCsrf = await api(origin, 'DELETE', local);
      assert.equal(purgeNoCsrf.status, 403, 'deleting local totals requires CSRF');
      const purge = await api(origin, 'DELETE', local, { csrf });
      assert.equal(purge.status, 200, 'authenticated purge must succeed');
      assert.equal(purge.data.messages, 0);
      assert.equal(purge.data.enabled, false, 'purge must not turn counting back on');
    }

    // 9. CSV exports remain authenticated, bounded and scope-free.
    {
      for (const [url, head] of [
        ['/api/v1/capacity/pace.csv', 'provider,profile,quota_group'],
        ['/api/v1/cost/observations.csv?days=30', 'observed_at,provider,profile'],
      ]) {
        const response = await fetch(origin + url, {
          headers: { Cookie: cookies.join('; '), Origin: originHeader },
        });
        assert.equal(response.status, 200, `authenticated CSV export ${url}`);
        assert.ok((response.headers.get('content-type') || '').startsWith('text/csv'));
        assert.equal(response.headers.get('cache-control'), 'private, no-store');
        const body = await response.text();
        assert.ok(body.startsWith(head), `unexpected CSV heading in ${url}`);
        assert.equal(body.includes('account_scope'), false, 'CSV must redact scope IDs');
      }
    }

    console.log('capacity E2E: PASS (auth, CSRF, quota, incidents, external usage, CSV)');
  } finally {
    await terminateProcess(server);
  }
}

main().catch((error) => {
  console.error(`capacity E2E: FAIL: ${error?.stack || error}`);
  process.exit(1);
});
