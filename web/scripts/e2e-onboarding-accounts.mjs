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
  let allRuntimeReads = 0;
  let fallbackEnabled = true;

  try {
    ({ browser, context, page } = await launchFixtureBrowser(bootstrapUrl));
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
    await context.route('**/api/v1/resources', (route) =>
      route.fulfill(
        json({
          policy: 'BALANCED',
          accounts: [
            {
              id: 'codex:work',
              provider: 'codex',
              profile: 'work',
              display_name: 'Codex work',
              authenticated: true,
              is_default: true,
              available: true,
              quota_remaining: 0,
              quota_total: 0,
              rate_limited: false,
              health: 'healthy',
              last_checked: new Date().toISOString(),
              quota_view: { status: 'UNKNOWN' },
            },
          ],
        }),
      ),
    );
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
        fallbackEnabled = body.automatic_fallback;
      }
      return route.fulfill(
        json({ automatic_fallback: fallbackEnabled, binding_min_remaining: 15 }),
      );
    });

    await page.goto(bootstrapUrl, { waitUntil: 'domcontentloaded', timeout: 15000 });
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
    await page.screenshot({
      path: path.join(screenshotDir, 'accounts-balancing.png'),
      fullPage: true,
    });

    // Remove button is visible on the card without opening a menu.
    await page.getByRole('button', { name: 'Remover conta' }).first().waitFor({
      state: 'visible',
      timeout: 5000,
    });

    // Grouped rail.
    for (const group of ['Projeto', 'Execução', 'Sistema']) {
      await page.getByRole('group', { name: group, exact: true }).first().waitFor({
        state: 'visible',
        timeout: 5000,
      });
    }

    // Guided onboarding.
    await page.evaluate(() => window.dispatchEvent(new CustomEvent('nexus:open-welcome')));
    const dialog = page.getByRole('dialog');
    await dialog.waitFor({ state: 'visible', timeout: 5000 });
    await dialog.getByText('Providers nesta máquina').waitFor({ state: 'visible', timeout: 5000 });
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
