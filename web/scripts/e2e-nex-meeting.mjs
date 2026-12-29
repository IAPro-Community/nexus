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
  const marker = 'OrquideaD06280';
  const leaks = [];
  await context.route('**/*', async (route) => {
    const request = route.request();
    if (
      request.url().includes(marker) ||
      request.postData()?.includes(marker) ||
      new URL(request.url()).origin !== apiOrigin
    ) {
      leaks.push(request.method());
      await route.abort();
    } else await route.continue();
  });
  const notes = page.locator('[data-nex-notes]');
  const note = (name) => notes.locator('[data-note-' + name + ']');
  const meeting = (name) => notes.locator('[data-meeting-' + name + ']');
  const snapshot = () =>
    page.evaluate(() =>
      Object.keys(localStorage)
        .filter((k) => k.startsWith('nexus:nex:notes:v1:'))
        .map((k) => localStorage.getItem(k)),
    );
  const agenda = (title) => ({
    name: 'agenda.ics',
    mimeType: 'text/calendar',
    buffer: Buffer.from(
      [
        'BEGIN:VCALENDAR',
        'VERSION:2.0',
        'BEGIN:VEVENT',
        'DTSTART;TZID=America/Cuiaba:20310430T110000',
        'SUMMARY:' + title,
        'DESCRIPTION:https://example.invalid/' + marker,
        'ATTACH:https://example.invalid/' + marker,
        'BEGIN:VALARM',
        'ACTION:EMAIL',
        'END:VALARM',
        'END:VEVENT',
        'BEGIN:VEVENT',
        'SUMMARY:Recorrente',
        'DTSTART:20310501T100000Z',
        'RRULE:FREQ=DAILY',
        'END:VEVENT',
        'END:VCALENDAR',
      ].join('\r\n'),
    ),
  });
  async function open() {
    await page.goto(apiOrigin + '/nex-v2.html', { waitUntil: 'networkidle' });
    await page.locator('[data-nex-ready] button:not([data-wails-draggable])').click();
    await page.locator('[data-nex-tab="attention"]').click();
    await notes.locator('summary').click();
    await note('scope').waitFor();
  }
  async function capture(stage, target) {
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
      await target.evaluate((el) => el.scrollIntoView({ block: 'start' }));
      assert.ok(
        await notes.evaluate((el) => el.scrollWidth <= el.clientWidth + 1),
        'overflow ' + stage + ' ' + width,
      );
      await page.screenshot({ path: path.join(out, 'meeting-' + stage + '-' + width + '.png') });
    }
  }
  await open();
  assert.equal(await meeting('open').count(), 0);
  await note('enable').click();
  await meeting('open').focus();
  await page.keyboard.press('Enter');
  await meeting('file').setInputFiles({ ...agenda('bad'), buffer: Buffer.from('not a calendar') });
  await meeting('panel').locator('[role=alert]').waitFor();
  await meeting('file').setInputFiles(agenda('Revisão de custos'));
  await meeting('event').waitFor();
  assert.equal(await meeting('event').count(), 1);
  assert.ok(!(await meeting('panel').innerText()).includes(marker));
  await meeting('event').check();
  await capture('calendar', meeting('clear'));
  await meeting('clear').click();
  assert.equal(await meeting('event').count(), 0);
  await meeting('file').setInputFiles(agenda('Revisão de custos'));
  await meeting('event').check();
  await meeting('notes').fill('Preparar resumo | Ana | 2031-05-12 11:30\n' + marker);
  await meeting('prepare').click();
  await meeting('review').waitFor();
  assert.ok(await meeting('review').isDisabled());
  assert.equal(await meeting('select').count(), 2);
  await meeting('select').first().check();
  await meeting('owner').first().fill('Lia');
  await meeting('decision').first().fill('Conferir custos');
  await meeting('deadline').first().fill('2031-05-14T12:00');
  await capture('edit', meeting('select').first());
  await meeting('review').click();
  await meeting('confirm').waitFor();
  assert.equal(await meeting('preview').count(), 1);
  assert.ok((await meeting('preview').innerText()).includes('Lia'));
  assert.ok(await meeting('confirm').isDisabled());
  assert.deepEqual(await snapshot(), ['[]']);
  await meeting('consent').check();
  await meeting('back').click();
  await meeting('review').click();
  assert.ok(await meeting('confirm').isDisabled());
  await capture('review', meeting('panel'));
  await meeting('consent').check();
  await meeting('confirm').focus();
  await page.keyboard.press('Enter');
  await note('item').waitFor();
  const [saved] = await snapshot();
  assert.equal(JSON.parse(saved).length, 1);
  assert.ok(
    saved.includes('Conferir custos') &&
      saved.includes('Revisão de custos') &&
      saved.includes('Lia'),
  );
  assert.ok(
    !saved.includes(marker) && !saved.includes('Ana') && !saved.includes('example.invalid'),
  );
  assert.equal(
    JSON.parse(saved)[0].reminder,
    await page.evaluate(() => Date.parse('2031-05-14T12:00')),
  );
  await open();
  await note('item').waitFor();
  await meeting('open').click();
  await meeting('notes').fill(marker);
  await meeting('prepare').click();
  await meeting('select').check();
  await meeting('review').click();
  await meeting('consent').check();
  const other = await context.newPage();
  await other.goto(apiOrigin + '/nex-v2.html');
  await other.evaluate(() => {
    for (const key of Object.keys(localStorage))
      if (key.startsWith('nexus:nex:notes:v1:')) localStorage.removeItem(key);
  });
  await note('enable').waitFor();
  assert.equal(await meeting('confirm').count(), 0);
  assert.deepEqual(await snapshot(), []);
  await other.close();
  assert.deepEqual(leaks, []);
  assert.deepEqual(collectors.pageErrors, []);
  assert.deepEqual(collectors.consoleErrors, []);
  assert.deepEqual(meaningfulFixtureRequestFailures(collectors.requestFailures), []);
  console.log(
    'PASS read-only calendar, editable tasks, explicit selection, review, consent, revocation, eight viewports',
  );
} finally {
  await browser?.close();
  await terminateProcess(fixture.server);
}
