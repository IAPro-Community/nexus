#!/usr/bin/env node
// All prompts, quotes, provider replies and clipboard writes remain in this local fixture.
import assert from 'node:assert/strict';
import { randomUUID } from 'node:crypto';
import { mkdirSync, mkdtempSync, readFileSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import {
  launchFixtureBrowser,
  meaningfulFixtureRequestFailures,
  seedFixtureProject,
  startFixtureServer,
  terminateProcess,
} from './e2e-fixture.mjs';

const dist = process.env.NEXUS_E2E_DIST_DIR || fileURLToPath(new URL('../dist/', import.meta.url));
const out = process.env.NEXUS_E2E_ARTIFACTS_DIR || mkdtempSync(path.join(tmpdir(), 'nex-writing-'));
mkdirSync(out, { recursive: true });
const { server, bootstrapUrl, isolatedProjectPath } = await startFixtureServer();
let browser;
try {
  const fixture = await launchFixtureBrowser(bootstrapUrl, { blockServiceWorkers: true });
  browser = fixture.browser;
  const { page, context, collectors } = fixture;
  const { apiOrigin } = await seedFixtureProject(context, bootstrapUrl, isolatedProjectPath);
  for (const key of ['nex-v2.js', 'nex-v2.html', 'nex-v2.css']) {
    const served = await (await context.request.get(apiOrigin + '/' + key)).body();
    assert.ok(served.equals(readFileSync(path.join(dist, key))), key + ' mismatches web/dist');
  }
  const original = 'Reunião de terça adiada para quinta, às 14h. Confirme sua presença.';
  const translated =
    'Tuesday’s meeting has been moved to Thursday at 2 p.m. Please confirm your attendance.';
  const calls = [];
  const unauthorized = [];
  const token = randomUUID();
  const target = { writing_destination: 'review.example.test', writing_binding: 'e'.repeat(64) };
  const estimate = {
    provider: 'http',
    profile: 'alternativo',
    model: 'exemplo',
    fallback: true,
    source: 'provider_history',
    estimated_microusd: 1500,
    samples: 3,
  };
  await page.addInitScript(() => {
    window.written = [];
    Object.defineProperty(navigator, 'clipboard', {
      value: { writeText: async (text) => window.written.push(text) },
    });
  });
  await page.route('**/*', async (route) => {
    const request = route.request();
    const url = new URL(request.url());
    if (
      url.origin !== apiOrigin ||
      (url.pathname !== '/api/v1/nex/writing' &&
        (url.pathname.endsWith('/assistant') || request.postData()?.includes(original)))
    ) {
      unauthorized.push(url.pathname);
      return route.abort();
    }
    if (url.pathname !== '/api/v1/nex/writing') return route.continue();
    const body = request.postDataJSON();
    calls.push(body);
    if (body.cost_preview)
      return route.fulfill({ status: 200, json: { ...target, cost_estimate: estimate } });
    if (!body.cost_confirmation_token)
      return route.fulfill({
        status: 402,
        json: {
          error: 'spend_confirmation_required',
          cost_estimate: estimate,
          cost_confirmation: { token, expires_at: new Date(Date.now() + 120000).toISOString() },
        },
      });
    return route.fulfill({ status: 200, json: { source: 'configured_model', answer: translated } });
  });
  const reports = [];
  async function capture(kind, selector) {
    const panel = page.locator(selector);
    await panel.waitFor({ timeout: 6000 });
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
      await page.evaluate(
        () =>
          new Promise((resolve) =>
            requestAnimationFrame(() => requestAnimationFrame(() => resolve())),
          ),
      );
      const row = await panel.evaluate((el) => {
        const columns = el.querySelector('[data-nex-writing-columns]');
        const rect = el.getBoundingClientRect();
        return {
          width: window.innerWidth,
          overflow: Math.max(
            ...[document.documentElement, el, ...el.querySelectorAll('div')].map(
              (node) => node.scrollWidth - node.clientWidth,
            ),
          ),
          visible:
            rect.left >= 0 &&
            rect.right <= window.innerWidth + 1 &&
            rect.top >= 0 &&
            rect.bottom <= window.innerHeight + 1,
          columns: columns ? getComputedStyle(columns).gridTemplateColumns.split(' ').length : 0,
        };
      });
      await page.screenshot({ path: path.join(out, kind + '-' + width + '.png') });
      assert.equal(row.overflow, 0, kind + ' overflow ' + width);
      assert.ok(row.visible, kind + ' visibility ' + width);
      if (kind === 'result')
        assert.equal(row.columns, width === 320 ? 1 : 2, 'columns at ' + width);
      reports.push({ kind, ...row });
    }
  }
  await page.goto(apiOrigin + '/nex-v2.html', { waitUntil: 'networkidle' });
  await page.locator('[data-nex-ready] button:not([data-wails-draggable])').click();
  await page.locator('[data-nex-tab="chat"]').click();
  const input = page.locator('[data-nex-chat-input]');
  const open = page.locator('[data-nex-writing-open]');
  const editor = page.locator('[data-nex-writing-input]');
  const submit = page.locator('[data-nex-writing-submit]');
  await input.fill(original);
  await capture('chat', '[data-nex-chat]');
  await open.click();
  assert.equal(await editor.inputValue(), original);
  await page.locator('[data-nex-writing-option="task"]').selectOption('translate');
  await page.locator('[data-nex-writing-option="tone"]').selectOption('friendly');
  await page.locator('[data-nex-writing-option="target"]').selectOption('en');
  await capture('editor', '[data-nex-writing]');
  assert.equal(calls.length, 0);
  await submit.click();
  await page.getByText('http · alternativo · exemplo').waitFor();
  await page.getByText(target.writing_destination).waitFor();
  assert.equal(await page.getByText(target.writing_binding).count(), 0);
  assert.equal(calls.length, 1);
  assert.deepEqual(calls[0], { project_id: calls[0].project_id, cost_preview: true });
  await capture('preview', '[data-nex-writing]');
  await submit.press('Enter');
  await page.locator('[data-nex-cost-review]').waitFor();
  assert.equal(calls.length, 3);
  assert.deepEqual(calls[1], { ...calls[0], writing_binding: target.writing_binding });
  assert.match(calls[2].message, /^\[NEX-WRITING\]\nTraduzir.*Cordial.*Inglês/);
  assert.ok(calls[2].message.endsWith(original));
  assert.deepEqual(calls[2].history, []);
  assert.equal(calls[2].persist, false);
  assert.equal(calls[2].include_project_context, false);
  assert.equal(calls[2].writing_provider, estimate.provider);
  assert.equal(calls[2].writing_binding, target.writing_binding);
  assert.equal(calls[2].writing_profile, estimate.profile);
  assert.equal(calls[2].writing_model, estimate.model);
  assert.equal(calls[2].cost_confirmation_token, undefined);
  await page.locator('[data-nex-cost-confirm]').click();
  await page.getByText(translated, { exact: true }).waitFor();
  await capture('result', '[data-nex-writing]');
  assert.equal(calls.length, 4);
  assert.deepEqual(calls[3], { ...calls[2], cost_confirmation_token: token });
  assert.deepEqual(await page.evaluate(() => window.written), []);
  await page.locator('[data-nex-chat-copy]').click();
  assert.deepEqual(await page.evaluate(() => window.written), [translated]);
  await page.locator('[data-nex-writing-back]').press('Escape');
  assert.equal(await input.inputValue(), original);
  assert.equal(await open.evaluate((el) => el === document.activeElement), true);
  assert.deepEqual(unauthorized, []);
  assert.deepEqual(collectors.pageErrors, []);
  assert.deepEqual(meaningfulFixtureRequestFailures(collectors.requestFailures), []);
  const challenge = (e) => e.includes('/api/v1/nex/writing') && /\b402\b/.test(e);
  assert.equal(collectors.responses.filter(challenge).length, 1);
  assert.deepEqual(
    collectors.consoleErrors.filter((e) => !challenge(e)),
    [],
  );
  writeFileSync(
    path.join(out, 'summary.json'),
    JSON.stringify(
      {
        provider: 'intercepted fixture',
        draftPreserved: true,
        postCount: calls.length,
        previewContainsText: false,
        approvals: 1,
        clipboard: 'simulated',
        checks: reports,
      },
      null,
      2,
    ) + '\n',
  );
  console.log('PASS', reports.length, 'screens', out);
} finally {
  await browser?.close().catch(() => {});
  await terminateProcess(server);
}
