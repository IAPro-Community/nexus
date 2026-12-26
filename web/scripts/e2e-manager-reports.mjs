#!/usr/bin/env node
// Passwordless internal Manager lifecycle over a disposable Nexus
// web server: a synthetic verified Codex account, the declared USD 12 audit
// (create, edit, stale revision, archive, reactivate, link, concurrency,
// existing price, offline account, reload and an injected failure between the
// two link writes) plus history/database/CSV cross-checks. Never reads host
// credentials, never launches a real provider and never touches the
// operator's host: every profile, binary and database lives in a temp dir.
import assert from 'node:assert/strict';
import AxeBuilder from '@axe-core/playwright';
import { mkdirSync, mkdtempSync, readFileSync, renameSync, rmSync, writeFileSync } from 'node:fs';
import { readFile } from 'node:fs/promises';
import { DatabaseSync } from 'node:sqlite';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { launchFixtureBrowser, startFixtureServer, terminateProcess } from './e2e-fixture.mjs';

// The declared subscription, the synthetic names and the USD 12 amount come
// from the scenario Go tests share, so both sides stay on one fixture.
const scenario = JSON.parse(
  readFileSync(
    path.join(
      path.dirname(fileURLToPath(import.meta.url)),
      '..',
      '..',
      'testdata',
      'usage-manager.json',
    ),
    'utf8',
  ),
);
const declared = scenario.subscription;
const DECLARED_NAME = declared.name;
const DECLARED_PERSON = declared.assigned_to;
const DECLARED_TEAM = declared.team;
const DECLARED_PLAN = declared.plan_label;
const DECLARED_MINOR = declared.monthly_cost_minor;
const DECLARED_CURRENCY = declared.currency;

// The priced account the fixture seeds separately: a second price that must
// never be duplicated by a declaration.
const PRICED_MINOR = 5000;
const DECLARED_INPUT = String(DECLARED_MINOR / 100);
const DECLARED_AMOUNT = (DECLARED_MINOR / 100).toFixed(2);

// Currency amounts arrive localized (pt-BR "US$ 8.600,00", en "US$ 8,600.00").
// Accept either decimal separator and an optional thousands separator so the
// totals regex also matches amounts above one thousand.
const money = (minor) => {
  const [whole, cents] = (minor / 100).toFixed(2).split('.');
  return new RegExp(whole.replace(/\B(?=(\d{3})+(?!\d))/g, '[.,]?') + '[,.]' + cents);
};
const MONEY_DOUBLE = ((DECLARED_MINOR * 2) / 100).toFixed(2);

// Priced account plus three linked declarations (synthetic, parallel, failure):
// each account carries its price once, so the final total never doubles.
const FINAL_TOTAL = PRICED_MINOR + DECLARED_MINOR * 3;

const root = mkdtempSync(path.join(tmpdir(), 'nexus-manager-link-'));
// The database, profiles and synthetic binaries are disposable; the mobile
// screenshot is the only artifact kept, so the run can be inspected later.
const evidenceDir = mkdtempSync(path.join(tmpdir(), 'nexus-manager-link-evidence-'));
const dataDir = path.join(root, 'data');
const hostHome = path.join(root, 'host-home');
const binDir = path.join(root, 'synthetic-bin');
for (const dir of [dataDir, hostHome, binDir]) mkdirSync(dir, { recursive: true });

// The fixture never imports or adopts host logins; an empty real home keeps
// every accidental host read inside the disposable directory.
process.env.NEXUS_E2E_DATA_DIR = dataDir;
process.env.NEXUS_REAL_HOME = hostHome;
process.env.PATH = binDir + path.delimiter + process.env.PATH;

// Synthetic Codex CLI: only `--version` succeeds, so Detect reports an
// installed provider while every quota probe stays honest (no measurement).
writeFileSync(
  path.join(binDir, 'codex'),
  `#!/usr/bin/env node
if (process.argv.slice(2).some((arg) => arg === '--version')) {
  console.log('codex-cli 0.0.0-synthetic');
  process.exit(0);
}
console.error('synthetic codex: provider probes are unavailable in the fixture');
process.exit(3);
`,
  { mode: 0o755 },
);
writeFileSync(path.join(binDir, 'codex.cmd'), `@echo off\r\nnode "%~dp0codex" %*\r\n`, {
  mode: 0o755,
});

const jwt = (payload) =>
  [
    'synthetic-header',
    Buffer.from(JSON.stringify(payload)).toString('base64url'),
    'synthetic-signature',
  ].join('.');

// A verified synthetic account: profile metadata, its own credential home and
// a durable scope whose identity is the synthetic account id.
const syntheticScope = {};
function seedSyntheticProfile(profile, accountId) {
  const accountRoot = path.join(dataDir, 'profiles', 'codex', profile);
  const home = path.join(accountRoot, 'home');
  mkdirSync(home, { recursive: true });
  writeFileSync(
    path.join(accountRoot, 'profile.json'),
    JSON.stringify(
      { provider: 'codex', name: profile, created_at: '2026-12-18T12:00:00Z' },
      null,
      2,
    ) + '\n',
  );
  writeFileSync(
    path.join(accountRoot, 'account-scope.json'),
    JSON.stringify({ account_id: accountId, identity_version: '1', identity: accountId }, null, 2) +
      '\n',
  );
  writeFileSync(
    path.join(home, 'auth.json'),
    JSON.stringify({
      tokens: {
        account_id: accountId,
        access_token: 'synthetic-access-token',
        refresh_token: 'synthetic-refresh-token',
        id_token: jwt({
          email: `${accountId}@example.test`,
          'https://api.openai.com/auth': {
            chatgpt_account_id: accountId,
            chatgpt_plan_type: 'team',
          },
        }),
      },
    }),
    { mode: 0o600 },
  );
  syntheticScope[profile] = `codex/${accountId}/1`;
}
seedSyntheticProfile('synthetic', 'acct_synthetic');
seedSyntheticProfile('priced', 'acct_priced');
seedSyntheticProfile('parallel', 'acct_parallel');
seedSyntheticProfile('failure', 'acct_failure');

