#!/usr/bin/env node
// E2E for the account-balancing surfaces: grouped rail, "in use now" panel,
// automatic switching toggle and the guided first-steps onboarding. Network
// reads that depend on the host machine are mocked; the Core serves the app.
import assert from 'node:assert/strict';
import { existsSync, mkdirSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import {
  launchFixtureBrowser,
  seedFixtureProject,
  startFixtureServer,
  terminateProcess,
} from './e2e-fixture.mjs';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '..', '..');
const screenshotDir =
  process.env.NEXUS_E2E_ARTIFACTS_DIR || path.resolve(repoRoot, '.tempmediaStorage', 'onboarding');
if (!existsSync(screenshotDir)) mkdirSync(screenshotDir, { recursive: true });

const json = (body, status = 200) => ({
  status,
  contentType: 'application/json',
  body: JSON.stringify(body),
});

const runtime = (id, state) => ({
  runtime_id: id,
  provider_id: 'codex',
  profile_id: 'work',
  workspace: '/tmp/fixture',
  pid: 100,
  host_pid: 101,
  state,
  control_level: 'TERMINAL',
  labels: { 'nexus.scope': 'provider' },
});

async function main() {
  console.log('=== Nexus accounts balancing + onboarding E2E ===');
  const { server, bootstrapUrl, isolatedProjectPath } = await startFixtureServer();
  let browser;
  let context;
  let page;
  const preferenceWrites = [];
  const monitoringWrites = [];
  const monitoringHistory = [];
  let allRuntimeReads = 0;
  let fallbackEnabled = true;
  let preventiveSwitchingEnabled = false;
  let monitoringOnly = false;
  let monitoringRevision = 0;

  try {
    ({ browser, context, page } = await launchFixtureBrowser(bootstrapUrl, {
      showWelcome: true,
    }));
    await page.setViewportSize({ width: 1280, height: 900 });

    await context.route('**/api/v1/providers**', (route) =>
      route.fulfill(
        json([
          {
            id: 'codex',
            display_name: 'Codex',
            installed: true,
            version: 'fixture',
            registration_state: 'REGISTERED_AUTHENTICATED',
            control_level: 'FULL',
            capabilities: {},
          },
          {
            id: 'agy',
            display_name: 'AGY',
            installed: true,
            version: 'fixture',
            registration_state: 'PENDING_AUTH',
            control_level: 'FULL',
            capabilities: {},
          },
        ]),
      ),
    );
    const resourcesPayload = () => ({
      can_control: true,
      policy: 'BALANCED',
      accounts: [
        {
          id: 'codex:work',
          provider: 'codex',
          profile: 'work',
          display_name: 'Codex work',
          authenticated: true,
          is_default: true,
          available: !monitoringOnly,
          monitoring_only: monitoringOnly,
          monitoring_revision: monitoringRevision,
          quota_remaining: 0,
          quota_total: 0,
          rate_limited: false,
          health: 'healthy',
          last_checked: new Date().toISOString(),
          quota_view: { status: 'UNKNOWN' },
        },
      ],
    });
    await context.route('**/api/v1/resources/refresh**', (route) =>
      route.fulfill(json(resourcesPayload())),
    );
    await context.route('**/api/v1/resources', (route) => route.fulfill(json(resourcesPayload())));
    await context.route('**/api/v1/profiles/monitoring**', async (route) => {
      if (route.request().method() === 'GET') {
        const url = new URL(route.request().url());
        return route.fulfill(
          json({
            provider: url.searchParams.get('provider') || 'codex',
            profile: url.searchParams.get('profile') || 'work',
            enabled: monitoringOnly,
            revision: monitoringRevision,
            history: monitoringHistory,
          }),
        );
      }
      if (route.request().method() !== 'PUT') return route.fulfill(json({ error: 'method' }, 405));
      const body = route.request().postDataJSON();
      monitoringWrites.push(body);
      if (body.expected_revision !== monitoringRevision) {
        return route.fulfill(
          json(
            {
              error: 'monitoring policy changed; reload the profile',
              current: {
                provider: 'codex',
                profile: 'work',
                enabled: monitoringOnly,
                revision: monitoringRevision,
              },
            },
            409,
          ),
        );
      }
      monitoringOnly = body.enabled === true;
      monitoringRevision += 1;
      monitoringHistory.push({
        revision: monitoringRevision,
        enabled: monitoringOnly,
        actor: 'local-controller',
        changed_at: new Date().toISOString(),
      });
      return route.fulfill(
        json({
          provider: 'codex',
          profile: 'work',
          enabled: monitoringOnly,
          revision: monitoringRevision,
          history: monitoringHistory,
        }),
      );
    });
    await context.route('**/api/v1/runtimes**', (route) => {
      const url = new URL(route.request().url());
      if (route.request().method() !== 'GET') return route.continue();
      if (url.searchParams.get('scope') === 'all') {
        allRuntimeReads += 1;
        return route.fulfill(json([runtime('rt-a', 'RUNNING'), runtime('rt-b', 'WAITING')]));
      }
      return route.fulfill(json([]));
    });
    await context.route('**/api/v1/accounts/preferences', async (route) => {
      if (route.request().method() === 'PUT') {
        const body = route.request().postDataJSON();
        preferenceWrites.push(body);
        if (typeof body.automatic_fallback === 'boolean') {
          fallbackEnabled = body.automatic_fallback;
        }
        if (typeof body.preventive_switching === 'boolean') {
          preventiveSwitchingEnabled = body.preventive_switching;
        }
      }
      return route.fulfill(
        json({
          automatic_fallback: fallbackEnabled,
          preventive_switching: preventiveSwitchingEnabled,
          binding_min_remaining: 15,
          switch_at_used_percent: 90,
        }),
      );
    });

    await page.goto(bootstrapUrl, { waitUntil: 'domcontentloaded', timeout: 15000 });
    // First-run discovery: on a clean installation the welcome guide opens by
    // itself (localStorage is cleared by launchFixtureBrowser). Dismiss it
    // before driving the rail; the guided-onboarding section below reopens it
    // through the same `nexus:open-welcome` event a user entry point uses.
    const autoWelcome = page.getByRole('dialog');
    await autoWelcome.waitFor({ state: 'visible', timeout: 5000 });
    await autoWelcome.getByRole('button', { name: 'Fechar Guia' }).click();
    await autoWelcome.waitFor({ state: 'hidden', timeout: 5000 });
    // launchFixtureBrowser clears localStorage on every navigation; re-seed
    // the "already seen" marker so the workspace shell does not reopen the
    // guide on the next page load (the guided-onboarding section below opens
    // it explicitly via the nexus:open-welcome event).
    await context.addInitScript(() => {
      try {
        window.localStorage.setItem('iapro:welcome:v1:seen', '1');
      } catch (_) {}
    });
    const { project, apiOrigin } = await seedFixtureProject(
      context,
      bootstrapUrl,
      isolatedProjectPath,
    );
    await page.goto(`${apiOrigin}/p/${encodeURIComponent(project.id)}/resources`, {
      waitUntil: 'domcontentloaded',
      timeout: 15000,
    });

    // Balancing panel: accounts in use by terminal sessions + switching toggle.
    const panel = page.locator('[data-tour="usage-balancing"]');
    await panel.waitFor({ state: 'visible', timeout: 15000 });
    await panel.getByText('Em uso agora').waitFor({ state: 'visible', timeout: 5000 });
    await panel.getByText('codex · work').waitFor({ state: 'visible', timeout: 5000 });
    await panel.getByText('2 sessões ativas').waitFor({ state: 'visible', timeout: 5000 });
    await panel.getByText('aguardando você (1)').waitFor({ state: 'visible', timeout: 5000 });
    assert.ok(allRuntimeReads >= 1, 'the panel must ask for provider-scoped runtimes');

    const toggle = panel.getByRole('switch', { name: /Troca automática de conta/ });
    assert.equal(await toggle.getAttribute('aria-checked'), 'true');
    await toggle.click();
    await page.getByText('Troca automática desligada').waitFor({ state: 'visible', timeout: 5000 });
    assert.deepEqual(preferenceWrites, [{ automatic_fallback: false }]);
    assert.equal(await toggle.getAttribute('aria-checked'), 'false');

    const preventiveToggle = panel.getByRole('switch', {
      name: /Troca preventiva perto do limite/,
    });
    assert.equal(await preventiveToggle.getAttribute('aria-checked'), 'false');
    await preventiveToggle.click();
    await page.getByText('Troca preventiva ligada').waitFor({ state: 'visible', timeout: 5000 });
    assert.deepEqual(preferenceWrites, [
      { automatic_fallback: false },
      { preventive_switching: true },
    ]);
    assert.equal(await preventiveToggle.getAttribute('aria-checked'), 'true');
    await page.screenshot({
      path: path.join(screenshotDir, 'accounts-balancing.png'),
      fullPage: true,
    });

    // Remove button is visible on the card without opening a menu.
    await page.getByRole('button', { name: 'Remover conta' }).first().waitFor({
      state: 'visible',
      timeout: 5000,
    });

    // Monitoring policy: the authorized controller reserves the profile, sees
    // the reserved badge without a terminal action, then reactivates it after
    // the explicit confirmation.
    const card = page.locator('article').filter({ hasText: 'Codex work' }).first();
    await card.waitFor({ state: 'visible', timeout: 5000 });
    await card.getByRole('button', { name: 'Ações' }).click();
    await page.getByRole('menuitem', { name: 'Reservar para monitoramento' }).click();
    await page
      .getByText('Perfil reservado para monitoramento.')
      .waitFor({ state: 'visible', timeout: 5000 });
    const reservedCard = page.locator('article').filter({ hasText: 'Codex work' }).first();
    await reservedCard
      .getByText('Somente monitoramento')
      .waitFor({ state: 'visible', timeout: 5000 });
    await page.screenshot({
      path: path.join(screenshotDir, 'accounts-monitoring-reserved.png'),
      fullPage: true,
    });
    assert.equal(monitoringWrites.length, 1);
    assert.deepEqual(monitoringWrites[0], {
      provider: 'codex',
      profile: 'work',
      enabled: true,
      expected_revision: 0,
    });
    await reservedCard.getByRole('button', { name: 'Ações' }).click();
    assert.equal(
      await page.getByRole('menuitem', { name: 'Abrir terminal' }).count(),
      0,
      'a reserved profile must not offer terminal launch',
    );
    await page.getByRole('menuitem', { name: 'Permitir execução' }).click();
    await page
      .getByText('Nenhuma sessão ativa será interrompida.')
      .waitFor({ state: 'visible', timeout: 5000 });
    await page.getByRole('alertdialog').getByRole('button', { name: 'Permitir execução' }).click();
    await page
      .getByText('Execução permitida neste perfil.')
      .waitFor({ state: 'visible', timeout: 5000 });
    const allowedCard = page.locator('article').filter({ hasText: 'Codex work' }).first();
    await allowedCard.waitFor({ state: 'visible', timeout: 5000 });
    assert.equal(await allowedCard.getByText('Somente monitoramento').count(), 0);
    assert.equal(monitoringWrites.length, 2);
    assert.deepEqual(monitoringWrites[1], {
      provider: 'codex',
      profile: 'work',
      enabled: false,
      expected_revision: 1,
    });
    await page.screenshot({
      path: path.join(screenshotDir, 'accounts-monitoring-reactivated.png'),
      fullPage: true,
    });

    // Grouped rail.
    for (const group of ['Trabalho do dia', 'Registros', 'Sistema']) {
      await page.getByRole('list', { name: group, exact: true }).first().waitFor({
        state: 'visible',
        timeout: 5000,
      });
    }

    // Guided onboarding.
    await page.evaluate(() => window.dispatchEvent(new CustomEvent('nexus:open-welcome')));
    const dialog = page.getByRole('dialog');
    await dialog.waitFor({ state: 'visible', timeout: 5000 });
    // The step list and the section title use the Portuguese term: "Providers"
    // in English inside a pt-BR wizard was a real leak caught by the desktop
    // screenshot review.
    await dialog.getByText('Provedores nesta máquina').waitFor({ state: 'visible', timeout: 5000 });
    // The step chip renders the number and the label in separate spans, so match
    // the list item instead of a concatenated string.
    await dialog
      .getByRole('listitem')
      .filter({ hasText: 'Provedores' })
      .first()
      .waitFor({ state: 'visible', timeout: 5000 });
    await dialog.getByText('Etapa 1 de 5').waitFor({ state: 'visible', timeout: 5000 });
    await dialog.getByText('precisa de login').waitFor({ state: 'visible', timeout: 5000 });
    await page.screenshot({ path: path.join(screenshotDir, 'onboarding-step-1.png') });

    await dialog.getByRole('button', { name: 'Avançar' }).click();
    await dialog.getByText('Conecte suas contas').waitFor({ state: 'visible', timeout: 5000 });
    await dialog.getByRole('button', { name: 'Importar logins existentes' }).waitFor({
      state: 'visible',
      timeout: 5000,
    });

    await dialog.getByRole('button', { name: 'Avançar' }).click();
    const choices = dialog.getByRole('radiogroup');
    await choices.waitFor({ state: 'visible', timeout: 5000 });
    await dialog.getByRole('radio', { name: /Pelo terminal/ }).click();
    assert.equal(
      await dialog.getByRole('radio', { name: /Pelo terminal/ }).getAttribute('aria-checked'),
      'true',
    );
    await page.screenshot({ path: path.join(screenshotDir, 'onboarding-step-3.png') });

    await dialog.getByRole('button', { name: 'Avançar' }).click();
    await dialog.getByRole('switch', { name: /Troca automática de conta/ }).waitFor({
      state: 'visible',
      timeout: 5000,
    });

    await dialog.getByRole('button', { name: 'Avançar' }).click();
    await dialog.getByText('nexus explain codex').waitFor({ state: 'visible', timeout: 5000 });
    await dialog.getByRole('button', { name: 'Abrir Contas' }).waitFor({
      state: 'visible',
      timeout: 5000,
    });
    await page.screenshot({ path: path.join(screenshotDir, 'onboarding-done.png') });

    console.log('Accounts balancing + onboarding E2E: PASS');
  } catch (error) {
    if (page) {
      await page
        .screenshot({ path: path.join(screenshotDir, 'failure.png'), fullPage: true })
        .catch(() => undefined);
    }
    throw error;
  } finally {
    if (browser) await browser.close().catch(() => undefined);
    await terminateProcess(server);
  }
}

main().catch((error) => {
  console.error(error);
  process.exit(1);
});
