#!/usr/bin/env node
// Manager panel embedded in the ordinary Workspace (`nexus web`, without
// --manager-internal). A synthetic verified account over a disposable server
// proves that saved allocations stay attached and editable, that the
// executive-portal announcement opens its real target from another area, and
// that deep links to accounts keep the table usable. No API is mocked, no host
// credential is read and no provider is launched.
import assert from 'node:assert/strict';
import AxeBuilder from '@axe-core/playwright';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';
import {
  launchFixtureBrowser,
  meaningfulFixtureRequestFailures,
  seedFixtureProject,
  startFixtureServer,
  terminateProcess,
} from './e2e-fixture.mjs';

const root = mkdtempSync(path.join(tmpdir(), 'nexus-manager-workspace-'));
const evidenceDir =
  process.env.NEXUS_E2E_ARTIFACTS_DIR ||
  mkdtempSync(path.join(tmpdir(), 'nexus-manager-workspace-evidence-'));
const dataDir = path.join(root, 'data');
const hostHome = path.join(root, 'host-home');
const binDir = path.join(root, 'synthetic-bin');
for (const dir of [dataDir, hostHome, binDir, evidenceDir]) mkdirSync(dir, { recursive: true });
process.env.NEXUS_E2E_DATA_DIR = dataDir;
process.env.NEXUS_REAL_HOME = hostHome;
process.env.PATH = binDir + path.delimiter + process.env.PATH;

writeFileSync(
  path.join(binDir, 'codex'),
  `#!/usr/bin/env node
if (process.argv.slice(2).includes('--version')) {
  console.log('codex-cli 0.0.0-synthetic');
  process.exit(0);
}
process.exit(3);
`,
  { mode: 0o755 },
);
writeFileSync(path.join(binDir, 'codex.cmd'), `@echo off\r\nnode "%~dp0codex" %*\r\n`);

const accountId = 'acct_workspace';
const accountRoot = path.join(dataDir, 'profiles', 'codex', 'workspace');
mkdirSync(path.join(accountRoot, 'home'), { recursive: true });
writeFileSync(
  path.join(accountRoot, 'profile.json'),
  JSON.stringify({ provider: 'codex', name: 'workspace', created_at: '2026-12-18T12:00:00Z' }),
);
writeFileSync(
  path.join(accountRoot, 'account-scope.json'),
  JSON.stringify({ account_id: accountId, identity_version: '1', identity: accountId }),
);
const claims = Buffer.from(
  JSON.stringify({
    email: `${accountId}@example.test`,
    'https://api.openai.com/auth': { chatgpt_account_id: accountId, chatgpt_plan_type: 'team' },
  }),
).toString('base64url');
writeFileSync(
  path.join(accountRoot, 'home', 'auth.json'),
  JSON.stringify({
    tokens: {
      account_id: accountId,
      access_token: 'synthetic-access-token',
      refresh_token: 'synthetic-refresh-token',
      id_token: `synthetic-header.${claims}.synthetic-signature`,
    },
  }),
  { mode: 0o600 },
);

