#!/usr/bin/env node
// Run with an isolated Nexus binary. Only the assistant POST is simulated:
// no provider runs, and no personal preferences or credentials are used.
import assert from 'node:assert/strict';
import { randomUUID } from 'node:crypto';
import { mkdirSync, mkdtempSync, writeFileSync, readFileSync } from 'node:fs';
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
const out = process.env.NEXUS_E2E_ARTIFACTS_DIR || mkdtempSync(path.join(tmpdir(), 'nex-cost-'));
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
  const calls = [];
  let currentToken;
  const reports = [];
  const question = 'Explique as opções de revisão deste projeto.';
  await page.route(
    (url) => url.pathname === '/api/v1/nex/assistant',
    async (route) => {
      if (route.request().method() !== 'POST') return route.continue();
      const body = route.request().postDataJSON();
      calls.push(body);
      if (!body.cost_confirmation_token) {
        currentToken = randomUUID();
        const known = calls.length === 1;
        return route.fulfill({
          status: 402,
          json: {
            error: 'spend_confirmation_required',
            cost_estimate: {
              provider: 'codex',
              profile: 'alternativo',
              model: 'exemplo',
              fallback: true,
              source: known ? 'provider_history' : 'unknown',
              estimated_microusd: known ? 1500 : undefined,
              samples: known ? 3 : 0,
            },
            cost_confirmation: {
              token: currentToken,
              expires_at: new Date(Date.now() + 120000).toISOString(),
            },
          },
        });
      }
      return route.fulfill({
        status: 200,
        json: { answer: 'Resposta de teste local.', source: 'configured_model', user_sequence: 1 },
      });
    },
  );
  await page.setViewportSize({ width: 320, height: 568 });
  await page.goto(apiOrigin + '/nex-v2.html', { waitUntil: 'networkidle' });
  await page.locator('[data-nex-ready] button:not([data-wails-draggable])').click();
  await page.locator('[data-nex-tab="chat"]').click();
  const review = page.locator('[data-nex-cost-review]');
  const confirm = page.locator('[data-nex-cost-confirm]');
  const cancel = page.locator('[data-nex-cost-cancel]');
  const input = page.locator('[data-nex-chat-input]');
  await input.fill(question);
  await page.locator('[data-nex-chat-send]').click();
  for (const kind of ['estimate', 'unknown']) {
    await review.waitFor({ timeout: 6000 });
    assert.equal(await cancel.evaluate((el) => el === document.activeElement), true);
    const text = await review.innerText();
    assert.ok(text.includes(kind === 'estimate' ? '0,0015' : 'desconhecido'));
    assert.ok(!text.includes(currentToken));
    assert.ok(text.includes('alternativo') && text.includes('exemplo') && text.includes(question));
    assert.ok(
      !calls.some((body) => body.cost_confirmation_token),
      'A request was approved without a click',
    );
    assert.equal(calls.length, kind === 'estimate' ? 1 : 2);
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
      const row = await review.evaluate((el) => {
        const panel = el.closest('[data-nex-panel]');
        const buttons = Array.from(el.querySelectorAll('button'));
        const ok =
          buttons.length === 2 &&
          buttons.every((b) => {
            const r = b.getBoundingClientRect();
            return (
              r.width > 0 &&
              r.height > 0 &&
              r.left >= 0 &&
              r.top >= 0 &&
              r.right <= innerWidth &&
              r.bottom <= innerHeight
            );
          });
        return {
          width: innerWidth,
          height: innerHeight,
          overflow: Math.max(
            ...[document.documentElement, panel, el].map((x) => x.scrollWidth - x.clientWidth),
          ),
          visible: ok,
        };
      });
      await page.screenshot({ path: path.join(out, kind + '-' + width + '.png') });
      assert.equal(row.overflow, 0);
      assert.ok(row.visible);
      reports.push({ kind, ...row });
    }
    if (kind === 'estimate') {
      await cancel.press('Escape');
      await input.waitFor();
      assert.equal(await input.inputValue(), question);
      assert.equal(await input.evaluate((el) => el === document.activeElement), true);
      assert.equal(calls.length, 1);
      await page.locator('[data-nex-chat-send]').click();
    }
  }
  await confirm.press('Enter');
  await page.getByText('Resposta de teste local.').waitFor({ timeout: 5000 });
  assert.equal(calls.length, 3);
  assert.ok(calls[1].request_id);
  assert.deepEqual(calls[2], { ...calls[1], cost_confirmation_token: currentToken });
  assert.deepEqual(collectors.pageErrors, []);
  assert.deepEqual(meaningfulFixtureRequestFailures(collectors.requestFailures), []);
  // Both cost reviews are deliberate HTTP 402 responses.
  const expectedReview = (e) => e.includes('/api/v1/nex/assistant') && /\b402\b/.test(e);
  assert.equal(collectors.responses.filter(expectedReview).length, 2);
  assert.deepEqual(
    collectors.consoleErrors.filter((error) => !expectedReview(error)),
    [],
  );
  const approvals = calls.filter((body) => body.cost_confirmation_token).length;
  assert.equal(approvals, 1);
  const summary = {
    provider: 'intercepted local fixture',
    postCount: calls.length,
    explicitApprovals: approvals,
    duplicateApprovals: approvals - 1,
    draftPreserved: true,
    requestIdPreserved: true,
    pageErrors: 0,
    checks: reports,
  };
  writeFileSync(path.join(out, 'summary.json'), JSON.stringify(summary, null, 2) + '\n');
  console.log('PASS', reports.length, 'screens', out);
} finally {
  await browser?.close().catch(() => {});
  await terminateProcess(server);
}
