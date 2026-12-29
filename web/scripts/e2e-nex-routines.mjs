import assert from 'node:assert/strict';
import { mkdirSync } from 'node:fs';
import path from 'node:path';
import {
  startFixtureServer,
  launchFixtureBrowser,
  seedFixtureProject,
  terminateProcess,
  meaningfulFixtureRequestFailures,
} from './e2e-fixture.mjs';
const out = process.env.NEXUS_E2E_ARTIFACTS_DIR;
assert.ok(out);
mkdirSync(out, { recursive: true });
const fixture = await startFixtureServer();
let browser;
try {
  const launch = await launchFixtureBrowser(fixture.bootstrapUrl, { clearStorage: false });
  browser = launch.browser;
  const { page, context, collectors } = launch;
  const { apiOrigin } = await seedFixtureProject(
    context,
    fixture.bootstrapUrl,
    fixture.isolatedProjectPath,
  );
  async function openAttention() {
    await page.goto(apiOrigin + '/nex-v2.html', { waitUntil: 'networkidle' });
    await page.locator('[data-nex-ready] button:not([data-wails-draggable])').click();
    await page.locator('[data-nex-tab="attention"]').click();
    await page.locator('[data-nex-attention]').waitFor();
  }
  await openAttention();
  const summary = page.locator('[data-nex-routines] summary');
  if (!process.env.NEX_BASELINE) {
    await summary.focus();
    await page.keyboard.press('Enter');
    await page.locator('[data-nex-routines] input[type=time]').fill('00:00');
    await page.locator('[data-nex-routines] input[type=checkbox]').first().check();
    await page.locator('[data-nex-routines] output').first().waitFor();
  }
  for (const [width, height] of [
    [320, 568],
    [390, 844],
    [768, 1024],
    [820, 900],
    [821, 900],
    [1024, 768],
    [1280, 800],
    [1440, 900],
  ]) {
    await page.setViewportSize({ width, height });
    if (!process.env.NEX_BASELINE)
      await summary.evaluate((el) => el.scrollIntoView({ block: 'start' }));
    const panel = page.locator('[data-nex-panel]');
    assert.equal(await panel.evaluate((el) => el.scrollWidth - el.clientWidth), 0);
    await page.screenshot({ path: path.join(out, 'routines-' + width + '.png') });
  }
  if (!process.env.NEX_BASELINE) {
    const boxes = page.locator('[data-nex-routines] input[type=checkbox]');
    for (let i = 1; i < 5; i++) await boxes.nth(i).check();
    const reports = page.locator('[data-nex-routines] output');
    assert.equal(await reports.count(), 5);
    await page.locator('[data-routine-pause]').click();
    assert.equal(await reports.count(), 0);
    await page.locator('[data-nex-tab="resources"]').click();
    await page.locator('[data-nex-tab="attention"]').click();
    await summary.click();
    assert.equal(await reports.count(), 0);
    await page.locator('[data-routine-pause]').click();
    assert.equal(await reports.count(), 5);
    await openAttention();
    await reports.nth(4).waitFor();
    await summary.click();
    assert.equal(await page.locator('[data-nex-routines] input:checked').count(), 5);
    await page.locator('[data-routine-revoke]').click();
    await openAttention();
    await summary.waitFor();
    assert.equal(await reports.count(), 0);
    assert.equal(await page.locator('[data-nex-routines] input:checked').count(), 0);
  }
  assert.deepEqual(collectors.pageErrors, []);
  assert.deepEqual(collectors.consoleErrors, []);
  assert.deepEqual(meaningfulFixtureRequestFailures(collectors.requestFailures), []);
  console.log('PASS', out);
} finally {
  await browser?.close();
  await terminateProcess(fixture.server);
}