const PERSON = 'Pessoa sintética';
const PORTAL = 'a[data-tour="manager-executive-overview"]';
let server;
let browser;
try {
  const started = await startFixtureServer({ composerFlow: true });
  server = started.server;
  const fixture = await launchFixtureBrowser(started.bootstrapUrl, {
    blockServiceWorkers: true,
    clearStorage: false,
  });
  browser = fixture.browser;
  const { context, page } = fixture;
  await context.addInitScript(() => {
    window.localStorage.setItem('iapro:welcome:v1:seen', '1');
  });
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto(started.bootstrapUrl, { waitUntil: 'domcontentloaded' });
  await page.waitForFunction(() => !window.location.hash.includes('nexus_bootstrap'));
  const { project, apiOrigin } = await seedFixtureProject(
    context,
    started.bootstrapUrl,
    started.isolatedProjectPath,
  );
  const session = await (await context.request.get(`${apiOrigin}/api/v1/session`)).json();

  const inventory = await (await context.request.get(`${apiOrigin}/api/v1/resources`)).json();
  const account = inventory.accounts.find((entry) => entry.profile === 'workspace');
  assert.equal(account?.identity_verified, true, 'Workspace inventory must state the identity');
  assert.ok('health' in account, 'Workspace inventory must keep its own fields');

  const saved = await context.request.put(`${apiOrigin}/api/v1/manager/assignments`, {
    headers: { Origin: apiOrigin, 'X-CSRF-Token': session.csrf_token },
    data: {
      provider: 'codex',
      profile: 'workspace',
      scope_key: `codex/${accountId}/1`,
      ownership: 'company',
      assigned_to: PERSON,
      team: 'Plataforma',
      plan_label: 'Pro',
      revision: 0,
      target_percent: null,
    },
  });
  assert.equal(saved.status(), 200, await saved.text());

  // Start in another area, so the Usage surface mounts after the request.
  await page.goto(`${apiOrigin}/p/${encodeURIComponent(project.id)}/work`, {
    waitUntil: 'domcontentloaded',
  });
  await page.getByRole('button', { name: /novidades no Nexus/i }).click();
  await page.getByRole('menuitem', { name: /Visão executiva do Manager/ }).click();
  const entry = page.locator(PORTAL);
  await entry.waitFor({ state: 'visible', timeout: 20000 });
  assert.equal(await entry.count(), 1, 'the announced target must be unique in the Workspace');
  assert.equal(await entry.getAttribute('href'), '/manager');
  await page.getByText('Comece pela visão do gestor').waitFor({ state: 'visible' });
  await page.screenshot({ path: path.join(evidenceDir, 'workspace-announcement.png') });
  // The tour owns the keyboard, instead of the menu that opened it.
  await page.waitForFunction(() =>
    document.activeElement?.matches('.nx-tour-layer[role="dialog"]'),
  );
  await page.keyboard.press('Escape');
  await page.getByText('Comece pela visão do gestor').waitFor({ state: 'hidden' });

  // The saved allocation is attached to the account and can be edited.
  const row = page.locator('tbody tr').filter({ hasText: PERSON });
  await row.waitFor({ state: 'visible' });
  await row.getByRole('button', { name: /Editar/ }).click();
  const drawer = page.getByRole('dialog');
  assert.equal(await drawer.getByLabel(/Responsável/).inputValue(), PERSON);
  await drawer.getByLabel(/Equipe/).fill('Equipe revisada');
  await drawer.getByRole('button', { name: /Salvar alocação/ }).click();
  await drawer.waitFor({ state: 'detached' });
  await row.getByText(/Equipe revisada/).waitFor();
  const axe = await new AxeBuilder({ page }).include('section[aria-label]').analyze();
  assert.deepEqual(
    axe.violations.map(({ id, nodes }) => ({ id, targets: nodes.map((node) => node.target) })),
    [],
  );
  await page.screenshot({ path: path.join(evidenceDir, 'workspace-manager.png') });

  // The link leads to the standalone page, which never links to itself.
  await entry.click();
  await page.waitForURL(`${apiOrigin}/manager`);
  await page.getByRole('heading', { level: 1 }).first().waitFor();
  assert.equal(await page.locator(PORTAL).count(), 0);
  await page
    .getByRole('region', { name: 'Fila de atenção' })
    .getByRole('button', { name: /contas/i })
    .last()
    .click();
  assert.equal(new URL(page.url()).search, '?view=accounts', 'the click event is not a filter');

  await page.goto(`${apiOrigin}/manager?view=accounts&account=codex:removed`);
  const missing = page.getByText(/A conta do link não está mais na lista/);
  await missing.waitFor({ state: 'visible' });
  await page.locator('tbody tr').filter({ hasText: PERSON }).waitFor({ state: 'visible' });
  await page.screenshot({ path: path.join(evidenceDir, 'manager-missing-account.png') });
  await missing.getByRole('button').click();
  await missing.waitFor({ state: 'detached' });
  assert.equal(new URL(page.url()).searchParams.get('account'), null);

  assert.deepEqual(fixture.collectors.pageErrors, []);
  assert.deepEqual(fixture.collectors.consoleErrors, []);
  // Navigation between full pages aborts reads that were still in flight.
  assert.deepEqual(
    meaningfulFixtureRequestFailures(fixture.collectors.requestFailures).filter(
      (failure) => !failure.endsWith('net::ERR_ABORTED'),
    ),
    [],
  );
  console.log(`PASS Manager in the Workspace. Evidence directory: ${evidenceDir}`);
} catch (error) {
  await browser
    ?.contexts()[0]
    ?.pages()[0]
    ?.screenshot({ path: path.join(evidenceDir, 'failure.png') })
    .catch(() => undefined);
  console.error(`Failure evidence: ${evidenceDir}`);
  throw error;
} finally {
  await browser?.close();
  if (server) await terminateProcess(server);
  rmSync(root, { recursive: true, force: true });
}
