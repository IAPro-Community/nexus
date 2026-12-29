#!/usr/bin/env node
// Run with NEXUS_E2E_BINARY pointing at the candidate. No provider or mission calls.
import assert from 'node:assert/strict';
import { setTimeout as delay } from 'node:timers/promises';
import { performance } from 'node:perf_hooks';
import { rmSync } from 'node:fs';
import {
  launchFixtureBrowser,
  meaningfulFixtureRequestFailures,
  seedFixtureProject,
  startFixtureServer,
  terminateProcess,
} from './e2e-fixture.mjs';

const seconds = Number(process.env.NEX_SOAK_SECONDS ?? 28800);
assert.ok(Number.isInteger(seconds) && seconds >= 10 && seconds <= 86400);
assert.ok(
  !process.env.NEXUS_E2E_DATA_DIR && !process.env.NEXUS_E2E_PROJECT_PATH,
  'Use an isolated test profile',
);
const fixture = await startFixtureServer();
let browser;
try {
  const session = await launchFixtureBrowser(fixture.bootstrapUrl, { clearStorage: false });
  browser = session.browser;
  const { context, page, collectors } = session;
  const { apiOrigin } = await seedFixtureProject(
    context,
    fixture.bootstrapUrl,
    fixture.isolatedProjectPath,
  );
  const metrics = await context.newCDPSession(page);
  await metrics.send('Performance.enable');
  await page.setViewportSize({ width: 520, height: 640 });
  await page.goto(apiOrigin + '/nex-v2.html', { waitUntil: 'networkidle' });
  const trigger = page.locator('[data-nex-ready] button:not([data-wails-draggable])');
  await trigger.waitFor();
  const panel = page.locator('[data-nex-panel]');
  const started = performance.now();
  let cycles = 0;
  for (;;) {
    const first = performance.now();
    await trigger.click();
    await panel.waitFor({ state: 'visible' });
    await page.evaluate(
      () =>
        new Promise((resolve) =>
          requestAnimationFrame(() => requestAnimationFrame(() => resolve(true))),
        ),
    );
    const paintMs = Math.round(performance.now() - first);
    for (const tab of ['resources', 'attention', 'chat'])
      await page.locator('[data-nex-tab="' + tab + '"]').click();
    const input = page.locator('[data-nex-chat-input]');
    await input.fill('local draft');
    await page.locator('[data-nex-tab="attention"]').click();
    await page.locator('[data-nex-tab="chat"]').click();
    assert.equal(await input.inputValue(), 'local draft');
    await input.fill('');
    await page.keyboard.press('Escape');
    await panel.waitFor({ state: 'hidden', timeout: 5000 });
    assert.equal(fixture.server.exitCode, null);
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
    console.log(
      JSON.stringify({
        utc: new Date().toISOString(),
        cycle: ++cycles,
        elapsedMs: Math.floor(elapsed),
        paintMs,
        ...values,
      }),
    );
    if (elapsed >= seconds * 1000) break;
    await delay(Math.min(60000, seconds * 1000 - elapsed));
  }
  console.log('PASS', seconds, 'seconds', cycles, 'cycles');
} finally {
  await browser?.close().catch(() => {});
  await terminateProcess(fixture.server);
  rmSync(fixture.isolatedDataDir, { recursive: true, force: true });
}
