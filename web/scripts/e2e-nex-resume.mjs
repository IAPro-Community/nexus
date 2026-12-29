#!/usr/bin/env node
// Exercise Chromium JavaScript suspension and network recovery against an isolated Core.
// This does not suspend the host OS or run a Wails WebView.
import assert from 'node:assert/strict';
import { mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { performance } from 'node:perf_hooks';
import path from 'node:path';
import { setTimeout as delay } from 'node:timers/promises';
import { fileURLToPath } from 'node:url';
import {
  launchFixtureBrowser,
  seedFixtureProject,
  startFixtureServer,
  terminateProcess,
} from './e2e-fixture.mjs';

const out = process.env.NEXUS_E2E_ARTIFACTS_DIR;
const dist = process.env.NEXUS_E2E_DIST_DIR || fileURLToPath(new URL('../dist/', import.meta.url));
assert.ok(out, 'Specify NEXUS_E2E_ARTIFACTS_DIR for the resume report');
assert.ok(
  !process.env.NEXUS_E2E_DATA_DIR && !process.env.NEXUS_E2E_PROJECT_PATH,
  'Requires an isolated fixture',
);
mkdirSync(out, { recursive: true });
const fixture = await startFixtureServer();
const pollPaths = ['/api/v1/hud', '/api/v1/nex/events', '/api/v1/nex/models/watch'];
const hub = '/api/v1/nex/hub-status';
const assistant = '/api/v1/nex/assistant';
const cycles = [];
const writes = [];
const failures = [];
const since = (start) => Math.round(performance.now() - start);
const p95 = (key) =>
  cycles.map((row) => row[key]).sort((a, b) => a - b)[Math.ceil(cycles.length * 0.95) - 1];
let browser, page;
try {
  const session = await launchFixtureBrowser(fixture.bootstrapUrl, {
    clearStorage: false,
    blockServiceWorkers: true,
  });
  ({ browser, page } = session);
  const { context, collectors } = session;
  const { apiOrigin } = await seedFixtureProject(
    context,
    fixture.bootstrapUrl,
    fixture.isolatedProjectPath,
  );
  for (const file of ['nex-v2.js', 'nex-v2.html', 'nex-v2.css']) {
    const served = await context.request.get(apiOrigin + '/' + file);
    assert.ok(
      served.ok() && (await served.body()).equals(readFileSync(path.join(dist, file))),
      'Unexpected HUD asset ' + file,
    );
  }
  const cdp = await context.newCDPSession(page);
  await cdp.send('Performance.enable');
  const sample = async () => {
    const { metrics } = await cdp.send('Performance.getMetrics');
    const values = Object.fromEntries(
      metrics
        .filter((x) => ['JSHeapUsedSize', 'Nodes', 'TaskDuration'].includes(x.name))
        .map((x) => [x.name, x.value]),
    );
    assert.equal(Object.keys(values).length, 3);
    return values;
  };
  const paint = () =>
    page.evaluate(
      () =>
        new Promise((resolve) =>
          requestAnimationFrame(() => requestAnimationFrame(() => resolve(true))),
        ),
    );
  // Playwright keeps the target focused, so Page.setWebLifecycleState can be
  // ignored by Chromium. Pause the actual JS thread and verify both CDP events.
  const transition = (event) =>
    new Promise((resolve, reject) => {
      const timer = setTimeout(() => reject(new Error('No CDP ' + event)), 10000);
      cdp.once(event, () => {
        clearTimeout(timer);
        resolve();
      });
    });
  let phase = 'startup',
    projectId;
  const polls = [];
  page.on('request', (request) => {
    const endpoint = new URL(request.url()).pathname;
    if (request.method() === 'GET' && pollPaths.includes(endpoint)) polls.push({ endpoint, phase });
    if (
      !endpoint.startsWith('/api/') ||
      ['GET', 'HEAD', 'OPTIONS'].includes(request.method()) ||
      endpoint === hub
    )
      return;
    writes.push(request.method() + ' ' + endpoint);
    if (endpoint === assistant) projectId = request.postDataJSON().project_id;
  });
  page.on('requestfailed', (request) => {
    failures.push({
      endpoint: new URL(request.url()).pathname,
      phase,
      reason: request.failure()?.errorText,
    });
  });
  page.setDefaultTimeout(16000);
  await page.setViewportSize({ width: 520, height: 640 });
  await page.goto(apiOrigin + '/nex-v2.html', { waitUntil: 'networkidle' });
  await page.locator('[data-nex-ready] button:not([data-wails-draggable])').click();
  await page.locator('[data-nex-tab="chat"]').click();
  const input = page.locator('[data-nex-chat-input]');
  const mode = page.locator('[data-nex-chat-persistence-toggle]');
  const answer = page.locator('[data-nex-chat-source="nexus_snapshot"]');
  const send = page.locator('[data-nex-chat-send]');
  const layout = () =>
    send.evaluate(async (button) => {
      const panel = button.closest('[data-nex-panel]');
      const body = button.closest('[role="tabpanel"]');
      const visible = (control) =>
        new Promise((resolve) => {
          const observer = new IntersectionObserver(([entry]) => {
            observer.disconnect();
            resolve(Math.round(entry.intersectionRatio * 100));
          });
          observer.observe(control);
        });
      const [sendPercent, inputPercent] = await Promise.all([
        visible(button),
        visible(panel.querySelector('[data-nex-chat-input]')),
      ]);
      const overflowPx = Math.max(...[panel, body].map((el) => el.scrollWidth - el.clientWidth));
      return { overflowPx, sendPercent, inputPercent };
    });
  await input.fill('status');
  await send.click();
  await answer.waitFor();
  assert.deepEqual(writes, ['POST ' + assistant]);
  assert.equal(typeof projectId, 'string');
  const history = async () => {
    const result = await context.request.get(
      apiOrigin + '/api/v1/nex/conversation?project_id=' + encodeURIComponent(projectId),
    );
    assert.ok(result.ok());
    return (await result.json()).turns;
  };
  const before = await history();
  assert.deepEqual(
    before.map((row) => row.role),
    ['user', 'assistant'],
  );
  const drafts = ['Rascunho temporário local', 'Rascunho da conversa salva'];
  await input.fill(drafts[1]);
  await mode.click();
  await input.fill(drafts[0]);
  const checkDraft = async (saved) => {
    assert.equal(await mode.getAttribute('aria-pressed'), String(saved));
    assert.equal(await input.inputValue(), drafts[Number(saved)]);
    assert.equal(await answer.count(), Number(saved));
    assert.equal(await page.locator('[data-role="user"]').count(), Number(saved));
  };
  const waitMood = async (offline) => {
    await page.waitForFunction((expected) => {
      const metrics = window.__nexV2PresenceMetrics;
      const status = document.querySelector('[data-nex-panel][data-active-tab="chat"] [data-mood]');
      return (
        status &&
        (status.dataset.mood === 'offline') === expected &&
        metrics?.offline === expected &&
        (expected ? metrics.backoffMs > 0 : metrics.backoffMs === 0) &&
        document.visibilityState === 'visible'
      );
    }, offline);
    await paint();
  };
  await cdp.send('Debugger.enable');
  const baseline = await sample();
  for (let cycle = 1; cycle <= 10; cycle++) {
    const saved = cycle % 2 === 0;
    const width = cycle === 1 ? 320 : cycle === 5 ? 768 : cycle === 10 ? 1440 : 520;
    await page.setViewportSize({ width, height: width === 320 ? 568 : width === 520 ? 640 : 900 });
    await checkDraft(saved);
    const startPoll = polls.length;
    const startFailure = failures.length;
    phase = 'frozen';
    const paused = transition('Debugger.paused');
    await cdp.send('Debugger.pause');
    const wakeup = cdp.send('Runtime.evaluate', { expression: '0' });
    await paused;
    const frozenAt = performance.now();
    await context.setOffline(true);
    // The first hold crosses the full eight-second polling cadence.
    await delay(cycle === 1 ? 8300 : 350);
    const frozenMs = since(frozenAt);
    assert.equal(polls.length, startPoll, 'HUD polled while frozen');
    phase = 'disconnected';
    const resumed = performance.now();
    const active = transition('Debugger.resumed');
    await cdp.send('Debugger.resume');
    await Promise.all([wakeup, active]);
    await paint();
    const firstPaintMs = since(resumed);
    await waitMood(true);
    const offlineMs = since(resumed);
    await checkDraft(saved);
    assert.ok(
      failures.slice(startFailure).some((item) => item.endpoint === pollPaths[0]),
      'No disconnected HUD poll',
    );
    const offlineLayout = await layout();
    if (width !== 520) await page.screenshot({ path: path.join(out, 'offline-' + width + '.png') });
    phase = 'reconnected';
    const reconnect = performance.now();
    const snapshot = page.waitForResponse(
      (response) => new URL(response.url()).pathname === pollPaths[0] && response.ok(),
    );
    await context.setOffline(false);
    const response = await snapshot;
    const nextSnapshotMs = since(reconnect);
    const timing = response.request().timing();
    assert.ok(timing.requestStart >= 0 && timing.responseStart >= timing.requestStart);
    const queryMs = Math.round(timing.responseStart - timing.requestStart);
    await waitMood(false);
    const reconnectMs = since(reconnect);
    await checkDraft(saved);
    const restoredLayout = await layout();
    const typing = performance.now();
    await input.press('End');
    await page.keyboard.insertText('!');
    drafts[Number(saved)] += '!';
    await paint();
    const feedbackMs = since(typing);
    await checkDraft(saved);
    const editedLayout = await layout();
    if (width !== 520)
      await page.screenshot({ path: path.join(out, 'restored-' + width + '.png') });
    await mode.click();
    await checkDraft(!saved);
    assert.deepEqual(
      writes,
      ['POST ' + assistant],
      'Resuming submitted an action or repeated the question',
    );
    assert.equal(fixture.server.exitCode, null);
    const requests = polls.slice(startPoll);
    for (const endpoint of pollPaths) {
      for (const stage of ['disconnected', 'reconnected']) {
        assert.equal(
          requests.filter((item) => item.phase === stage && item.endpoint === endpoint).length,
          1,
          stage + ' ' + endpoint,
        );
      }
    }
    cycles.push({
      cycle,
      width,
      saved,
      frozenMs,
      firstPaintMs,
      offlineMs,
      offlineLayout,
      restoredLayout,
      editedLayout,
      nextSnapshotMs,
      queryMs,
      reconnectMs,
      feedbackMs,
      polls: requests.length,
      ...(await sample()),
    });
    console.log('RESUMED', JSON.stringify(cycles.at(-1)));
    for (const [phase, metrics] of Object.entries({
      offlineLayout,
      restoredLayout,
      editedLayout,
    })) {
      assert.deepEqual(
        metrics,
        { overflowPx: 0, sendPercent: 100, inputPercent: 100 },
        'HUD clipping at ' + width + 'px: ' + phase,
      );
    }
  }
  assert.deepEqual(
    await history(),
    before,
    'Saved conversation changed across network interruptions',
  );
  assert.deepEqual(writes, ['POST ' + assistant]);
  const unexpected = failures.filter(
    (item) =>
      item.phase !== 'disconnected' ||
      ![...pollPaths, hub].includes(item.endpoint) ||
      item.reason !== 'net::ERR_INTERNET_DISCONNECTED',
  );
  assert.deepEqual(unexpected, []);
  assert.deepEqual(collectors.pageErrors, []);
  const consoleErrors = collectors.consoleErrors.filter(
    (message) =>
      !message.includes('net::ERR_INTERNET_DISCONNECTED') ||
      ![...pollPaths, hub].some((endpoint) => message.includes(apiOrigin + endpoint)),
  );
  assert.deepEqual(consoleErrors, []);
  const report = {
    status: 'PASS',
    method: 'Chromium CDP Debugger.pause/resume + offline network, isolated Core',
    browser: browser.version(),
    completed: cycles.length,
    baseline,
    cycles,
    assistantPosts: writes.filter((route) => route === 'POST ' + assistant).length,
    actionPosts: writes.filter((route) => route !== 'POST ' + assistant).length,
    savedTurns: before.length,
    disconnectedRequests: failures.length,
    unexpectedFailures: unexpected.length,
    consoleErrors: consoleErrors.length,
    pageErrors: collectors.pageErrors.length,
    p95Ms: Object.fromEntries(
      ['firstPaintMs', 'offlineMs', 'nextSnapshotMs', 'queryMs', 'reconnectMs', 'feedbackMs'].map(
        (key) => [key, p95(key)],
      ),
    ),
  };
  writeFileSync(path.join(out, 'summary.json'), JSON.stringify(report, null, 2) + '\n');
  console.log('PASS', JSON.stringify(report.p95Ms));
} catch (error) {
  writeFileSync(
    path.join(out, 'summary.json'),
    JSON.stringify({ status: 'FAIL', cycles, writes, failures }, null, 2) + '\n',
  );
  throw error;
} finally {
  await browser?.close().catch(() => {});
  await terminateProcess(fixture.server);
  rmSync(fixture.isolatedDataDir, { recursive: true, force: true });
}
