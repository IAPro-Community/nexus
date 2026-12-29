// Optional diagnostics for the HUD fixture. The regular soak's stdout stays parseable.
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { appendFileSync, mkdirSync, readFileSync, renameSync, writeFileSync } from 'node:fs';
import { performance } from 'node:perf_hooks';
import path from 'node:path';
import { setTimeout as delay } from 'node:timers/promises';
import { summarizeNexSoak } from './nex-soak-report.mjs';

const hour = 3600000;
const minimumCompletedSoakSeconds = 8 * 60 * 60;
const maximumSoakSeconds = 72 * 60 * 60;
const polls = ['/api/v1/hud', '/api/v1/nex/events', '/api/v1/nex/models/watch'];
const hub = '/api/v1/nex/hub-status';
const disconnected = 'net::ERR_INTERNET_DISCONNECTED';

// Reserve time at the end of each hour for an actual pause and reconnect.
// A short smoke always exercises at least one interruption.
export function wakeSchedule(duration) {
  if (duration < hour) return [Math.min(10000, Math.floor(duration / 2))];
  return Array.from({ length: Math.floor(duration / hour) }, (_, i) => (i + 1) * hour - 30000);
}

export function requiredSoakSeconds(seconds) {
  if (!Number.isSafeInteger(seconds) || seconds < 10 || seconds > maximumSoakSeconds) {
    throw new RangeError(`seconds must be an integer between 10 and ${maximumSoakSeconds}`);
  }
  return Math.max(minimumCompletedSoakSeconds, seconds);
}

function readGroup(ids) {
  try {
    const items = ids.map((id) => {
      // Linux /proc/<pid>/stat includes a parenthesized comm that can contain spaces.
      const stat = readFileSync('/proc/' + id + '/stat', 'utf8');
      const fields = stat.slice(stat.lastIndexOf(') ') + 2).split(' ');
      const rollup = readFileSync('/proc/' + id + '/smaps_rollup', 'utf8');
      const pss = Number(/^Pss:\s+(\d+)/m.exec(rollup)?.[1]);
      const ticks = Number(fields[11]) + Number(fields[12]);
      if (!Number.isFinite(pss + ticks)) throw new Error('Missing process counters');
      return { identity: id + '-' + fields[19], ticks, pss };
    });
    return {
      members: items
        .map((item) => item.identity)
        .sort()
        .join(','),
      ticks: items.reduce((sum, item) => sum + item.ticks, 0),
      pssKiB: items.reduce((sum, item) => sum + item.pss, 0),
    };
  } catch {
    return null;
  }
}

export function idleGroup(before, after, elapsedMs, hz) {
  if (
    !before ||
    !after ||
    !before.members ||
    before.members !== after.members ||
    ![before.ticks, after.ticks, after.pssKiB, elapsedMs, hz].every(Number.isFinite) ||
    elapsedMs <= 0 ||
    hz <= 0 ||
    before.ticks > after.ticks
  )
    return null;
  return {
    oneCorePercent: Number((((after.ticks - before.ticks) * 100000) / (elapsedMs * hz)).toFixed(3)),
    pssKiB: after.pssKiB,
  };
}

export function apiKind(method, endpoint) {
  if (['GET', 'HEAD', 'OPTIONS'].includes(method)) return 'apiReads';
  if (endpoint === hub && method === 'POST') return 'hubStatusPosts';
  return 'domainWrites';
}

function expectTransition(cdp, event) {
  return new Promise((resolve, reject) => {
    const timer = setTimeout(() => reject(new Error('Missing CDP ' + event)), 10000);
    cdp.once(event, () => {
      clearTimeout(timer);
      resolve();
    });
  });
}

