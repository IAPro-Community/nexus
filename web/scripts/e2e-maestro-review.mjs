#!/usr/bin/env node
// Standalone Playwright regression. The actual Nexus binary owns all HTTP
// routes and the isolated SQLite store. Intelligence and the external Bridge
// are local fixtures. No approval, run, agent, or paid model is requested.
import assert from 'node:assert/strict';
import { mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import path from 'node:path';
import {
  startFixtureServer,
  launchFixtureBrowser,
  seedFixtureProject,
  terminateProcess,
} from './e2e-fixture.mjs';
import {
  startComposerIntelligenceMock,
  configureComposerIntelligence,
} from './e2e-composer-intelligence-mock.mjs';

assert(
  !process.env.NEXUS_E2E_DATA_DIR && !process.env.NEXUS_E2E_PROJECT_PATH,
  'requires disposable fixture directories',
);
const out = path.resolve(process.env.NEXUS_E2E_ARTIFACTS_DIR || 'DEV/validation/maestro-review');
mkdirSync(out, { recursive: true });

// Extend the disposable fixture's existing poll-only JSON-RPC CLI to return
// a read-only route preview. Count attempted dispatch even if Nexus rejects it.
function extendFixtureBridge(dir) {
  const bridge = path.join(dir, 'fake-maestro-bin', 'orquestrador-maestro');
  const calls = path.join(dir, 'methods.log');
  writeFileSync(calls, '');
  const original = readFileSync(bridge, 'utf8');
  const marker = "if (method === 'initialize') {";
  assert(original.includes(marker), 'fake bridge fixture changed');
  const preview = `
 require('node:fs').appendFileSync(${JSON.stringify(calls)},method+'\\n');
 if (method === 'plans.routePreview') {
  const {id:artifactId,version,sha256}=params.artifact;
  return reply(id,{
    schemaVersion:1, authority:'MAESTRO',previewOnly:true,executable:false,approvalRequired:true,ready:true,
    plan:{authority:'MAESTRO',artifact:{id:artifactId,version,sha256}},
    assignments:params.assignments.map(row=>({taskId:row.taskId,providerId:row.providerId,model:row.model||'default',status:'READY_FOR_REVIEW',workspaceId:'ws-'+row.taskId,branch:'fixture/review',headCommit:'b'.repeat(40)})),blockers:[]
  });
 }
 `;
  writeFileSync(bridge, original.replace(marker, preview + marker));
  return () => readFileSync(calls, 'utf8').trim().split('\n');
}

let fixture, browser, mock, page;
const capture = (name) =>
  page.screenshot({ path: path.join(out, name + '.png'), animations: 'disabled' });
const prompt = `Implement a searchable project list in the React frontend and Go API.
Scope: add a title filter to the API and an accessible search field in the frontend.
Security: project permissions remain unchanged. Never log the query.
Success: filtering by a known title displays the matching project only.
Testing: add Go unit tests, component tests and a browser regression test.
Verification: run go test ./... and browser tests, then request independent review.
Deliverables: source, tests and verification evidence. No deployment.`;

async function main() {
  // A Maestro installed on this computer must never answer for the fixture.
  process.env.NEXUS_MAESTRO_BIN = 'orquestrador-maestro';
  fixture = await startFixtureServer({ composerFlow: true });
  const methods = extendFixtureBridge(fixture.isolatedDataDir);
  const launched = await launchFixtureBrowser(fixture.bootstrapUrl, { blockServiceWorkers: true });
  ({ browser, page } = launched);
  const { context, collectors } = launched;
  page.setDefaultTimeout(9000);
  await page.setViewportSize({ width: 1600, height: 1024 });
  const { project, apiOrigin } = await seedFixtureProject(
    context,
    fixture.bootstrapUrl,
    fixture.isolatedProjectPath,
  );
  const api = apiOrigin + '/api/v1';
  const projectUrl = api + '/projects/' + project.id;
  const get = async (url) => {
    const response = await context.request.get(url);
    assert.equal(response.status(), 200);
    return response.json();
  };
  const { csrf_token } = await get(api + '/session');
  const headers = { 'X-CSRF-Token': csrf_token };
  mock = await startComposerIntelligenceMock();
  const intelligence = await configureComposerIntelligence(
    context,
    apiOrigin,
    csrf_token,
    project.id,
    mock,
  );
  assert(intelligence.available);
  const prepared = await context.request.post(projectUrl + '/context/prepare', {
    headers,
    data: { create_context: true },
  });
  assert.equal((await prepared.json()).state, 'READY');
  const prohibited = [];
  await context.route('**/*', (route) => {
    const request = route.request();
    const url = new URL(request.url());
    if (url.origin !== apiOrigin) return route.abort();
    if (
      request.method() === 'POST' &&
      /\/(runs?|agents|compose-preview|execution-preview|start)$/.test(url.pathname)
    ) {
      prohibited.push(url.pathname);
      return route.abort();
    }
    return route.continue();
  });
  await page.goto(apiOrigin + '/p/' + project.id + '/work', { waitUntil: 'domcontentloaded' });
  const button = (name) => page.getByRole('button', { name });
  console.log('composer');
  await button(/existing prompt|prompt existente/i).click();
  await page
    .getByLabel(/descreva sua ideia|describe your idea|describa su idea/i)
    .fill('Add searchable project titles');
  await page.getByLabel(/original prompt|prompt original/i).fill(prompt);
  await button(/analyze prompt|analisar prompt/i).click();
  await button(/review and finalize|revisar e finalizar/i).click();
  const create = page.locator('[data-tour="composer-maestro-plan"]:enabled');
  await create.waitFor();
  await create.scrollIntoViewIfNeeded();
  await capture('01-composer');
  console.log('materialize');
  const created = page.waitForResponse((r) => r.url().includes('/flow?execution_owner=MAESTRO'));
  await create.click();
  const response = await created;
  assert.equal(response.status(), 201);
  const initial = await response.json();
  assert.equal(initial.execution_owner, 'MAESTRO');
  const save = page.locator('[data-tour="flow-maestro-save"]');
  await save.waitFor();
  assert.equal(
    await page
      .locator('[data-tour="flow-goal"]')
      .getByRole('button', { name: /approve.*run|aprovar e executar/i })
      .count(),
    0,
  );
  await page.getByRole('button', { name: /alterar etapa|change step/i }).click();
  const goal = page
    .locator('[data-flow-step-editor]')
    .getByLabel(/o que será feito|what will be done/i);
  await goal.fill((await goal.inputValue()) + ' Review the empty search state.');
  await save.scrollIntoViewIfNeeded();
  assert(await save.isEnabled());
  await capture('02-edited');
  const planUrl = api + '/plans/' + initial.id;
  const updated = page.waitForResponse(
    (r) => r.url() === planUrl && r.request().method() === 'PUT',
  );
  await save.click();
  assert.equal((await updated).status(), 200);
  const { plan } = await get(planUrl);
  assert.equal(plan.current_revision, initial.current_revision + 1);
  assert.equal(plan.execution_owner, 'MAESTRO');
  const tasks = plan.phases.flatMap((phase) => phase.packages);
  assert(tasks.some((task) => task.goal.includes('Review the empty search state.')));
  console.log('saved', tasks.length);
  await page.locator('[data-tour="flow-maestro-save"]:disabled').waitFor();
  await save.scrollIntoViewIfNeeded();
  await capture('02-saved');
  const panel = page
    .locator('[data-tour="flow-maestro-missions"] details')
    .filter({ hasText: /missões do maestro neste projeto|maestro missions in this project/i });
  const poll = page.waitForResponse(
    (r) => r.url().includes('/maestro/submissions?') && r.request().method() === 'GET',
  );
  await panel.locator('summary').click();
  assert.equal((await poll).status(), 200);
  await panel.getByText(/No mission sent yet|Nenhuma missão enviada/i).waitFor();
  await capture('02-missions');
  await panel.locator('summary').click();
  const routing = page
    .locator('details')
    .filter({ has: page.locator('input[type="number"][max="100"]') });
  await routing.locator('summary').click();
  const rows = routing.locator('fieldset');
  assert.equal(await rows.count(), tasks.length);
  for (let i = 0; i < tasks.length; i++) {
    const row = rows.nth(i);
    await row.locator('select').first().selectOption('codex');
    await row.locator('input[autocomplete=off]').fill('fixture/worktree-' + (i + 1));
  }
  await routing.locator('input[type=number]').fill('0');
  const previewed = page.waitForResponse((r) => r.url() === projectUrl + '/maestro/route-preview');
  await routing.locator('button').first().click();
  const preview = await previewed;
  assert.equal(preview.status(), 200);
  const review = await preview.json();
  assert(review.ready && review.confirmation_token);
  assert.equal(review.assignments.length, tasks.length);
  assert(
    review.assignments.every(
      (row) =>
        row.workspaceId && row.branch === 'fixture/review' && row.headCommit === 'b'.repeat(40),
    ),
  );
  await routing.getByText('fixture/review · bbbbbbbb').first().waitFor();
  const approval = routing.locator('input[type=checkbox]');
  await approval.waitFor();
  assert.equal(await approval.isChecked(), false);
  const submit = routing.locator('fieldset button');
  assert(await submit.isDisabled());
  await submit.scrollIntoViewIfNeeded();
  await capture('03-review');
  const body = preview.request().postDataJSON();
  assert.equal(body.revision, plan.current_revision);
  assert.equal(body.max_cost_usd, 0);
  const refusal = await context.request.post(projectUrl + '/maestro/runs', {
    headers,
    data: {
      artifact_id: body.artifact_id,
      plan_id: body.plan_id,
      revision: body.revision,
      max_cost_usd: 0,
      approved_model_use: false,
      confirmation_token: review.confirmation_token,
      assignments: body.assignments.map((row) => ({
        task_id: row.taskId,
        provider_id: row.providerId,
        worktree_path: row.worktreePath,
        sandbox: row.sandbox,
      })),
    },
  });
  assert.equal(refusal.status(), 403);
  await routing.locator('input[type=number]').fill('1');
  await approval.waitFor({ state: 'detached' });
  assert.equal(await submit.count(), 0);
  assert.equal(methods().filter((method) => method === 'plans.routePreview').length, 1);
  assert(!methods().includes('runs.submit'));
  assert.deepEqual(prohibited, []);
  assert.equal(((await get(api + '/runs')) || []).length, 0);
  assert.equal(((await get(projectUrl + '/agents')) || []).length, 0);
  assert.equal(collectors.pageErrors.length, 0);
  const result = {
    browser: browser.version(),
    intelligence: 'local fixture',
    bridge: 'synthetic JSON-RPC',
    owner: plan.execution_owner,
    revision: plan.current_revision,
    tasks: tasks.length,
    preview: preview.status(),
    withoutConsent: refusal.status(),
    budgetChangeInvalidatedReview: true,
    submissions: 0,
    runs: 0,
    agents: 0,
  };
  writeFileSync(path.join(out, 'review.json'), JSON.stringify(result, null, 2) + '\n');
  console.log('PASS', result);
}

try {
  await main();
} catch (error) {
  if (page) await capture('failure').catch(() => {});
  console.error(
    String(error.message)
      .split('\n')[0]
      .replace(/nexus_bootstrap=[^\s]+/g, '[redacted]'),
  );
  process.exitCode = 1;
} finally {
  await browser?.close();
  if (fixture) await terminateProcess(fixture.server);
  await mock?.close();
  if (fixture) rmSync(fixture.isolatedDataDir, { recursive: true, force: true });
}
