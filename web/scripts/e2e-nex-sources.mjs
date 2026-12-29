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
  page.setDefaultTimeout(15000);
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
  const panel = page.locator('[data-nex-sources]');
  const search = panel.locator('input[type=search]');
  const files = panel.locator('input[type=file]');
  const compare = panel.locator('[data-source-comparison]');
  const packet = (name, content) => ({
    name,
    mimeType: 'text/plain',
    buffer: Buffer.from(content),
  });
  await page.goto(apiOrigin + '/nex-v2.html', { waitUntil: 'networkidle' });
  await page.locator('[data-nex-ready] button:not([data-wails-draggable])').click();
  await page.locator('[data-nex-tab="attention"]').click();
  await page.locator('[data-nex-routines]').waitFor();
  if (!process.env.NEX_BASELINE) {
    await panel.waitFor();
    await page.keyboard.press('Control+k');
    await search.waitFor();
    assert.ok(await search.evaluate((el) => el === document.activeElement));
    await files.nth(0).setInputFiles(packet('preços.csv', 'Item;Valor\nCafé;12,50\nChá;7,50'));
    await panel.locator('[data-source-totals]').waitFor();
    assert.match(await panel.locator('[data-source-totals]').innerText(), /20/);
    await files.nth(1).setInputFiles({
      name: 'proposta.pdf',
      mimeType: 'application/pdf',
      buffer: readFileSync(new URL('./fixtures/nex-source.pdf', import.meta.url)),
    });
    await compare.waitFor();
    assert.match(await panel.locator('[data-source-file="1"]').innerText(), /Proposta A/);
    assert.match(
      await panel.locator('[data-source-file="1"]').innerText(),
      /ilegível|unreadable|ilegible/i,
    );
    await files
      .nth(0)
      .setInputFiles(packet('oferta-a.txt', marker + ' https://example.invalid/a\nPrazo 30 dias'));
    await files
      .nth(1)
      .setInputFiles(packet('oferta-b.txt', 'Prazo 45 dias\n<script>alert(1)</script>'));
    await panel.getByText('Prazo 45 dias', { exact: true }).first().waitFor();
    await search.fill('Prazo');
    assert.match(await compare.innerText(), /diferen|differ|difier/i);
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
    if (!process.env.NEX_BASELINE) {
      await compare.evaluate((el) => el.scrollIntoView({ block: 'start' }));
      assert.ok(
        await panel.evaluate((el) => el.scrollWidth <= el.clientWidth + 1),
        'overflow ' + width,
      );
    }
    await page.screenshot({ path: path.join(out, 'sources-' + width + '.png') });
  }
  if (!process.env.NEX_BASELINE) {
    await search.fill(marker);
    assert.match(await compare.innerText(), /faltam|lacks|faltan/i);
    const excerpt = panel.locator('td summary').first();
    await excerpt.click();
    assert.ok(
      (await panel.locator('td p').first().innerText()).includes('https://example.invalid/a'),
    );
    assert.equal(await panel.locator('a, script').count(), 0);
    await panel.locator('[data-source-remove="0"]').click();
    await compare.waitFor({ state: 'detached' });
    assert.ok(!(await panel.innerText()).includes(marker));
    await panel.locator('[data-source-clear]').click();
    await panel.locator('summary').first().click();
    assert.equal(await search.inputValue(), '');
    assert.equal(await panel.locator('[data-source-file]').count(), 0);
    // A source must disappear immediately when its owner revokes access.
    const notes = page.locator('[data-nex-notes]');
    await notes.locator('summary').click();
    await notes.locator('[data-note-enable]').click();
    await notes.locator('[data-note-new]').click();
    await notes.locator('[data-note-text]').fill(marker);
    await notes.locator('[data-note-save]').click();
    await notes.locator('[data-note-item]').waitFor();
    await search.fill(marker);
    assert.ok(!(await panel.innerText()).includes(marker));
    await panel.locator('[data-source-notes]').check();
    await panel.locator('td summary').filter({ hasText: marker }).waitFor();
    await notes.locator('[data-note-revoke]').click();
    await notes.locator('[data-note-confirm]').click();
    await panel.locator('td summary').filter({ hasText: marker }).waitFor({ state: 'detached' });
    assert.ok(!(await panel.innerText()).includes(marker));
    await panel.locator('[data-source-notes]').uncheck();
    await search.fill('');
    const projects = panel.locator('[data-source-projects]');
    await projects.check();
    await panel.locator('td summary').first().waitFor();
    await projects.uncheck();
    await panel.locator('table').waitFor({ state: 'detached' });
    await files.first().setInputFiles(packet('discard.txt', marker));
    await panel.locator('[data-source-file]').waitFor();
    await panel.locator('summary').first().click();
    await panel.locator('[data-source-file]').waitFor({ state: 'detached' });
    await panel.locator('summary').first().click();
    assert.ok(!(await panel.innerText()).includes(marker));
  }
  assert.deepEqual(leaks, []);
  assert.deepEqual(collectors.pageErrors, []);
  assert.deepEqual(collectors.consoleErrors, []);
  assert.deepEqual(meaningfulFixtureRequestFailures(collectors.requestFailures), []);
  console.log('PASS sources', out);
} finally {
  await browser?.close();
  await terminateProcess(fixture.server);
}
