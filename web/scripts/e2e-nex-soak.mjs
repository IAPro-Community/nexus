#!/usr/bin/env node
// NEX_SOAK_COMBINED=1 adds hourly CDP pause/offline checks and Linux idle metrics.
// Set NEXUS_E2E_BINARY and NEXUS_E2E_DIST_DIR to matching artifacts, and
// NEXUS_E2E_ARTIFACTS_DIR to a fresh directory. NEX_SOAK_SECONDS=25 is a smoke;
// NEX_SOAK_SECONDS=259200 runs the documented 72-hour NEX promotion soak.
// Keep stdout separate from stderr for nex-soak-report.mjs. No provider or mission calls.
import assert from 'node:assert/strict';
import { setTimeout as delay } from 'node:timers/promises';
import { performance } from 'node:perf_hooks';
import { rmSync } from 'node:fs';
import { combinedSoak } from './nex-soak-combined.mjs';
import {
  launchFixtureBrowser,
  meaningfulFixtureRequestFailures,
  openNexPanel,
  seedFixtureProject,
  startFixtureServer,
  terminateProcess,
} from './e2e-fixture.mjs';

const seconds = Number(process.env.NEX_SOAK_SECONDS ?? 28800);
const combined = process.env.NEX_SOAK_COMBINED === '1';
assert.ok(Number.isInteger(seconds) && seconds >= 10 && seconds <= 259200);
assert.ok(
  !process.env.NEXUS_E2E_DATA_DIR && !process.env.NEXUS_E2E_PROJECT_PATH,
  'Use an isolated test profile',
);
const fixture = await startFixtureServer();
let browser, diagnostics;
try {
  const session = await launchFixtureBrowser(fixture.bootstrapUrl, {
    clearStorage: false,
    blockServiceWorkers: combined,
  });
  browser = session.browser;
  const { context, page, collectors } = session;
  const { apiOrigin } = await seedFixtureProject(
    context,
    fixture.bootstrapUrl,
    fixture.isolatedProjectPath,
  );
  const metrics = await context.newCDPSession(page);
  await metrics.send('Performance.enable');
  if (combined)
    diagnostics = await combinedSoak({
      session,
      fixture,
      apiOrigin,
      cdp: metrics,
      seconds,
      out: process.env.NEXUS_E2E_ARTIFACTS_DIR,
      dist: process.env.NEXUS_E2E_DIST_DIR,
    });
  await page.setViewportSize({ width: 520, height: 640 });
  await page.goto(apiOrigin + '/nex-v2.html', { waitUntil: 'networkidle' });
  const trigger = page.locator('[data-nex-ready] button:not([data-wails-draggable])');
  await trigger.waitFor();
  const panel = page.locator('[data-nex-panel]');
  const started = performance.now();
  let cycles = 0;
  for (;;) {
    const first = performance.now();
    await openNexPanel(page);
    await panel.waitFor({ state: 'visible' });
    await page.evaluate(
      () =>
        new Promise((resolve) =>
          requestAnimationFrame(() => requestAnimationFrame(() => resolve(true))),
        ),
    );
    const paintMs = Math.round(performance.now() - first);
    for (const tab of ['now', 'tools', 'chat'])
      await page.locator('[data-nex-tab="' + tab + '"]').click();
    const input = page.locator('[data-nex-chat-input]');
    await input.fill('local draft');
    await page.locator('[data-nex-tab="now"]').click();
    await page.locator('[data-nex-tab="chat"]').click();
    assert.equal(await input.inputValue(), 'local draft');
    const elapsedBeforeClose = performance.now() - started;
    if (diagnostics?.due(elapsedBeforeClose)) await diagnostics.suspend(input, elapsedBeforeClose);
    await input.fill('');
    await page.keyboard.press('Escape');
    await panel.waitFor({ state: 'hidden', timeout: 5000 });
    assert.equal(fixture.server.exitCode, null);
    await diagnostics?.checkCycle();
    assert.equal(collectors.consoleErrors.length, 0, 'Browser console errors');
    assert.equal(collectors.pageErrors.length, 0, 'Page errors');
    assert.equal(
      meaningfulFixtureRequestFailures(collectors.requestFailures).length,
      0,
      'Network failures',
    );
    collectors.responses.length = 0;
    collectors.requestFailures.length = 0;
    const { metrics: sample } = await metrics.send('Performance.getMetrics');
    const values = Object.fromEntries(
      sample
        .filter((x) => ['JSHeapUsedSize', 'Nodes', 'TaskDuration'].includes(x.name))
        .map((x) => [x.name, x.value]),
    );
    const elapsed = performance.now() - started;
    const sampleLine = JSON.stringify({
      utc: new Date().toISOString(),
      cycle: ++cycles,
      elapsedMs: Math.floor(elapsed),
      paintMs,
      ...values,
    });
    diagnostics?.observed(sampleLine);
    console.log(sampleLine);
    if (elapsed >= seconds * 1000) break;
    if (diagnostics) await diagnostics.idle(seconds * 1000 - elapsed, elapsed);
    else await delay(Math.min(60000, seconds * 1000 - elapsed));
  }
  const marker = ['PASS', seconds, 'seconds', cycles, 'cycles'].join(' ');
  await diagnostics?.finish(marker);
  console.log(marker);
} catch (error) {
  diagnostics?.failed();
  throw error;
} finally {
  await browser?.close().catch(() => {});
  await terminateProcess(fixture.server);
  rmSync(fixture.isolatedDataDir, { recursive: true, force: true });
}