export async function combinedSoak({ session, fixture, apiOrigin, cdp, seconds, out, dist }) {
  assert.ok(out && dist, 'Set NEXUS_E2E_ARTIFACTS_DIR and NEXUS_E2E_DIST_DIR for combined soak');
  const requiredSeconds = requiredSoakSeconds(seconds);
  mkdirSync(out, { recursive: true });
  const log = path.join(out, 'combined.jsonl');
  writeFileSync(log, '', { flag: 'wx' });
  const { context, page, browser, collectors } = session;
  for (const file of ['nex-v2.js', 'nex-v2.html', 'nex-v2.css']) {
    const served = await context.request.get(apiOrigin + '/' + file);
    assert.ok(
      served.ok() && (await served.body()).equals(readFileSync(path.join(dist, file))),
      'HUD asset mismatch: ' + file,
    );
  }
  const browserCdp = await browser.newBrowserCDPSession();
  const hz =
    process.platform === 'linux'
      ? Number(execFileSync('getconf', ['CLK_TCK'], { encoding: 'utf8' }))
      : 0;
  const schedule = wakeSchedule(seconds * 1000);
  const report = {
    status: 'PARTIAL',
    revision: process.env.NEXUS_E2E_REVISION || 'unspecified',
    browser: browser.version(),
    method: 'Isolated browser, CDP JavaScript pause and simulated network outage',
    seconds,
    requiredSeconds,
    scheduledMs: schedule,
    startedUtc: new Date().toISOString(),
    wakeReceiptsUnchanged: 0,
    finalReceiptsUnchanged: false,
    pages: 0,
    wakes: [],
    polls: polls.map(() => 0),
    pollPaths: polls,
    apiReads: 0,
    hubStatusPosts: 0,
    domainWrites: 0,
    unexpectedFailures: 0,
    failedOfflinePolls: 0,
    idleSamples: 0,
    idleMs: 0,
    linuxSamples: 0,
    notifications: 0,
    repeatedNotifications: 0,
  };
  const save = () => {
    const file = path.join(out, 'combined-summary.json');
    report.updatedUtc = new Date().toISOString();
    writeFileSync(file + '.tmp', JSON.stringify(report, null, 2) + '\n');
    renameSync(file + '.tmp', file);
  };
  const samples = [];
  const offlineRequests = new WeakSet();
  const record = (entry) => appendFileSync(log, JSON.stringify(entry) + '\n');
  const startedAt = () => performance.now();
  let offline = false;
  const expected = (description) =>
    description.includes(disconnected) &&
    [...polls, hub].some((url) => description.includes(apiOrigin + url));
  const check = () => {
    assert.equal(report.pages, 1, 'HUD reloaded during soak');
    assert.equal(report.domainWrites, 0, 'Unexpected application write');
    assert.equal(report.unexpectedFailures, 0, 'Unexpected network failure');
    assert.equal(collectors.pageErrors.length, 0, 'Page error');
    assert.equal(collectors.consoleErrors.length, 0, 'Console error');
  };
  const receipts = async () => {
    const res = await context.request.get(apiOrigin + '/api/v1/nex/actions');
    assert.ok(res.ok(), 'Could not check action receipts');
    const data = await res.json();
    assert.ok(
      Object.hasOwn(data, 'receipts') && (data.receipts === null || Array.isArray(data.receipts)),
    );
    return JSON.stringify(data.receipts ?? []);
  };
  const original = await receipts();
  await context.route('**/api/**', async (route) => {
    const request = route.request();
    const endpoint = new URL(request.url()).pathname;
    const kind = apiKind(request.method(), endpoint);
    report[kind]++;
    if (kind === 'domainWrites') return route.abort('blockedbyclient');
    return route.continue();
  });
  page.on('framenavigated', (frame) => {
    if (frame === page.mainFrame()) report.pages++;
  });
  page.on('request', (request) => {
    if (offline) offlineRequests.add(request);
    const idx = polls.indexOf(new URL(request.url()).pathname);
    if (idx !== -1 && request.method() === 'GET') report.polls[idx]++;
  });
  page.on('requestfailed', (request) => {
    if (!request.url().startsWith(apiOrigin + '/api/')) return;
    if (
      !offlineRequests.has(request) ||
      !expected(request.url() + ' ' + request.failure()?.errorText)
    )
      report.unexpectedFailures++;
    else if (new URL(request.url()).pathname === polls[0]) report.failedOfflinePolls++;
  });
  // Only counts leave the renderer. No notification or conversation text is recorded.
  await page.addInitScript(() => {
    const seen = new Set();
    const selector = 'aside[data-severity][role="status"]';
    const counts = { displayed: 0, repeats: 0 };
    window.__nexSoakNotifications = counts;
    new MutationObserver((changes) => {
      for (const change of changes)
        for (const node of change.addedNodes) {
          if (!(node instanceof Element)) continue;
          const bubbles = node.matches(selector) ? [node] : node.querySelectorAll(selector);
          for (const bubble of bubbles) {
            const key = bubble.dataset.severity + '|' + bubble.textContent;
            counts.displayed++;
            if (seen.has(key)) counts.repeats++;
            seen.add(key);
          }
        }
    }).observe(document, { subtree: true, childList: true });
  });
  save();

  const suspend = async (input, elapsedMs) => {
    check();
    const draft = await input.inputValue();
    const failed = report.failedOfflinePolls;
    await cdp.send('Debugger.enable');
    const paused = expectTransition(cdp, 'Debugger.paused');
    await cdp.send('Debugger.pause');
    const pulse = cdp.send('Runtime.evaluate', { expression: '0' });
    await paused;
    const start = report.polls.slice();
    const frozen = startedAt();
    offline = true;
    await context.setOffline(true);
    await delay(8300);
    assert.deepEqual(report.polls, start, 'Polling continued while JS was suspended');
    const resumed = startedAt();
    const active = expectTransition(cdp, 'Debugger.resumed');
    await cdp.send('Debugger.resume');
    await Promise.all([pulse, active]);
    await cdp.send('Debugger.disable');
    const waitMood = async (expectedOffline) =>
      page.waitForFunction(
        (target) => {
          const metrics = window.__nexV2PresenceMetrics;
          const strip = document.querySelector(
            '[data-nex-panel][data-active-tab="chat"] [data-mood]',
          );
          return (
            strip &&
            metrics?.offline === target &&
            (strip.dataset.mood === 'offline') === target &&
            (target ? metrics.backoffMs > 0 : metrics.backoffMs === 0)
          );
        },
        expectedOffline,
        { timeout: 15000 },
      );
    await waitMood(true);
    assert.equal(
      report.failedOfflinePolls - failed,
      1,
      'Missing or repeated disconnected HUD poll',
    );
    assert.deepEqual(
      report.polls.map((n, i) => n - start[i]),
      [1, 1, 1],
      'Unexpected disconnected poll count',
    );
    assert.ok((await input.inputValue()) === draft, 'Draft changed while offline');
    const reconnect = startedAt();
    const response = page.waitForResponse((r) => new URL(r.url()).pathname === polls[0] && r.ok(), {
      timeout: 15000,
    });
    await context.setOffline(false);
    offline = false;
    await Promise.all([response, waitMood(false)]);
    const restored = startedAt();
    assert.ok((await input.inputValue()) === draft, 'Draft changed after reconnect');
    assert.deepEqual(
      report.polls.map((n, i) => n - start[i]),
      [2, 2, 2],
      'Missing or repeated reconnect poll',
    );
    collectors.consoleErrors = collectors.consoleErrors.filter((entry) => !expected(entry));
    collectors.requestFailures = collectors.requestFailures.filter((entry) => !expected(entry));
    check();
    assert.ok((await receipts()) === original, 'Action receipts changed');
    report.wakeReceiptsUnchanged++;
    const wake = {
      elapsedMs: Math.round(elapsedMs),
      frozenMs: Math.round(resumed - frozen),
      offlineMs: Math.round(reconnect - resumed),
      reconnectMs: Math.round(restored - reconnect),
      polls: 6,
    };
    report.wakes.push(wake);
    record({ wake });
    save();
  };
  const sample = async () => {
    const { processInfo } = await browserCdp.send('SystemInfo.getProcessInfo');
    const ids = [...new Set(processInfo.map((p) => p.id).filter((id) => id > 0))];
    return {
      at: startedAt(),
      core: hz ? readGroup([fixture.server.pid]) : null,
      chromium: hz ? readGroup(ids) : null,
    };
  };
  return {
    due: (elapsed) => elapsed >= schedule[report.wakes.length],
    suspend,
    async idle(remaining, elapsed) {
      const next = schedule[report.wakes.length] ?? Infinity;
      const waitMs = Math.max(0, Math.min(60000, remaining, next - elapsed));
      if (waitMs < 1000) return delay(waitMs);
      const before = await sample();
      const pollsBefore = report.polls.slice();
      await delay(waitMs);
      const after = await sample();
      const duration = after.at - before.at;
      const core = idleGroup(before.core, after.core, duration, hz);
      const chromium = idleGroup(before.chromium, after.chromium, duration, hz);
      const idle = {
        elapsedMs: Math.round(elapsed),
        durationMs: Math.round(duration),
        core,
        chromium,
        polls: report.polls.map((n, i) => n - pollsBefore[i]),
      };
      report.idleMs += idle.durationMs;
      report.idleSamples++;
      if (core && chromium) report.linuxSamples++;
      record({ idle });
      check();
      save();
    },
    async checkCycle() {
      const counts = await page.evaluate(() => window.__nexSoakNotifications);
      report.notifications = counts.displayed;
      report.repeatedNotifications = counts.repeats;
      check();
      assert.equal(counts.repeats, 0, 'Repeated HUD notification');
    },
    observed(sample) {
      samples.push(sample);
    },
    async finish(marker) {
      const integrity = summarizeNexSoak([...samples, marker].join('\n'), { requiredSeconds });
      report.integrity = integrity;
      assert.equal(
        integrity.status,
        seconds >= minimumCompletedSoakSeconds ? 'PASS' : 'PARTIAL',
        'Invalid timing or metrics',
      );
      assert.equal(report.failedOfflinePolls, schedule.length, 'Missing offline checks');
      assert.equal(report.wakes.length, schedule.length, 'Missing hourly wake-up');
      assert.ok(report.idleSamples > 0, 'No idle window');
      assert.ok(!hz || report.linuxSamples > 0, 'No complete Linux process measurements');
      assert.ok((await receipts()) === original, 'Action receipts changed');
      check();
      report.finalReceiptsUnchanged = true;
      report.status = seconds >= minimumCompletedSoakSeconds ? 'PASS' : 'SMOKE';
      save();
    },
    failed() {
      report.status = 'FAIL';
      save();
    },
  };
}
