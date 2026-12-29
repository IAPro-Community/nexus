#!/usr/bin/env node
import assert from 'node:assert/strict';
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import path from 'node:path';
import {
  launchFixtureBrowser,
  meaningfulFixtureRequestFailures,
  seedFixtureProject,
  startFixtureServer,
  terminateProcess,
} from './e2e-fixture.mjs';

const out = process.env.NEXUS_E2E_ARTIFACTS_DIR;
assert.ok(out, 'Set NEXUS_E2E_ARTIFACTS_DIR to an isolated output directory');
mkdirSync(out, { recursive: true });
const fixture = await startFixtureServer();
let browser;
let page;
try {
  const launch = await launchFixtureBrowser(fixture.bootstrapUrl, { blockServiceWorkers: true });
  ({ browser, page } = launch);
  const { context, collectors } = launch;
  const { apiOrigin, project } = await seedFixtureProject(
    context,
    fixture.bootstrapUrl,
    fixture.isolatedProjectPath,
  );
  const api = apiOrigin + '/api/v1/nex/conversation?project_id=' + encodeURIComponent(project.id);
  const session = await context.request.get(apiOrigin + '/api/v1/session');
  const headers = { 'X-CSRF-Token': (await session.json()).csrf_token };
  const forbidden = await context.request.post(api + '&recovery=true', {
    data: { operation: 'enable', confirmed: true },
  });
  assert.equal(forbidden.status(), 403);
  const send = await context.request.post(apiOrigin + '/api/v1/nex/assistant', {
    headers,
    data: {
      project_id: project.id,
      persist: true,
      message: 'status',
      request_id: 'history-fixture-001',
    },
  });
  assert.equal(send.status(), 200);
  assert.equal((await send.json()).source, 'nexus_snapshot');
  const posts = [];
  const namedReads = new Set();
  page.on('request', (request) => {
    const url = new URL(request.url());
    if (/^\/api\/v1\/nex\/(?:threads\/)?conversation$/.test(url.pathname)) {
      if (request.method() === 'POST')
        posts.push(url.searchParams.has('import') ? 'import' : request.postDataJSON().operation);
      const id = url.searchParams.get('conversation_id');
      if (id && request.method() === 'GET' && url.pathname === '/api/v1/nex/threads/conversation')
        namedReads.add(id);
    }
    if (/^\/api\/v1\/nex\/(?:threads\/)?assistant$/.test(url.pathname))
      posts.push('unexpected model request');
  });
  page.setDefaultTimeout(10000);
  await page.setViewportSize({ width: 768, height: 1024 });
  await page.goto(apiOrigin + '/nex-v2.html', { waitUntil: 'networkidle' });
  await page.locator('[data-nex-ready] button:not([data-wails-draggable])').click();
  await page.locator('[data-nex-tab="chat"]').click();
  const picker = page.locator('[data-nex-threads]');
  const list = page.locator('[data-nex-thread-list]');
  const openHistory = page.locator('[data-nex-thread-history]');
  const toggle = page.locator('[data-nex-history-toggle]');
  const summary = page.locator('[data-nex-history-summary]');
  const contextBox = page.locator('[data-nex-history-context]');
  const file = page.locator('[data-nex-history-import]');
  const confirm = page.locator('[data-nex-history-confirm]');
  const restore = page.locator('[data-nex-history-restore]');
  async function selectInitial() {
    await picker.click();
    const projects = page.getByRole('combobox', { name: 'Projeto', exact: true });
    await projects.locator('option[value="' + project.id + '"]').waitFor({ state: 'attached' });
    if ((await projects.inputValue()) !== project.id) await projects.selectOption(project.id);
    await list.selectOption({ value: '' });
    await openHistory.waitFor();
  }
  const section = page.getByRole('region', { name: 'Resumo e recuperação', exact: true });
  const screenshot = async (name) => {
    const overflow = await section.evaluate((el) => el.scrollWidth - el.clientWidth);
    assert.ok(overflow <= 1, name + ' horizontal overflow: ' + overflow);
    await page.screenshot({ path: path.join(out, name + '.png') });
  };
  await selectInitial();
  const [download] = await Promise.all([
    page.waitForEvent('download'),
    page.getByRole('button', { name: 'Exportar', exact: true }).click(),
  ]);
  const bytes = readFileSync(await download.path());
  const backup = JSON.parse(bytes);
  assert.equal(backup.version, 1);
  assert.equal(backup.project_id, project.id);
  assert.deepEqual(
    backup.turns.map((turn) => turn.role),
    ['user', 'assistant'],
  );
  assert.equal(backup.turns[0].content, 'status');
  assert.match(backup.checksum_sha256, /^[a-f0-9]{64}$/);
  await openHistory.focus();
  await page.keyboard.press('Enter');
  await toggle.waitFor();
  assert.equal(await restore.count(), 0);
  assert.equal(
    await page
      .getByRole('button', { name: 'Voltar às conversas' })
      .evaluate((el) => el === document.activeElement),
    true,
  );
  assert.deepEqual(posts, []);
  await summary.locator('summary').focus();
  await page.keyboard.press('Enter');
  assert.ok((await summary.innerText()).includes('#' + backup.turns[0].sequence + ' · status'));
  const widths = [320, 390, 768, 820, 821, 1024, 1280, 1440];
  for (const width of widths) {
    await page.setViewportSize({ width, height: width === 320 ? 568 : width === 768 ? 1024 : 900 });
    await section.evaluate((el) => {
      el.scrollTop = 0;
    });
    await screenshot('summary-' + width);
  }
  await summary.locator('summary').click();
  await contextBox.locator('summary').click();
  assert.ok((await contextBox.innerText()).includes('status'));
  for (const width of [320, 768, 1440]) {
    await page.setViewportSize({ width, height: width === 320 ? 568 : 900 });
    await contextBox.evaluate((el) => el.scrollIntoView({ block: 'center' }));
    await screenshot('context-' + width);
  }
  await contextBox.locator('summary').click();
  await toggle.click();
  await restore.waitFor();
  assert.match(await section.locator('select option').first().textContent(), /1 par$/);
  for (const width of [320, 768, 1440]) {
    await page.setViewportSize({ width, height: width === 320 ? 568 : 900 });
    await toggle.evaluate((el) => el.scrollIntoView({ block: 'start' }));
    await screenshot('checkpoints-' + width);
  }
  await page.getByLabel('Nova conversa', { exact: true }).fill('Ponto recuperado');
  await restore.click();
  await picker.filter({ hasText: 'Ponto recuperado' }).waitFor();
  await page.locator('[data-role="user"]').filter({ hasText: 'status' }).waitFor();
  await selectInitial();
  await openHistory.click();
  await restore.waitFor();
  await toggle.click();
  assert.deepEqual(posts, ['enable', 'restore']);
  await toggle.click();
  await page.getByRole('button', { name: 'Ativar pontos automáticos' }).waitFor();
  assert.equal(await restore.count(), 0);
  const removed = await context.request.delete(api, { headers });
  assert.equal(removed.status(), 200);
  assert.equal((await (await context.request.get(api)).json()).turns.length, 0);
  await page.getByRole('button', { name: 'Voltar às conversas' }).click();
  await openHistory.click();
  await file.waitFor();
  const attach = (buffer) =>
    file.setInputFiles({ name: 'history.json', mimeType: 'application/json', buffer });
  await attach(Buffer.from(JSON.stringify({ ...backup, project_id: 'another-project' })));
  await page.getByRole('alert').filter({ hasText: 'Confira o arquivo' }).waitFor();
  assert.equal(await confirm.count(), 0);
  await attach(bytes);
  await confirm.waitFor();
  assert.match(await section.innerText(), /1 par no arquivo/);
  await page.getByLabel('Nova conversa', { exact: true }).fill('Arquivo recuperado');
  for (const width of [320, 768, 1440]) {
    await page.setViewportSize({ width, height: width === 320 ? 568 : 900 });
    await confirm.evaluate((el) => el.scrollIntoView({ block: 'center' }));
    await screenshot('import-' + width);
  }
  assert.deepEqual(posts, ['enable', 'restore', 'disable']);
  await confirm.click();
  await picker.filter({ hasText: 'Arquivo recuperado' }).waitFor();
  await page.locator('[data-role="user"]').filter({ hasText: 'status' }).waitFor();
  assert.deepEqual(posts, ['enable', 'restore', 'disable', 'import']);
  const copies = (await (await context.request.get(api + '&list=true')).json()).conversations;
  assert.equal(copies.length, 3);
  for (const copy of copies) {
    const copyUrl = api + '&conversation_id=' + encodeURIComponent(copy.conversation_id);
    const transcript = await (await context.request.get(copyUrl)).json();
    if (!copy.conversation_id) {
      assert.equal(transcript.turns.length, 0);
      continue;
    }
    assert.ok(namedReads.has(copy.conversation_id), 'named history must use a scoped Core route');
    assert.deepEqual(
      transcript.turns.map((turn) => turn.content),
      backup.turns.map((turn) => turn.content),
    );
    assert.equal(
      (await (await context.request.get(copyUrl + '&preview=true')).json()).recovery.enabled,
      false,
    );
  }
  assert.deepEqual(collectors.pageErrors, []);
  assert.deepEqual(collectors.consoleErrors, []);
  assert.deepEqual(meaningfulFixtureRequestFailures(collectors.requestFailures), []);
  const report = {
    widths,
    csrfBlocked: true,
    confirmedActions: posts,
    savedCopies: 2,
    wrongProjectBlocked: true,
    sourceStayedEmpty: true,
    automaticRestoreOffByDefault: true,
    pageErrors: 0,
    consoleErrors: 0,
    requestFailures: 0,
  };
  writeFileSync(path.join(out, 'summary.json'), JSON.stringify(report, null, 2) + '\n');
  console.log('PASS', JSON.stringify(report));
} catch (error) {
  await page?.screenshot({ path: path.join(out, 'failed.png') }).catch(() => {});
  throw error;
} finally {
  await browser?.close();
  await terminateProcess(fixture.server);
}
