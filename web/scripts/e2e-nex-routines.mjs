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
  const operations = [];
  await page.route(/\/api\/v1\/nex\/(?:assistant|actions|maestro)(?:[/?]|$)/, async (route) => {
    if (route.request().method() === 'GET') return route.continue();
    operations.push(new URL(route.request().url()).pathname);
    await route.abort();
  });
  async function capture(name, target) {
    for (const [width, height] of [
      [320, 568],
      [768, 1024],
      [1440, 900],
    ]) {
      await page.setViewportSize({ width, height });
      await target.evaluate((el) => el.scrollIntoView({ block: 'start' }));
      const panel = page.locator('[data-nex-panel]');
      assert.equal(await panel.evaluate((el) => el.scrollWidth - el.clientWidth), 0);
      const targets = page.locator('[data-nex-routines] :is(summary, button, label)');
      assert.ok(
        await targets.evaluateAll((els) =>
          els.every((el) => el.getBoundingClientRect().height >= 44),
        ),
      );
      await page.screenshot({ path: path.join(out, name + '-' + width + '.png') });
    }
  }
  const readHistory = () =>
    page.evaluate(() => {
      const key = Object.keys(localStorage).find(
        (k) => k.startsWith('nexus:nex:routines:v1:') && k.endsWith(':reviews'),
      );
      return key ? JSON.parse(localStorage.getItem(key)) : null;
    });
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
    const boxes = page.locator('[data-routine-choice]');
    const start = page.locator('[data-routine-run]');
    const next = page.locator('[data-routine-next]');
    const consent = page.locator('[data-routine-consent]');
    const step = page.locator('[data-routine-step]');
    const history = page.locator('[data-routine-history]');
    const review = page.locator('[data-routine-review]');
    assert.equal(await readHistory(), null);
    await start.focus();
    await page.keyboard.press('Enter');
    await step.waitFor();
    assert.ok(await step.evaluate((el) => document.activeElement === el));
    await next.click();
    await next.click();
    await start.waitFor();
    assert.equal(await readHistory(), null);
    for (let i = 1; i < 5; i++) await boxes.nth(i).check();
    const reports = page.locator('[data-nex-routines] output');
    assert.equal(await reports.count(), 5);
    await consent.check();
    await start.click();
    await step.waitFor();
    await capture('step', step);
    await next.click();
    assert.match(await step.innerText(), /2.*5/);
    await page.locator('[data-routine-back]').click();
    assert.match(await step.innerText(), /1.*5/);
    await page.locator('[data-routine-cancel]').click();
    assert.deepEqual(await readHistory(), []);
    await start.click();
    for (let i = 1; i <= 5; i++) {
      assert.match(await step.innerText(), new RegExp(i + '.*5'));
      assert.equal(await review.locator('output').count(), 1);
      await next.click();
    }
    assert.equal(await review.locator('output').count(), 5);
    assert.deepEqual(await readHistory(), []);
    await capture('review', step);
    await capture('confirm', consent);
    await next.click();
    await history.waitFor();
    const saved = await readHistory();
    assert.equal(saved.length, 1);
    assert.deepEqual(Object.keys(saved[0]).sort(), ['at', 'steps']);
    assert.ok(Number.isSafeInteger(saved[0].at));
    assert.deepEqual(saved[0].steps, ['morning', 'pending', 'agents', 'savings', 'resume']);
    await capture('history', consent);
    await page.locator('[data-routine-pause]').click();
    assert.equal(await reports.count(), 0);
    assert.equal(await start.count(), 0);
    await page.locator('[data-nex-tab="resources"]').click();
    await page.locator('[data-nex-tab="attention"]').click();
    await summary.click();
    assert.equal(await reports.count(), 0);
    await page.locator('[data-routine-pause]').click();
    assert.equal(await reports.count(), 5);
    await openAttention();
    await reports.nth(4).waitFor();
    await summary.click();
    await history.waitFor();
    assert.deepEqual(await readHistory(), saved);
    await consent.uncheck();
    assert.equal(await readHistory(), null);
    assert.equal(await page.locator('[data-nex-routines] input:checked').count(), 5);
    await consent.check();
    await page.locator('[data-routine-revoke]').click();
    assert.equal(await readHistory(), null);
    await openAttention();
    await summary.waitFor();
    assert.equal(await reports.count(), 0);
    assert.equal(await page.locator('[data-nex-routines] input:checked').count(), 0);
  }
  assert.deepEqual(operations, []);
  assert.deepEqual(collectors.pageErrors, []);
  assert.deepEqual(collectors.consoleErrors, []);
  assert.deepEqual(meaningfulFixtureRequestFailures(collectors.requestFailures), []);
  console.log('PASS', out);
} finally {
  await browser?.close();
  await terminateProcess(fixture.server);
}
