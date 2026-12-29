import assert from 'node:assert/strict';
import { Buffer } from 'node:buffer';
import console from 'node:console';
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import path from 'node:path';
import process from 'node:process';
import { URL } from 'node:url';
import {
  startFixtureServer,
  launchFixtureBrowser,
  seedFixtureProject,
  terminateProcess,
  meaningfulFixtureRequestFailures,
} from './e2e-fixture.mjs';

const out = process.env.NEXUS_E2E_ARTIFACTS_DIR;
const dist = process.env.NEXUS_E2E_DIST_DIR;
const baseline = process.env.NEX_BASELINE === '1';
assert.ok(out && dist);
assert.ok(!process.env.NEXUS_E2E_DATA_DIR && !process.env.NEXUS_E2E_PROJECT_PATH);
mkdirSync(out, { recursive: true });
const fixture = await startFixtureServer();
let browser;
try {
  const launch = await launchFixtureBrowser(fixture.bootstrapUrl, {
    clearStorage: false,
    blockServiceWorkers: true,
  });
  browser = launch.browser;
  const { page, context, collectors } = launch;
  page.setDefaultTimeout(10000);
  const { project, apiOrigin } = await seedFixtureProject(
    context,
    fixture.bootstrapUrl,
    fixture.isolatedProjectPath,
  );
  for (const file of ['nex-v2.js', 'nex-v2.css', 'nex-v2.html']) {
    const response = await context.request.get(apiOrigin + '/' + file);
    assert.ok(
      response.ok() && (await response.body()).equals(readFileSync(path.join(dist, file))),
      file,
    );
  }
  const id = 'a'.repeat(32);
  const title = 'Guia de entregas';
  const url = 'https://docs.example.org/entregas/prazos';
  const term = 'Orquidea721';
  const webMarker = 'AmostraBrowser1984';
  const fileMarker = 'AmostraLocal1267';
  const events = [];
  const blocked = [];
  let pending;
  await page.route('**/*', async (route) => {
    const req = route.request();
    const target = new URL(req.url());
    if (
      target.origin !== apiOrigin ||
      [url, term, webMarker, fileMarker].some(
        (value) => req.url().includes(value) || req.postData()?.includes(value),
      )
    ) {
      blocked.push(req.method());
      await route.abort();
      return;
    }
    await route.continue();
  });
  // Stub only the research exchange. The browser session, API auth, project
  // selection and HUD assets use the isolated local Core.
  await page.route(apiOrigin + '/api/v1/nex/research', async (route) => {
    const req = route.request();
    assert.equal(req.method(), 'POST');
    assert.ok(req.headers()['x-csrf-token']);
    const body = req.postDataJSON();
    const { operation } = body;
    const expected = { operation, project_id: project.id };
    if (operation !== 'list') expected.browser_id = id;
    if (operation === 'cancel' || operation === 'read') {
      assert.ok(pending);
      expected.ticket = pending;
      pending = undefined;
    }
    assert.deepEqual(body, expected);
    events.push(operation);
    switch (operation) {
      case 'list':
        return route.fulfill({ json: { sessions: [id] } });
      case 'preview':
        assert.equal(pending, undefined);
        pending = 'fixture-' + events.length;
        return route.fulfill({ json: { title, url, ticket: pending } });
      case 'cancel':
        return route.fulfill({ json: { canceled: true } });
      case 'read':
        return route.fulfill({
          json: {
            title,
            url,
            text: term + ' · Prazo 30 dias\n' + webMarker + ' <script>alert(1)</script>',
            untrusted: true,
            truncated: true,
            captured_at: '2026-12-01T10:00:00Z',
          },
        });
      default:
        assert.fail('Unknown operation');
    }
  });
  const panel = page.locator('[data-nex-sources]');
  const search = panel.locator('input[type=search]');
  const picker = panel.locator('[data-tour="nex-research"]');
  const preview = panel.locator('[data-research="preview"]');
  const compare = panel.locator('[data-source-comparison]');
  const shots = [];
  async function capture(name, focus) {
    for (const [width, height] of [
      [320, 568],
      [390, 844],
      [768, 1024],
      [1024, 768],
      [1280, 800],
      [1440, 900],
    ]) {
      await page.setViewportSize({ width, height });
      await focus.evaluate((el) => el.scrollIntoView({ block: 'start' }));
      await page.evaluate(() => globalThis.document.fonts.ready);
      const dims = await focus.evaluate((el) => ({
        contentWidth: el.clientWidth,
        scroll: el.scrollWidth,
        controls: [...el.querySelectorAll('button')].map((b) => b.getBoundingClientRect().height),
      }));
      assert.ok(
        await panel.evaluate((el) => el.scrollWidth <= el.clientWidth + 1),
        name + ' panel overflow ' + width,
      );
      assert.ok(dims.scroll <= dims.contentWidth + 1, name + ' overflow ' + width);
      const file = name + '-' + width + '.png';
      await page.screenshot({ path: path.join(out, file) });
      shots.push({ file, width, height, ...dims });
    }
  }
  async function inspect() {
    await picker.first().click();
    const projects = panel.locator('[data-research="projects"]');
    const sessions = panel.locator('[data-research="sessions"]');
    await projects.or(sessions).waitFor();
    if (await projects.isVisible()) await projects.getByText(project.name, { exact: true }).click();
    await sessions.locator('button').first().click();
    await preview.waitFor();
    const content = await preview.innerText();
    assert.ok(content.includes(url) && !content.includes(title) && !content.includes(webMarker));
    assert.match(content, /isolad|isolated|aislad/i);
    assert.match(content, /ler uma vez|read once|leer una vez/i);
    assert.equal(await panel.locator('[data-source-file]').count(), 0);
  }
  const sourceChunk = page.waitForResponse((r) => {
    const asset = new URL(r.url());
    return (
      asset.origin === apiOrigin &&
      /^\/chunks\/NexSourceSearch-[A-Z0-9]+\.js$/i.test(asset.pathname)
    );
  });
  await page.goto(apiOrigin + '/nex-v2.html', { waitUntil: 'networkidle' });
  await page.locator('[data-nex-ready] button:not([data-wails-draggable])').click();
  await page.locator('[data-nex-tab="attention"]').click();
  await panel.waitFor();
  const chunk = await sourceChunk;
  const chunkName = new URL(chunk.url()).pathname.slice(1);
  assert.ok(chunk.ok() && (await chunk.body()).equals(readFileSync(path.join(dist, chunkName))));
  await page.keyboard.press('Control+k');
  await search.waitFor();
  assert.ok(await search.evaluate((el) => el === globalThis.document.activeElement));
  if (baseline) {
    assert.equal(await picker.count(), 0);
    await capture('before', panel);
    assert.deepEqual(events, []);
  } else {
    await inspect();
    assert.deepEqual(events, ['list', 'preview']);
    const cancelled = page.waitForResponse(
      (r) =>
        r.url() === apiOrigin + '/api/v1/nex/research' &&
        r.request().postDataJSON().operation === 'cancel',
    );
    await preview.getByRole('button', { name: /^cancel(ar)?$/i }).click();
    await cancelled;
    await preview.waitFor({ state: 'detached' });
    assert.deepEqual(events, ['list', 'preview', 'cancel']);
    assert.equal(await panel.locator('[data-source-file]').count(), 0);
    await inspect();
    await capture('preview', preview);
    const read = preview.getByRole('button', { name: /ler uma vez|read once|leer una vez/i });
    await read.focus();
    await page.keyboard.press('Enter');
    const article = panel.locator('[data-source-file="0"]');
    await article.waitFor();
    assert.match(await article.innerText(), /texto parcial|partial text/i);
    assert.ok((await article.innerText()).includes(url));
    await panel
      .locator('input[type=file]')
      .nth(1)
      .setInputFiles({
        name: 'oferta.txt',
        mimeType: 'text/plain',
        buffer: Buffer.from(term + ' · Prazo 45 dias\n' + fileMarker),
      });
    await compare.waitFor();
    await search.fill(term);
    const text = await compare.innerText();
    assert.ok(
      text.includes('30 dias') &&
        text.includes('45 dias') &&
        text.includes(title) &&
        text.includes('oferta.txt'),
    );
    assert.match(text, /diferen|differ|difier/i);
    await capture('comparison', compare);
    await search.fill(webMarker);
    await article.locator('td summary').filter({ hasText: webMarker }).click();
    assert.ok((await article.innerText()).includes('<script>alert(1)</script>'));
    assert.equal(await panel.locator('a,script').count(), 0);
    assert.ok(
      await page.evaluate(
        (markers) => {
          const stored = JSON.stringify([globalThis.localStorage, globalThis.sessionStorage]);
          return markers.every((marker) => !stored.includes(marker));
        },
        [url, term, fileMarker, webMarker],
      ),
    );
    await panel.locator('[data-source-clear]').click();
    await panel.locator('summary').first().click();
    assert.equal(await search.inputValue(), '');
    assert.equal(
      await panel.locator('[data-source-file],[data-source-comparison],[data-research]').count(),
      0,
    );
    assert.equal(await picker.count(), 2);
    assert.ok(!(await panel.innerText()).includes(title));
    assert.deepEqual(events, ['list', 'preview', 'cancel', 'list', 'preview', 'read']);
    assert.equal(pending, undefined);
  }
  assert.deepEqual(blocked, []);
  assert.deepEqual(collectors.pageErrors, []);
  assert.deepEqual(collectors.consoleErrors, []);
  assert.deepEqual(meaningfulFixtureRequestFailures(collectors.requestFailures), []);
  writeFileSync(
    path.join(out, 'report.json'),
    JSON.stringify(
      { baseline, researchAPI: 'fixture', chunkName, events, blocked, shots },
      null,
      2,
    ) + '\n',
  );
  if (!baseline) {
    for (const shot of shots) {
      assert.ok(
        shot.controls.every((h) => h >= (shot.width <= 820 ? 44 : 32)),
        'Button height ' + JSON.stringify(shot),
      );
    }
  }
  console.log('PASS research', out);
} finally {
  await browser?.close();
  await terminateProcess(fixture.server);
}
