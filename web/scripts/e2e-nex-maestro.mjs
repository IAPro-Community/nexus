#!/usr/bin/env node
// Only the HUD, Core session and conversation belong to the local fixture.
// Everything that could reach Maestro is intercepted before opening the HUD.
import assert from 'node:assert/strict';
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
const out = process.env.NEXUS_E2E_ARTIFACTS_DIR || mkdtempSync(path.join(tmpdir(), 'nex-maestro-'));
mkdirSync(out, { recursive: true });
const { server, bootstrapUrl, isolatedProjectPath } = await startFixtureServer();
let browser;
try {
  const fixture = await launchFixtureBrowser(bootstrapUrl, { blockServiceWorkers: true });
  browser = fixture.browser;
  const { page, context, collectors } = fixture;
  const { apiOrigin, project } = await seedFixtureProject(
    context,
    bootstrapUrl,
    isolatedProjectPath,
  );
  for (const key of ['nex-v2.js', 'nex-v2.html', 'nex-v2.css']) {
    const served = await (await context.request.get(apiOrigin + '/' + key)).body();
    assert.ok(served.equals(readFileSync(path.join(dist, key))), key + ' mismatches web/dist');
  }

  const submissionId = 'submission-123456789abcdef';
  const createdAt = new Date().toISOString();
  const row = {
    schemaVersion: 1,
    owner: 'MAESTRO',
    authority: 'MAESTRO',
    submissionId,
    runId: 'demo-run',
    manifestId: 'demo-manifest',
    resultEvidence: 'RUN_STORE_OBSERVED',
    taskCount: 1,
    providers: ['fixture'],
    createdAt,
    updatedAt: createdAt,
    status: 'DISPATCHED',
  };
  const receipts = [];
  const proposals = [];
  const decisions = [];
  const unexpected = [];
  await page.route('**/api/v1/**', async (route) => {
    const request = route.request();
    const url = new URL(request.url());
    const endpoint = url.pathname;
    if (endpoint === '/api/v1/hud') {
      const response = await route.fetch();
      const payload = await response.json();
      if (payload.state) payload.state.project_id = project.id;
      return route.fulfill({ response, json: payload });
    }
    if (endpoint === '/api/v1/projects' && request.method() === 'GET')
      return route.fulfill({
        json: [{ id: project.id, name: 'Exemplo', maestro_mode: 'ORCHESTRATE' }],
      });
    if (
      endpoint === '/api/v1/projects/' + encodeURIComponent(project.id) + '/maestro/submissions' &&
      request.method() === 'GET'
    )
      return route.fulfill({
        json: {
          schemaVersion: 1,
          owner: 'MAESTRO',
          authority: 'MAESTRO',
          projectId: 'maestro-project',
          delivery: 'SNAPSHOT_POLL',
          replayable: false,
          changed: true,
          cursor: 's1:' + 'a'.repeat(64),
          total: 1,
          limit: 100,
          offset: 0,
          nextOffset: null,
          submissions: [row],
        },
      });
    if (endpoint === '/api/v1/nex/actions' && request.method() === 'GET')
      return route.fulfill({ json: { receipts } });
    if (endpoint === '/api/v1/nex/actions/propose' && request.method() === 'POST') {
      const body = request.postDataJSON();
      proposals.push(body);
      const receipt = {
        receipt_id: 'rcpt-' + String(proposals.length).padStart(16, '0'),
        action_id: body.action_id,
        owner: 'maestro',
        risk: body.action_id === 'read_maestro_submission' ? 'read' : 'mutate',
        status: 'PROPOSED',
        created_at: new Date().toISOString(),
        params: { ...body.params, status: row.status, revision: 'a'.repeat(64) },
      };
      receipts.push(receipt);
      return route.fulfill({ status: 201, json: { receipt } });
    }
    if (endpoint === '/api/v1/nex/actions/confirm' && request.method() === 'POST') {
      const body = request.postDataJSON();
      decisions.push(body);
      const receipt = receipts.find((item) => item.receipt_id === body.receipt_id);
      if (!receipt || receipt.status !== 'PROPOSED') return route.fulfill({ status: 409 });
      receipt.status = !body.approved
        ? 'DENIED'
        : receipt.risk === 'read'
          ? 'EXECUTED'
          : 'APPROVED';
      if (receipt.status === 'EXECUTED') receipt.summary = 'Maestro submission: DISPATCHED';
      return route.fulfill({ json: { receipt } });
    }
    if (
      endpoint.includes('/maestro') ||
      endpoint.startsWith('/api/v1/nex/actions') ||
      endpoint === '/api/v1/nex/assistant'
    ) {
      unexpected.push(endpoint);
      return route.fulfill({ status: 403 });
    }
    return route.continue();
  });

  const checks = [];
  const control = (key) => page.locator('[data-nex-maestro-' + key + ']');
  async function capture(stage, selector) {
    const surface = page.locator(selector);
    await surface.waitFor({ timeout: 6000 });
    for (const [width, height] of [
      [320, 568],
      [768, 1024],
      [1440, 900],
    ]) {
      await page.setViewportSize({ width, height });
      await page.screenshot({ path: path.join(out, stage + '-' + width + '.png') });
      const result = await surface.evaluate((el) => {
        const panel = el.closest('[data-nex-panel]');
        const overflow = Math.max(
          ...[document.documentElement, panel, el, ...el.querySelectorAll('div')].map(
            (item) => item.scrollWidth - item.clientWidth,
          ),
        );
        const visible = [...el.querySelectorAll('button,select,input')].every((button) => {
          const box = button.getBoundingClientRect();
          return (
            [box.top + 2, box.bottom - 2].every((y) =>
              button.contains(document.elementFromPoint(box.left + box.width / 2, y)),
            ) &&
            box.width > 0 &&
            box.height > 0 &&
            box.left >= 0 &&
            box.top >= 0 &&
            box.right <= innerWidth &&
            box.bottom <= innerHeight
          );
        });
        return { overflow, visible };
      });
      assert.equal(result.overflow, 0, stage + ' overflows at ' + width);
      assert.ok(result.visible, stage + ' controls outside viewport at ' + width);
      checks.push({ stage, width, height, ...result });
    }
    await page.setViewportSize({ width: 320, height: 568 });
  }

  await page.setViewportSize({ width: 320, height: 568 });
  await page.goto(apiOrigin + '/nex-v2.html', { waitUntil: 'networkidle' });
  await page.locator('[data-nex-ready] button:not([data-wails-draggable])').click();
  await page.locator('[data-nex-tab="chat"]').click();
  const input = page.locator('[data-nex-chat-input]');
  const draft = 'Analisar o resultado';
  await input.fill(draft);
  await page.locator('[data-nex-receipts-toggle]').click();
  await capture('before', '[data-nex-receipts-panel]');
  await control('open').click({ timeout: 6000 });
  const panel = '[data-nex-maestro-panel]';
  const choose = async () => {
    await control('submission').selectOption(submissionId, { timeout: 6000 });
    assert.ok((await control('panel').innerText()).includes(submissionId));
  };
  await choose();
  await capture('select', panel);
  assert.equal(proposals.length, 0);
  await control('read').click();
  await control('confirm').waitFor({ timeout: 6000 });
  assert.equal(decisions.length, 0);
  await capture('read', panel);
  await control('confirm').press('Enter');
  assert.equal(await control('result').innerText({ timeout: 6000 }), 'Enviada');
  await control('refresh').click();
  await choose();
  await control('cancel').click();
  await control('checked').waitFor({ timeout: 6000 });
  assert.ok(await control('confirm').isDisabled());
  await control('deny').click();
  assert.equal(await control('result').innerText({ timeout: 6000 }), 'Ação recusada');
  await control('refresh').click();
  await choose();
  await control('cancel').click();
  await control('checked').waitFor({ timeout: 6000 });
  assert.ok(await control('confirm').isDisabled());
  await capture('review', panel);
  await control('checked').press('Space');
  assert.ok(await control('confirm').isEnabled());
  assert.equal(decisions.length, 2);
  await control('confirm').press('Enter');
  assert.equal(await control('result').innerText({ timeout: 6000 }), 'Cancelamento solicitado');
  await capture('pending', panel);
  await control('back').press('Escape');
  assert.equal(await input.inputValue(), draft);
  assert.ok(await control('open').evaluate((el) => el === document.activeElement));
  assert.equal(await page.locator('[data-nex-receipt]').count(), 3);
  await capture('after', '[data-nex-receipts-panel]');
  assert.deepEqual(
    proposals,
    ['read_maestro_submission', 'cancel_maestro_submission', 'cancel_maestro_submission'].map(
      (action_id) => ({
        action_id,
        params: { project_id: project.id, submission_id: submissionId },
      }),
    ),
  );
  assert.deepEqual(decisions, [
    { receipt_id: receipts[0].receipt_id, approved: true },
    { receipt_id: receipts[1].receipt_id, approved: false },
    { receipt_id: receipts[2].receipt_id, approved: true, confirm_submission_id: submissionId },
  ]);
  assert.deepEqual(unexpected, []);
  assert.deepEqual(collectors.pageErrors, []);
  assert.deepEqual(collectors.consoleErrors, []);
  assert.deepEqual(meaningfulFixtureRequestFailures(collectors.requestFailures), []);
  const report = {
    maestro: 'intercepted local fixture',
    proposals: proposals.length,
    decisions: decisions.length,
    confirmedCancellationRequests: 1,
    observedCancellations: 0,
    draftPreserved: true,
    checks,
  };
  writeFileSync(path.join(out, 'summary.json'), JSON.stringify(report, null, 2) + '\n');
  console.log('PASS', checks.length, 'screens', out);
} finally {
  await browser?.close().catch(() => {});
  await terminateProcess(server);
}