const dbPath = path.join(dataDir, 'nexus.db');
const readDatabase = (query) => {
  const db = new DatabaseSync(dbPath, { readOnly: true });
  try {
    return db.prepare(query).all();
  } finally {
    db.close();
  }
};
const writeDatabase = (statements) => {
  const db = new DatabaseSync(dbPath);
  try {
    db.exec('PRAGMA busy_timeout=5000');
    for (const statement of statements) db.exec(statement);
  } finally {
    db.close();
  }
};

const CURRENCIES = ['BRL', 'USD', 'EUR', 'GBP'];
const financeRowsOf = (report) => [...(report.accounts ?? []), ...(report.manual_accounts ?? [])];
const costTotalsOf = (report) => {
  const totals = {};
  let unknown = 0;
  for (const row of financeRowsOf(report)) {
    const subscription = row.subscription;
    if (
      !subscription ||
      subscription.monthly_cost_minor == null ||
      !CURRENCIES.includes(subscription.currency)
    ) {
      unknown += 1;
      continue;
    }
    totals[subscription.currency] =
      (totals[subscription.currency] ?? 0) + subscription.monthly_cost_minor;
  }
  return { totals, unknown };
};

const csvCell = (value) => '"' + String(value ?? '').replaceAll('"', '""') + '"';
const formatRenewalDate = (value, locale = 'pt-BR') => {
  if (!value) return '';
  const source = /^\d{4}-\d{2}-\d{2}$/.test(value) ? `${value}T00:00:00` : value;
  const time = Date.parse(source);
  return Number.isFinite(time)
    ? new Intl.DateTimeFormat(locale, { dateStyle: 'short' }).format(time)
    : '';
};
const expectedSubscriptionLine = (row, locale = 'pt-BR') =>
  [
    row.person,
    row.team,
    row.provider,
    row.name,
    row.plan,
    row.ownership,
    row.subscription?.monthly_cost_minor == null
      ? ''
      : (row.subscription.monthly_cost_minor / 100).toFixed(2),
    row.subscription?.currency ?? '',
    formatRenewalDate(row.subscription?.renewal_date ?? '', locale),
  ]
    .map(csvCell)
    .join(',');

