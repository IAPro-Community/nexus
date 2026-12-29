import assert from 'node:assert/strict';
import { mkdirSync, readFileSync } from 'node:fs';
import path from 'node:path';
import {
  startFixtureServer,
  launchFixtureBrowser,
  seedFixtureProject,
  terminateProcess,
  meaningfulFixtureRequestFailures,
} from './e2e-fixture.mjs';

const out = process.env.NEXUS_E2E_ARTIFACTS_DIR;
const dist = process.env.NEXUS_E2E_DIST_DIR;
assert.ok(out && dist);
assert.ok(!process.env.NEXUS_E2E_DATA_DIR && !process.env.NEXUS_E2E_PROJECT_PATH);
mkdirSync(out, { recursive: true });
const fixture = await startFixtureServer();
let browser;
try {
  const launch = await launchFixtureBrowser(fixture.bootstrapUrl, { clearStorage: false });
  browser = launch.browser;
  const { page, context, collectors } = launch;
  page.setDefaultTimeout(7000);
  const { apiOrigin } = await seedFixtureProject(
    context,
    fixture.bootstrapUrl,
    fixture.isolatedProjectPath,
  );
  for (const file of ['nex-v2.js', 'nex-v2.css', 'nex-v2.html']) {
    const response = await context.request.get(apiOrigin + '/' + file);
    assert.ok(response.ok() && (await response.body()).equals(readFileSync(path.join(dist, file))));
  }
  const marker = 'ProjetoOrquidea721';
  const leaks = [];
  page.on('request', (req) => {
    if (req.url().includes(marker) || req.postData()?.includes(marker)) leaks.push(req.method());
  });
  const notes = page.locator('[data-nex-notes]');
  const note = (name) => notes.locator('[data-note-' + name + ']');
  async function open() {
    await page.goto(apiOrigin + '/nex-v2.html', { waitUntil: 'networkidle' });
    await page.locator('[data-nex-ready] button:not([data-wails-draggable])').click();
    await page.locator('[data-nex-tab="attention"]').click();
    await notes.locator('summary').click();
  }
  await open();
  await notes.locator('[data-note-scope]').waitFor();
  await note('enable').click();
  await note('new').click();
  await note('text').fill(marker + ' · Revisar proposta até sexta');
  await note('origin').fill('Reunião local');
  await note('reminder').fill('2031-05-12T11:30');
  await note('save').click();
  await note('item').waitFor();
  await open();
  await page.keyboard.press('Control+Shift+f');
  assert.ok(await note('search').evaluate((el) => el === document.activeElement));
  await note('search').fill('inexistente');
  await note('item').waitFor({ state: 'detached' });
  await note('search').fill('orquidea');
  await note('item').waitFor();
  await page.evaluate(() => {
    Object.defineProperty(navigator, 'clipboard', {
      value: {
        async writeText(text) {
          window.copiedNote = text;
        },
      },
    });
  });
  await note('copy').click();
  assert.equal(
    await page.evaluate(() => window.copiedNote),
    marker + ' · Revisar proposta até sexta',
  );
  const reminder = notes.locator('time');
  const original = Date.parse(await reminder.getAttribute('datetime'));
  await note('snooze').click();
  await notes
    .locator('time[datetime="' + new Date(original + 3600000).toISOString() + '"]')
    .waitFor();
  await note('check').click();
  await notes.locator('[data-note-check]:checked').waitFor();
  await note('check').click();
  await notes.locator('[data-note-check]:not(:checked)').waitFor();
  await note('open').click();
  assert.ok((await note('text').inputValue()).includes(marker));
  await note('text').fill(marker + ' · Revisão final');
  await note('save').click();
  await note('item').waitFor();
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
    await notes.evaluate((el) => el.scrollIntoView({ block: 'start' }));
    assert.ok(
      await notes.evaluate((el) => el.scrollWidth <= el.clientWidth + 1),
      'Overflow at ' + width,
    );
    await page.screenshot({ path: path.join(out, 'notes-' + width + '.png') });
  }
  async function privacy() {
    await page.locator('[data-nex-panel-settings]').click();
    await page.locator('[data-nex-toggle="privacy-mode"]').click();
    await page.locator('[data-nex-settings-close]').click();
    await page.locator('[data-nex-tab="attention"]').click();
  }
  await privacy();
  await notes.waitFor({ state: 'detached' });
  assert.ok(!(await page.locator('body').innerText()).includes(marker));
  await privacy();
  await notes.locator('summary').click();
  assert.ok((await note('item').innerText()).includes('Revisão final'));
  await note('delete').click();
  await note('confirm').click();
  await note('item').waitFor({ state: 'detached' });
  await note('revoke').click();
  await note('confirm').click();
  await note('enable').waitFor();
  assert.equal(
    await page.evaluate(() =>
      Object.keys(localStorage).some((k) => k.startsWith('nexus:nex:notes:v1:')),
    ),
    false,
  );
  assert.deepEqual(leaks, []);
  assert.deepEqual(collectors.pageErrors, []);
  assert.deepEqual(collectors.consoleErrors, []);
  assert.deepEqual(meaningfulFixtureRequestFailures(collectors.requestFailures), []);
  console.log('PASS local notes, privacy, reload, deletion, eight viewports');
} finally {
  await browser?.close();
  await terminateProcess(fixture.server);
}