const { server, bootstrapUrl } = await startFixtureServer({ managerInternal: true });
let browser;
try {
  const origin = new URL(bootstrapUrl).origin;
  const fixture = await launchFixtureBrowser(bootstrapUrl, {
    blockServiceWorkers: true,
    clearStorage: false,
  });
  browser = fixture.browser;
  const { context, page } = fixture;
  const sessionResponse = await context.request.get(origin + '/api/v1/session');
  assert.equal(sessionResponse.status(), 200);
  assert.equal(sessionResponse.headers()['set-cookie'], undefined);
  const session = await sessionResponse.json();
  assert.equal(session.authenticated, true);
  assert.equal(session.role, 'manager');
  assert.ok(session.csrf_token, 'ephemeral Manager session must expose a CSRF token');
  const workspacesStatus = (await context.request.get(origin + '/api/v1/workspaces')).status();
  assert.ok(
    workspacesStatus === 404 || workspacesStatus === 403,
    `non-Manager workspace route must be absent in manager mode, got ${workspacesStatus}`,
  );
  const api = (method, pathname, body) =>
    context.request.fetch(origin + pathname, {
      method,
      headers: {
        Origin: origin,
        'X-CSRF-Token': session.csrf_token,
        'Content-Type': 'application/json',
      },
      data: body === undefined ? undefined : JSON.stringify(body),
    });
  const putAssignment = (profile, revision, assignedTo, team) =>
    api('PUT', '/api/v1/manager/assignments', {
      provider: 'codex',
      profile,
      scope_key: syntheticScope[profile],
      ownership: 'company',
      assigned_to: assignedTo,
      team,
      plan_label: 'Pro',
      revision,
      target_percent: null,
    });

  // The real discovery pipeline must present the synthetic identity as a
  // verified account; nothing is mocked and no host login is adopted.
  const resources = await (await api('GET', '/api/v1/resources')).json();
  assert.equal(resources.can_control, false, 'Manager access must not grant workspace control');
  const accounts = (resources.accounts ?? []).filter((account) => account.provider === 'codex');
  assert.equal(accounts.length, 4);
  for (const account of accounts) {
    assert.equal(account.authenticated, true, `${account.profile} must be authenticated`);
    assert.ok(!account.account_warning, `${account.profile} must not warn`);
    const scope = account.account_scope ?? {};
    assert.equal(
      [scope.provider_id, scope.account_id, scope.identity_version].join('/'),
      syntheticScope[account.profile],
      `${account.profile} scope must be the seeded verified identity`,
    );
  }

  const initialManagerAssignment = await putAssignment(
    'synthetic',
    0,
    'Pessoa inicial',
    'Equipe inicial',
  );
  assert.equal(initialManagerAssignment.status(), 200, 'seed manager drawer concurrency row');
  const initialManagerAssignmentBody = await initialManagerAssignment.json();
  assert.equal(initialManagerAssignmentBody.revision, 1);

  // The internal Manager role cannot change execution policy, even though it
  // can manage declared allocations and subscriptions.
  const monitoringPath = '/api/v1/profiles/monitoring';
  const reserveResponse = await api('PUT', monitoringPath, {
    provider: 'codex',
    profile: 'synthetic',
    enabled: true,
    expected_revision: 0,
  });
  assert.ok(
    [401, 403, 404].includes(reserveResponse.status()),
    `Manager must not change execution policy (got ${reserveResponse.status()})`,
  );
  const unchangedInventory = await (await api('GET', '/api/v1/resources')).json();
  const unchangedAccount = (unchangedInventory.accounts ?? []).find(
    (account) => account.provider === 'codex' && account.profile === 'synthetic',
  );
  assert.notEqual(unchangedAccount?.monitoring_only, true);

  const listManuals = async () =>
    (await (await api('GET', '/api/v1/manager/subscriptions')).json()) ?? [];
  const listHistory = async () =>
    (await (await api('GET', '/api/v1/manager/subscriptions/history')).json()) ?? [];
  const listAssignments = async () =>
    (await (await api('GET', '/api/v1/manager/assignments')).json()) ?? [];
  const report = async (days = 30) =>
    await (await api('GET', `/api/v1/manager/report?days=${days}`)).json();
  const assertReportTotal = async (currency, minor, label) => {
    const body = await report();
    const { totals } = costTotalsOf(body);
    assert.equal(
      totals[currency] ?? 0,
      minor,
      `${label}: report total ${currency} = ${totals[currency] ?? 0}, want ${minor}`,
    );
    return body;
  };
  await page.setViewportSize({ width: 1440, height: 900 });
  // The form fields carry stable names, so the flow does not depend on the
  // active UI language.
  const field = (name) => page.locator(`[name="manager-subscription-${name}"]`);
  await page.goto(origin + '/manager');
  const managerNavigation = page.getByRole('navigation', {
    name: /Navegação do Manager|Manager navigation|Navegación del Manager/,
  });
  await managerNavigation.waitFor();
  assert.ok(await page.getByText('Rede interna', { exact: true }).count());
  assert.equal(
    await page.getByRole('button', { name: /Encerrar sessão|End session|Cerrar sesión/ }).count(),
    0,
  );
  await managerNavigation
    .getByRole('button', {
      name: /Contas e alocações|Accounts and allocations|Cuentas y asignaciones/,
    })
    .click();
  await page
    .getByRole('button', { name: /Relatórios|Reports|Informes/ })
    .first()
    .waitFor();

  // An external controller write can land while the drawer is open. Keep the
  // local draft intact, rebase it to the new revision, then save both edits.
  const syntheticRow = page.locator('tr').filter({ hasText: 'synthetic' });
  const editAllocationButton = syntheticRow.getByRole('button', { name: /Editar|Edit/ });
  await editAllocationButton.click();
  const allocationDrawer = page.getByRole('dialog');
  const personField = allocationDrawer.getByLabel(/Responsável|Assigned to|Responsable/);
  const teamField = allocationDrawer.getByLabel(/Equipe|Team|Equipo/);
  await personField.fill(DECLARED_PERSON);
  await teamField.fill(DECLARED_TEAM);
  const competingAssignment = await putAssignment(
    'synthetic',
    initialManagerAssignmentBody.revision,
    'Pessoa remota',
    'Equipe remota',
  );
  assert.equal(competingAssignment.status(), 200, 'second session writes the current revision');
  await allocationDrawer
    .getByRole('button', { name: /Salvar alocação|Save allocation|Guardar asignación/ })
    .click();
  await allocationDrawer.getByRole('alert').waitFor();
  assert.match(await allocationDrawer.innerText(), /Pessoa remota|Remote person/);
  assert.equal(await personField.inputValue(), DECLARED_PERSON);
  assert.equal(await teamField.inputValue(), DECLARED_TEAM);
  await allocationDrawer
    .getByRole('button', {
      name: /Manter meu rascunho|Keep my draft|Mantener mi borrador/,
    })
    .click();
  await allocationDrawer
    .getByRole('button', { name: /Salvar alocação|Save allocation|Guardar asignación/ })
    .click();
  await allocationDrawer.waitFor({ state: 'detached' });
  assert.equal(
    await editAllocationButton.evaluate((element) => document.activeElement === element),
    true,
    'closing the Manager drawer must restore focus to its Edit trigger',
  );
  const assignmentAfterRace = (await listAssignments()).find(
    (entry) => entry.scope_key === syntheticScope.synthetic,
  );
  assert.equal(assignmentAfterRace?.assigned_to, DECLARED_PERSON);
  assert.equal(assignmentAfterRace?.team, DECLARED_TEAM);
  assert.equal(assignmentAfterRace?.revision, 3);

  await page
    .getByRole('button', {
      name: /Assinaturas manuais|Manual subscriptions|Suscripciones manuales/,
    })
    .click();
  await page
    .getByRole('button', { name: /Adicionar assinatura|Add subscription|Añadir suscripción/ })
    .click();
  await field('name').fill(DECLARED_NAME);
  await field('provider').fill(declared.provider);
  await field('person').fill(DECLARED_PERSON);
  await field('team').fill(DECLARED_TEAM);
  await field('plan').fill(DECLARED_PLAN);
  await field('cost').fill(DECLARED_INPUT);
  await field('currency').selectOption(DECLARED_CURRENCY);
  await field('renewal').fill('2027-01-01');
  await page.getByRole('button', { name: /Salvar|Save|Guardar/ }).click();
  await page.getByText(DECLARED_NAME).waitFor();
  // Create: the declared subscription is active.
  let manuals = await listManuals();
  assert.equal(manuals.length, 1);
  assert.equal(manuals[0].revision, 1);
  assert.equal(manuals[0].archived, false);
  assert.equal(manuals[0].subscription.monthly_cost_minor, DECLARED_MINOR);
  assert.equal(manuals[0].subscription.currency, DECLARED_CURRENCY);
  assert.equal(manuals[0].assigned_to, DECLARED_PERSON);
  assert.equal(manuals[0].team, DECLARED_TEAM);
  assert.equal((await listHistory()).length, 1);
  await assertReportTotal(DECLARED_CURRENCY, DECLARED_MINOR, 'active declaration');

  const openReports = async () => {
    await page
      .getByRole('navigation', {
        name: /Navegação do Manager|Manager navigation|Navegación del Manager/,
      })
      .getByRole('button', {
        name: /Contas e alocações|Accounts and allocations|Cuentas y asignaciones/,
      })
      .click();
    // The inventory view has no back button; panels do. Return to the
    // inventory first so the Relatórios entry is always reachable.
    const back = page.getByRole('button', {
      name: /Inventário de contas|Account inventory|Inventario de cuentas/,
    });
    if (await back.count()) await back.first().click();
    await page.getByRole('button', { name: /Relatórios|Reports|Informes/ }).click();
    const totals = page.getByRole('region', {
      name: /Custos mensais conhecidos|Known monthly|Costos mensuales conocidos/,
    });
    await totals.waitFor();
    return totals;
  };
  let totalsRegion = await openReports();
  assert.match(await totalsRegion.innerText(), money(DECLARED_MINOR));
  // Annual projection: twelve declared months, never a doubled monthly total.
  assert.match(await totalsRegion.innerText(), money(DECLARED_MINOR * 12));
  assert.doesNotMatch(await totalsRegion.innerText(), money(DECLARED_MINOR * 2));
  const activeReport = await report();
  const subscriptionsDownload = page.waitForEvent('download');
  await page
    .getByRole('button', {
      name: /Exportar assinaturas CSV|Export subscriptions CSV|Exportar suscripciones CSV/,
    })
    .click();
  const subscriptionCSV = await readFile(await (await subscriptionsDownload).path(), 'utf8');
  const activeLines = subscriptionCSV.replace(/^\uFEFF/, '').split('\r\n');
  // The browser export must list the same finance rows the authenticated API
  // returns: the four verified accounts plus the active declaration.
  assert.equal(activeLines.length, 1 + financeRowsOf(activeReport).length);
  assert.equal(
    activeLines.filter((line) =>
      line.includes(
        `"${DECLARED_AMOUNT}","${DECLARED_CURRENCY}","${formatRenewalDate('2027-01-01')}"`,
      ),
    ).length,
    1,
  );
  assert.ok(!subscriptionCSV.includes(MONEY_DOUBLE));

  // Edit and stale revision: the rejected draft reloads the stored record.
  await page
    .getByRole('button', { name: /Inventário de contas|Account inventory|Inventario de cuentas/ })
    .click();
  await page
    .getByRole('button', {
      name: /Assinaturas manuais|Manual subscriptions|Suscripciones manuales/,
    })
    .click();
  const row = () => page.locator('article').filter({ hasText: 'Plano editado' });
  await page
    .getByRole('button', { name: /Editar assinatura|Edit subscription|Editar suscripción/ })
    .click();
  await field('name').fill('Plano editado');
  await page.getByRole('button', { name: /Salvar|Save|Guardar/ }).click();
  await row().waitFor();
  manuals = await listManuals();
  assert.equal(manuals[0].revision, 2);
  assert.equal((await listHistory()).length, 2);

  await page
    .getByRole('button', { name: /Editar assinatura|Edit subscription|Editar suscripción/ })
    .click();
  const concurrent = { ...manuals[0], name: 'Alteração concorrente' };
  assert.equal((await api('PUT', '/api/v1/manager/subscriptions', concurrent)).status(), 200);
  await field('name').fill('Rascunho local');
  await page.getByRole('button', { name: /Salvar|Save|Guardar/ }).click();
  await page.getByRole('alert').waitFor();
  await page.getByText('Alteração concorrente').waitFor();
  manuals = await listManuals();
  assert.equal(manuals[0].name, 'Alteração concorrente');
  assert.equal(manuals[0].revision, 3);
  assert.equal((await listHistory()).length, 3);
  await field('name').waitFor({ state: 'detached' });

  // Archive: USD 12 becomes zero.
  const currentRow = () => page.locator('article').filter({ hasText: 'Alteração concorrente' });
  await currentRow()
    .getByRole('button', { name: /Arquivar|Archive|Archivar/ })
    .click();
  await currentRow()
    .getByText(/Arquivada|Archived|Archivada/)
    .waitFor();
  manuals = await listManuals();
  assert.equal(manuals[0].archived, true);
  assert.equal(manuals[0].revision, 4);
  await assertReportTotal(DECLARED_CURRENCY, 0, 'archived declaration');
  totalsRegion = await openReports();
  assert.doesNotMatch(await totalsRegion.innerText(), money(DECLARED_MINOR));
  assert.doesNotMatch(await totalsRegion.innerText(), money(DECLARED_MINOR * 2));

  // Reactivate: USD 12 returns.
  await page
    .getByRole('button', { name: /Inventário de contas|Account inventory|Inventario de cuentas/ })
    .click();
  await page
    .getByRole('button', {
      name: /Assinaturas manuais|Manual subscriptions|Suscripciones manuales/,
    })
    .click();
  await currentRow()
    .getByRole('button', { name: /Reativar|Restore|Restaurar/ })
    .click();
  await currentRow()
    .getByText(/Ativa|Active|Activa/)
    .waitFor();
  manuals = await listManuals();
  assert.equal(manuals[0].archived, false);
  assert.equal(manuals[0].revision, 5);
  await assertReportTotal(DECLARED_CURRENCY, DECLARED_MINOR, 'reactivated declaration');

  // Link to the verified account: still USD 12, never 24.
  const assignmentBeforeLink = (await listAssignments()).find(
    (entry) => entry.scope_key === syntheticScope.synthetic,
  );
  assert.equal(assignmentBeforeLink?.revision, 3);
  await currentRow()
    .getByRole('combobox', {
      name: /Selecione a conta verificada|Select verified account|Selecciona la cuenta verificada/,
    })
    .selectOption({ label: 'codex (synthetic)' });
  await currentRow()
    .getByRole('button', { name: /Vincular conta|Link account|Vincular cuenta/ })
    .click();
  await currentRow()
    .getByText(/Vinculada|Linked|Vinculada/)
    .waitFor();
  manuals = await listManuals();
  assert.equal(manuals.length, 1);
  assert.equal(manuals[0].archived, true);
  assert.equal(manuals[0].linked_scope, syntheticScope.synthetic);
  assert.equal(manuals[0].revision, 6);
  let assignments = await listAssignments();
  const linkedAssignment = assignments.find(
    (entry) => entry.scope_key === syntheticScope.synthetic,
  );
  assert.equal(linkedAssignment.revision, (assignmentBeforeLink?.revision ?? 0) + 1);
  assert.equal(linkedAssignment.subscription.monthly_cost_minor, DECLARED_MINOR);
  let reportBody = await assertReportTotal(DECLARED_CURRENCY, DECLARED_MINOR, 'linked account');
  assert.equal((reportBody.manual_accounts ?? []).length, 0);
  const linkedReport = reportBody.accounts.find((entry) => entry.person === DECLARED_PERSON);
  assert.equal(linkedReport.subscription.monthly_cost_minor, DECLARED_MINOR);
  assert.equal(linkedReport.windows.length, 0); // no fabricated telemetry
  totalsRegion = await openReports();
  assert.match(await totalsRegion.innerText(), money(DECLARED_MINOR));
  assert.doesNotMatch(await totalsRegion.innerText(), money(DECLARED_MINOR * 2));

  // Reload: the linked state survives a full page reload.
  await page.reload();
  await page
    .getByRole('navigation', {
      name: /Navegação do Manager|Manager navigation|Navegación del Manager/,
    })
    .getByRole('button', {
      name: /Contas e alocações|Accounts and allocations|Cuentas y asignaciones/,
    })
    .click();
  await page
    .getByRole('button', {
      name: /Assinaturas manuais|Manual subscriptions|Suscripciones manuales/,
    })
    .click();
  await page.getByText(/Vinculada|Linked|Vinculada/).waitFor();
  await assertReportTotal(DECLARED_CURRENCY, DECLARED_MINOR, 'after reload');

  // Existing price: the priced account refuses the link and both records stay.
  assert.equal(
    (
      await api('PUT', '/api/v1/manager/assignments', {
        provider: 'codex',
        profile: 'priced',
        scope_key: syntheticScope.priced,
        ownership: 'company',
        assigned_to: DECLARED_PERSON,
        team: DECLARED_TEAM,
        revision: 0,
        subscription: {
          monthly_cost_minor: PRICED_MINOR,
          currency: DECLARED_CURRENCY,
          renewal_date: '2027-02-01',
        },
      })
    ).status(),
    200,
  );
  const conflicted = await (
    await api('PUT', '/api/v1/manager/subscriptions', {
      name: 'Plano concorrente',
      provider: 'codex',
      assigned_to: DECLARED_PERSON,
      team: DECLARED_TEAM,
      plan_label: DECLARED_PLAN,
      ownership: 'company',
      subscription: {
        monthly_cost_minor: DECLARED_MINOR,
        currency: DECLARED_CURRENCY,
        renewal_date: '2027-03-01',
      },
    })
  ).json();
  assert.equal(conflicted.revision, 1);
  assert.equal(
    (
      await api('POST', '/api/v1/manager/subscriptions/link', {
        id: conflicted.id,
        revision: conflicted.revision,
        provider: 'codex',
        profile: 'priced',
        scope_key: syntheticScope.priced,
        assignment_revision: 1,
      })
    ).status(),
    409,
  );
  manuals = await listManuals();
  const conflictedRow = manuals.find((entry) => entry.name === 'Plano concorrente');
  assert.equal(conflictedRow.archived, false);
  assert.equal(conflictedRow.linked_scope, '');
  assert.equal(conflictedRow.revision, 1);
  assignments = await listAssignments();
  assert.equal(
    assignments.find((entry) => entry.scope_key === syntheticScope.priced).subscription
      .monthly_cost_minor,
    PRICED_MINOR,
  );
  assert.equal((await listHistory()).filter((entry) => entry.id === conflicted.id).length, 1);
  assert.equal(
    (
      await api('PUT', '/api/v1/manager/subscriptions', { ...conflictedRow, archived: true })
    ).status(),
    200,
  );
  await assertReportTotal(
    DECLARED_CURRENCY,
    PRICED_MINOR + DECLARED_MINOR,
    'priced account plus linked declaration',
  );

  // The same refusal through the browser: the panel reloads the stored state,
  // clears the selection and leaves both records unchanged.
  const pricedDeclaration = await (
    await api('PUT', '/api/v1/manager/subscriptions', {
      name: 'Plano preço existente',
      provider: 'codex',
      assigned_to: DECLARED_PERSON,
      team: DECLARED_TEAM,
      plan_label: DECLARED_PLAN,
      ownership: 'company',
      subscription: { monthly_cost_minor: DECLARED_MINOR, currency: DECLARED_CURRENCY },
    })
  ).json();
  await page.reload();
  await page
    .getByRole('navigation', {
      name: /Navegação do Manager|Manager navigation|Navegación del Manager/,
    })
    .getByRole('button', {
      name: /Contas e alocações|Accounts and allocations|Cuentas y asignaciones/,
    })
    .click();
  await page
    .getByRole('button', {
      name: /Assinaturas manuais|Manual subscriptions|Suscripciones manuales/,
    })
    .click();
  const pricedRow = page.locator('article').filter({ hasText: 'Plano preço existente' });
  await pricedRow.waitFor();
  const pricedTarget = pricedRow.getByRole('combobox', {
    name: /Selecione a conta verificada|Select verified account|Selecciona la cuenta verificada/,
  });
  await pricedTarget.selectOption({ label: 'codex (priced)' });
  await pricedRow
    .getByRole('button', { name: /Vincular conta|Link account|Vincular cuenta/ })
    .click();
  await page.getByRole('alert').waitFor();
  assert.equal(await pricedTarget.inputValue(), '', 'a conflict clears the account selection');
  manuals = await listManuals();
  const refused = manuals.find((entry) => entry.id === pricedDeclaration.id);
  assert.equal(refused.archived, false);
  assert.equal(refused.linked_scope, '');
  assert.equal(refused.revision, 1);
  assignments = await listAssignments();
  assert.equal(
    assignments.find((entry) => entry.scope_key === syntheticScope.priced).subscription
      .monthly_cost_minor,
    PRICED_MINOR,
  );
  assert.equal(
    (await listHistory()).filter((entry) => entry.id === pricedDeclaration.id).length,
    1,
  );
  assert.equal(
    (await api('PUT', '/api/v1/manager/subscriptions', { ...refused, archived: true })).status(),
    200,
  );
  await assertReportTotal(
    DECLARED_CURRENCY,
    PRICED_MINOR + DECLARED_MINOR,
    'browser refusal keeps both previous records',
  );

  // Concurrency: exactly one of two simultaneous links may win.
  const racer = async (name) =>
    (
      await api('PUT', '/api/v1/manager/subscriptions', {
        name,
        provider: 'codex',
        assigned_to: DECLARED_PERSON,
        team: DECLARED_TEAM,
        ownership: 'company',
        subscription: { monthly_cost_minor: DECLARED_MINOR, currency: DECLARED_CURRENCY },
      })
    ).json();
  const first = await racer('Corrida primeira');
  const second = await racer('Corrida segunda');
  const linkBody = (declaration) => ({
    id: declaration.id,
    revision: declaration.revision,
    provider: 'codex',
    profile: 'parallel',
    scope_key: syntheticScope.parallel,
    assignment_revision: 0,
  });
  const [firstStatus, secondStatus] = (
    await Promise.all([
      api('POST', '/api/v1/manager/subscriptions/link', linkBody(first)),
      api('POST', '/api/v1/manager/subscriptions/link', linkBody(second)),
    ])
  ).map((response) => response.status());
  assert.deepEqual([firstStatus, secondStatus].sort(), [200, 409]);
  manuals = await listManuals();
  const linkedRacers = manuals.filter((entry) => entry.linked_scope === syntheticScope.parallel);
  assert.equal(linkedRacers.length, 1);
  assert.deepEqual(linkedRacers[0].archived, true);
  const losingRacer = manuals.find(
    (entry) => entry.id !== linkedRacers[0].id && entry.name.startsWith('Corrida'),
  );
  assert.equal(losingRacer.archived, false);
  assert.equal(losingRacer.linked_scope, '');
  assert.equal(losingRacer.revision, 1);
  assert.equal(
    (await listHistory()).filter((entry) => entry.name.startsWith('Corrida')).length,
    3, // two declarations and one winning link
  );
  assignments = await listAssignments();
  assert.equal(
    assignments.find((entry) => entry.scope_key === syntheticScope.parallel).revision,
    1,
  );
  assert.equal(
    (
      await api('PUT', '/api/v1/manager/subscriptions', { ...losingRacer, archived: true })
    ).status(),
    200,
  );
  await assertReportTotal(
    DECLARED_CURRENCY,
    PRICED_MINOR + DECLARED_MINOR * 2,
    'one link per account',
  );

  // Failure between the two link writes: the injected trigger aborts the
  // second write and the transaction must keep both previous records.
  const failing = await (
    await api('PUT', '/api/v1/manager/subscriptions', {
      name: 'Plano com falha',
      provider: 'codex',
      assigned_to: DECLARED_PERSON,
      team: DECLARED_TEAM,
      ownership: 'company',
      subscription: { monthly_cost_minor: DECLARED_MINOR, currency: DECLARED_CURRENCY },
    })
  ).json();
  assert.ok(/^[a-f0-9]{32}$/.test(failing.id));
  writeDatabase([
    `CREATE TRIGGER synthetic_link_failure BEFORE INSERT ON manager_assignment_history
     WHEN NEW.scope_key = '${syntheticScope.failure}'
     BEGIN SELECT RAISE(ABORT, 'synthetic failure between writes'); END`,
  ]);
  assert.equal(
    (
      await api('POST', '/api/v1/manager/subscriptions/link', {
        id: failing.id,
        revision: failing.revision,
        provider: 'codex',
        profile: 'failure',
        scope_key: syntheticScope.failure,
        assignment_revision: 0,
      })
    ).status(),
    500,
  );
  manuals = await listManuals();
  const failingRow = manuals.find((entry) => entry.id === failing.id);
  assert.equal(failingRow.archived, false);
  assert.equal(failingRow.linked_scope, '');
  assert.equal(failingRow.revision, 1);
  assert.equal(
    readDatabase(
      `SELECT COUNT(*) AS n FROM manager_assignments WHERE scope_key='${syntheticScope.failure}'`,
    )[0].n,
    0,
  );
  assert.equal(
    readDatabase(
      `SELECT COUNT(*) AS n FROM manager_assignment_history WHERE scope_key='${syntheticScope.failure}'`,
    )[0].n,
    0,
  );
  assert.equal(
    readDatabase(
      `SELECT COUNT(*) AS n FROM manager_manual_subscription_history WHERE id='${failing.id}'`,
    )[0].n,
    1,
  );
  // The unlinked declaration still contributes its amount: the failed link
  // keeps both previous records, so the total does not drop.
  await assertReportTotal(
    DECLARED_CURRENCY,
    FINAL_TOTAL,
    'failure between writes keeps both records',
  );
  writeDatabase([`DROP TRIGGER synthetic_link_failure`]);
  assert.equal(
    (
      await api('POST', '/api/v1/manager/subscriptions/link', {
        id: failing.id,
        revision: failing.revision,
        provider: 'codex',
        profile: 'failure',
        scope_key: syntheticScope.failure,
        assignment_revision: 0,
      })
    ).status(),
    200,
  );
  await assertReportTotal(
    DECLARED_CURRENCY,
    FINAL_TOTAL,
    'retried link after the injected failure',
  );

  // Offline account: removing its credential makes the account offline
  // (connected=false) while its verified scope and declared price remain.
  // Manager LAN mode reads a short-lived inventory snapshot without probing
  // providers, so poll until the snapshot refreshes.
  const waitForReport = async (predicate, label, timeoutMs = 20000) => {
    const deadline = Date.now() + timeoutMs;
    let last;
    do {
      last = await report();
      if (predicate(last)) return last;
      await new Promise((resolve) => setTimeout(resolve, 500));
    } while (Date.now() < deadline);
    throw new Error(`report condition did not become true: ${label}`);
  };
  const reportAccount = (body, name) =>
    (body.accounts ?? []).find((entry) => entry.name === name);
  const syntheticAuth = path.join(dataDir, 'profiles', 'codex', 'synthetic', 'home', 'auth.json');
  renameSync(syntheticAuth, `${syntheticAuth}.offline`);
  reportBody = await waitForReport(
    (body) => reportAccount(body, 'codex (synthetic)')?.connected === false,
    'offline account keeps its verified scope with connected=false',
  );
  const offlineRow = reportAccount(reportBody, 'codex (synthetic)');
  assert.equal(offlineRow.subscription.monthly_cost_minor, DECLARED_MINOR);
  assert.equal(
    (reportBody.manual_accounts ?? []).length,
    0,
    'linked declaration stays deduplicated while the account is offline',
  );
  assert.equal(costTotalsOf(reportBody).totals[DECLARED_CURRENCY], FINAL_TOTAL);
  renameSync(`${syntheticAuth}.offline`, syntheticAuth);
  reportBody = await waitForReport(
    (body) => reportAccount(body, 'codex (synthetic)')?.connected === true,
    'restored account reconnects',
  );
  assert.equal((reportBody.manual_accounts ?? []).length, 0);
  assert.equal(costTotalsOf(reportBody).totals[DECLARED_CURRENCY], FINAL_TOTAL);

  // History, database and CSV must agree on the final state.
  manuals = await listManuals();
  const history = await listHistory();
  assignments = await listAssignments();
  const dbManuals = readDatabase(
    'SELECT id,name,archived,linked_scope,revision,monthly_cost_minor,currency FROM manager_manual_subscriptions ORDER BY name',
  );
  assert.equal(dbManuals.length, manuals.length);
  for (const entry of manuals) {
    const stored = dbManuals.find((row) => row.id === entry.id);
    assert.ok(stored, `${entry.name} must exist in the disposable database`);
    assert.equal(stored.name, entry.name);
    assert.equal(stored.archived, entry.archived ? 1 : 0);
    assert.equal(stored.linked_scope, entry.linked_scope);
    assert.equal(stored.revision, entry.revision);
    assert.equal(stored.monthly_cost_minor, entry.subscription.monthly_cost_minor);
    assert.equal(stored.currency, entry.subscription.currency);
  }
  const dbHistory = readDatabase('SELECT id,revision FROM manager_manual_subscription_history');
  assert.equal(dbHistory.length, history.length);
  const historyKey = (row) => `${row.id}/${row.revision}`;
  assert.deepEqual(new Set(dbHistory.map(historyKey)), new Set(history.map(historyKey)));
  const dbAssignments = readDatabase(
    'SELECT scope_key,revision,monthly_cost_minor,currency FROM manager_assignments ORDER BY scope_key',
  );
  assert.equal(dbAssignments.length, assignments.length);
  const dbAssignmentHistory = readDatabase(
    'SELECT scope_key,revision FROM manager_assignment_history',
  );
  assert.equal(
    dbAssignmentHistory.length,
    (await (await api('GET', '/api/v1/manager/history')).json()).length,
  );
  // One priced source per account: no scope may carry two prices and no
  // active declaration may duplicate a priced account.
  const pricedScopes = dbAssignments.filter((row) => row.monthly_cost_minor != null);
  assert.equal(new Set(pricedScopes.map((row) => row.scope_key)).size, pricedScopes.length);
  const activeUnlinked = manuals.filter((entry) => !entry.archived && !entry.linked_scope);
  assert.equal(activeUnlinked.length, 0);
  const dbTotal = pricedScopes.reduce((sum, row) => sum + row.monthly_cost_minor, 0);
  assert.equal(dbTotal, FINAL_TOTAL);
  reportBody = await report();
  assert.equal(costTotalsOf(reportBody).totals[DECLARED_CURRENCY], dbTotal);
  assert.equal(costTotalsOf(reportBody).unknown, 0);

  // Telemetry stays empty: a declaration never fabricates usage evidence.
  for (const scope of Object.values(syntheticScope)) {
    assert.equal(
      readDatabase(
        `SELECT COUNT(*) AS n FROM capacity_pace_samples WHERE account_scope='${scope}'`,
      )[0].n,
      0,
    );
  }
  assert.equal(readDatabase('SELECT COUNT(*) AS n FROM cost_observations')[0].n, 0);
  assert.equal(readDatabase('SELECT COUNT(*) AS n FROM capacity_observations')[0].n, 0);

  // The browser reports the same numbers after reload and stays responsive.
  await page.reload();
  totalsRegion = await openReports();
  assert.match(await totalsRegion.innerText(), money(FINAL_TOTAL));
  assert.doesNotMatch(await totalsRegion.innerText(), money(DECLARED_MINOR * 2));
  const finalDownload = page.waitForEvent('download');
  await page
    .getByRole('button', {
      name: /Exportar assinaturas CSV|Export subscriptions CSV|Exportar suscripciones CSV/,
    })
    .click();
  const finalCSV = await readFile(await (await finalDownload).path(), 'utf8');
  const finalLines = finalCSV.replace(/^\uFEFF/, '').split('\r\n');
  const expectedRows = financeRowsOf(reportBody).map((row) => expectedSubscriptionLine(row));
  assert.equal(finalLines.length, 1 + expectedRows.length);
  for (const line of expectedRows) assert.ok(finalLines.includes(line), `missing CSV row ${line}`);
  assert.equal(
    finalLines.filter((line) => line.includes(`"${DECLARED_AMOUNT}","${DECLARED_CURRENCY}"`))
      .length,
    3, // the three linked accounts, one price each
  );
  assert.ok(!finalCSV.includes(MONEY_DOUBLE));
  assert.equal(
    finalLines.filter((line) => line.includes(`"${(PRICED_MINOR / 100).toFixed(2)}"`)).length,
    1,
  );

  const inventoryButton = page.getByRole('button', {
    name: /Inventário de contas|Account inventory|Inventario de cuentas/,
  });
  if (await inventoryButton.count()) await inventoryButton.first().click();
  const localeStorageKey = 'iapro:nexus:language:v1';
  const managerDocumentTitles = {
    'pt-BR': 'Manager Nexus',
    en: 'Nexus Manager',
    es: 'Manager Nexus',
  };
  const overviewHeadings = {
    'pt-BR': 'Visão do gestor',
    en: 'Manager overview',
    es: 'Vista del gestor',
  };
  const overviewRefreshPattern = /Atualizar visão|Refresh overview|Actualizar vista/;
  for (const locale of ['pt-BR', 'en', 'es']) {
    await page.evaluate(
      ({ key, language }) => {
        window.localStorage.setItem(key, language);
        window.localStorage.setItem('iapro:nexus:lang:v1', language);
      },
      { key: localeStorageKey, language: locale },
    );
    await page.reload();
    await page.waitForFunction((language) => document.documentElement.lang === language, locale);
    await page.goto(origin + '/manager');
    await page.waitForFunction((language) => document.documentElement.lang === language, locale);
    await page.getByRole('heading', { level: 1, name: overviewHeadings[locale] }).waitFor();
    const refreshOverview = page.getByRole('button', { name: overviewRefreshPattern });
    await refreshOverview.waitFor({ state: 'visible' });
    await refreshOverview.click();
    await page.waitForFunction(() => {
      const refresh = Array.from(document.querySelectorAll('button')).find((button) =>
        /Atualizar visão|Refresh overview|Actualizar vista/.test(button.textContent ?? ''),
      );
      return refresh instanceof HTMLButtonElement && !refresh.disabled;
    });
    for (const title of [
      /Uso observado agora|Observed usage now|Uso observado ahora/,
      /Projeção até a redefinição|Projected at reset|Proyección al restablecimiento/,
      /Fila de atenção|Attention queue|Cola de atención/,
      /Compromissos e renovações|Commitments and renewals|Compromisos y renovaciones/,
    ]) {
      await page.getByRole('heading', { level: 2, name: title }).waitFor();
    }
    assert.equal(await page.title(), managerDocumentTitles[locale]);
    assert.ok(await page.getByRole('heading', { level: 1 }).count());
    assert.equal(await page.getByRole('dialog').count(), 0, 'screenshots require a closed drawer');

    await page.setViewportSize({ width: 1440, height: 900 });
    const desktopAxe = await new AxeBuilder({ page }).analyze();
    assert.deepEqual(
      desktopAxe.violations.map(({ id, impact, description }) => ({ id, impact, description })),
      [],
      `${locale} Manager desktop accessibility violations`,
    );
    await page.screenshot({
      path: path.join(evidenceDir, `manager-${locale}-desktop.png`),
      fullPage: true,
    });
    await page.setViewportSize({ width: 390, height: 844 });
    const mobileWidths = await page.evaluate(() => ({
      document: document.documentElement.scrollWidth,
      viewport: window.innerWidth,
    }));
    assert.ok(
      mobileWidths.document <= mobileWidths.viewport,
      `${locale} mobile page overflows horizontally: ${mobileWidths.document}px > ${mobileWidths.viewport}px`,
    );
    const mobileAxe = await new AxeBuilder({ page }).analyze();
    assert.deepEqual(
      mobileAxe.violations.map(({ id, impact, description }) => ({ id, impact, description })),
      [],
      `${locale} Manager mobile accessibility violations`,
    );
    await page.screenshot({
      path: path.join(evidenceDir, `manager-${locale}-390x844.png`),
      fullPage: true,
    });
  }
  assert.deepEqual(fixture.collectors.pageErrors, []);
  const expectedManagerRequestConsoleErrors = fixture.collectors.consoleErrors.filter((message) =>
    /^Failed to load resource: the server responded with a status of (?:403 \(Forbidden\)|409 \(Conflict\)) \(http:\/\/127\.0\.0\.1:\d+\/api\/v1\/manager\/(?:assignments|subscriptions(?:\/link)?)\)$/.test(
      message,
    ),
  );
  const browserConsoleErrors = fixture.collectors.consoleErrors.filter(
    (message) =>
      !message.startsWith('[http] ') && !expectedManagerRequestConsoleErrors.includes(message),
  );
  assert.deepEqual(browserConsoleErrors, []);
  assert.deepEqual(fixture.collectors.requestFailures, []);
  console.log(
    `PASS Manager link: real authenticated API, synthetic verified account, disposable DB, ` +
      `${DECLARED_CURRENCY} ${DECLARED_AMOUNT} -> 0 -> ${DECLARED_AMOUNT} -> ${DECLARED_AMOUNT} ` +
      `(never ${MONEY_DOUBLE}), drawer conflict/rebase, link concurrency, existing price, offline account, reload, stale ` +
      `revision, injected write failure, history/DB/CSV agreement, no fabricated telemetry and six ` +
      `executive-overview screenshots across PT-BR/EN/ES desktop/mobile with no Axe violations ` +
      `or browser console/request failures.`,
  );
  console.log('Evidence directory: ' + evidenceDir);
} finally {
  await browser?.close();
  await terminateProcess(server);
  rmSync(root, { recursive: true, force: true });
}
