#!/usr/bin/env node
import assert from 'node:assert/strict';
import { existsSync, mkdirSync, rmSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import {
  launchFixtureBrowser,
  seedFixtureProject,
  startFixtureServer,
  terminateProcess,
} from './e2e-fixture.mjs';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const repoRoot = path.resolve(__dirname, '..', '..');
const screenshotDir =
  process.env.NEXUS_E2E_ARTIFACTS_DIR || path.resolve(repoRoot, '.tempmediaStorage', 'first-run');
if (!existsSync(screenshotDir)) mkdirSync(screenshotDir, { recursive: true });

async function main() {
  console.log('=== Nexus first-run host-session import E2E ===');
  const { server, bootstrapUrl, isolatedDataDir, isolatedProjectPath, getOutput } =
    await startFixtureServer();
  let browser;
  let context;
  let page;
  let firstRunImportRequests = 0;
  let usageImportRequests = 0;
  let quickConnectRequests = 0;
  let usageResourceReads = 0;
  const directSetupRequests = [];
  let directSetupAgentId = '';
  let cancelledSetupAgentId = '';

  try {
    ({ browser, context, page } = await launchFixtureBrowser(bootstrapUrl));
    page.on('request', (request) => {
      const pathname = new URL(request.url()).pathname;
      const method = request.method();
      if (method === 'POST' && /\/api\/v1\/projects\/[^/]+\/agents$/.test(pathname)) {
        directSetupRequests.push('create');
      } else if (method === 'POST' && pathname === '/api/v1/resources/select') {
        directSetupRequests.push('select-resource');
      } else if (method === 'POST' && pathname.endsWith('/config/apply')) {
        directSetupRequests.push('apply-config');
      } else if (method === 'POST' && pathname.endsWith('/start')) {
        directSetupRequests.push('start');
      } else if (method === 'POST' && pathname.endsWith('/stop')) {
        directSetupRequests.push('stop');
      } else if (method === 'DELETE' && /\/api\/v1\/agents\/[^/]+$/.test(pathname)) {
        directSetupRequests.push('delete');
      }
    });
    await page.setViewportSize({ width: 1280, height: 800 });
    await context.route('**/api/v1/providers**', (route) => {
      if (route.request().method() === 'POST') {
        quickConnectRequests += 1;
        return route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify({
            profile: { provider: 'codex', name: 'codex' },
            state: 'READY',
            auth_source: { origin: 'host' },
          }),
        });
      }
      return route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify([
          {
            id: 'codex',
            installed: true,
            version: 'fixture',
            registration_state: quickConnectRequests ? 'READY' : 'PENDING_AUTH',
            control_level: 'FULL',
            capabilities: {},
            host_session: quickConnectRequests
              ? undefined
              : { provider: 'codex', installed: true, available: true, email: 'dev@example.test' },
          },
        ]),
      });
    });
    await context.route('**/api/v1/system/doctor**', (route) =>
      route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          schema: 'fixture',
          generated_at: new Date().toISOString(),
          version: 'fixture',
          os: 'linux',
          arch: 'amd64',
          checks: [],
          providers: {},
          credentials: { status: 'UNKNOWN', mechanism: 'fixture' },
        }),
      }),
    );
    await context.route('**/api/v1/profiles/import-host-sessions**', (route) => {
      if (new URL(page.url()).pathname.endsWith('/resources')) usageImportRequests += 1;
      else firstRunImportRequests += 1;
      return route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          results: [
            { provider: 'codex', profile: 'default', status: 'IMPORTED' },
            { provider: 'claude', status: 'NO_SESSION' },
            { provider: 'gemini', status: 'FAILED' },
          ],
        }),
      });
    });
    await context.route('**/api/v1/resources', (route) => {
      usageResourceReads += 1;
      const accounts =
        usageImportRequests || quickConnectRequests
          ? [
              {
                id: 'codex:default',
                provider: 'codex',
                profile: 'default',
                display_name: 'Codex fixture',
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
            ]
          : [];
      return route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({ accounts, policy: 'BALANCED' }),
      });
    });

    await page.goto(bootstrapUrl, { waitUntil: 'domcontentloaded', timeout: 15000 });
    await page.locator('[data-testid="project-hub-root"]').waitFor({
      state: 'visible',
      timeout: 10000,
    });
    const brandMark = await page
      .locator('[data-testid="project-hub-root"] .nx-brand-mark--hero')
      .boundingBox();
    assert.ok(
      brandMark && brandMark.y >= 0 && brandMark.y + brandMark.height <= 800,
      'the first-run brand mark must stay within the viewport',
    );
    const importButton = page.getByRole('button', { name: 'Importar sessões existentes' });
    await importButton.waitFor({ state: 'visible', timeout: 10000 });
    await page.getByRole('button', { name: 'Guia de primeiros passos' }).click();
    // The guide starts at the folder and does not go on without one. Its account
    // step is covered by e2e-noob-first-run.mjs.
    const next = page.getByRole('button', { name: 'Avançar' });
    await next.waitFor({ state: 'visible', timeout: 5000 });
    assert.equal(await next.isDisabled(), true, 'the guide must ask for a folder first');
    await page.keyboard.press('Escape');
    await next.waitFor({ state: 'hidden', timeout: 5000 });
    assert.equal(firstRunImportRequests, 0);
    assert.equal(quickConnectRequests, 0);
    await page.screenshot({ path: path.join(screenshotDir, 'hub-accounts.png') });
    await importButton.click();

    const result = page.getByRole('status').filter({ hasText: 'Importação concluída:' });
    await result.waitFor({ state: 'visible', timeout: 5000 });
    const resultText = await result.innerText();
    assert.match(resultText, /1 importadas/);
    assert.match(resultText, /1 sem sessão importável/);
    assert.match(resultText, /1 falharam/);
    assert.equal(firstRunImportRequests, 1, 'first-run import must call the endpoint once');
    await page.screenshot({
      path: path.join(screenshotDir, 'first-run-layout.png'),
      fullPage: true,
    });
    await result.screenshot({ path: path.join(screenshotDir, 'first-run-import-result.png') });

    const { project, apiOrigin } = await seedFixtureProject(
      context,
      bootstrapUrl,
      isolatedProjectPath,
    );
    await page.goto(`${apiOrigin}/p/${encodeURIComponent(project.id)}/resources`, {
      waitUntil: 'domcontentloaded',
      timeout: 15000,
    });
    const discovery = page.locator('[data-tour="usage-provider-discovery"]');
    await discovery.waitFor({ state: 'visible', timeout: 10000 });
    await page.screenshot({
      path: path.join(screenshotDir, 'usage-host-session-discovery.png'),
      fullPage: true,
    });
    await page.setViewportSize({ width: 390, height: 844 });
    const mobileWidth = await page.evaluate(() => ({
      document: document.documentElement.scrollWidth,
      viewport: document.documentElement.clientWidth,
    }));
    assert.ok(
      mobileWidth.document <= mobileWidth.viewport,
      `Usage / Accounts must not overflow horizontally at 390px: ${JSON.stringify(mobileWidth)}`,
    );
    await page.screenshot({
      path: path.join(screenshotDir, 'usage-host-session-discovery-mobile.png'),
      fullPage: true,
    });
    await page.setViewportSize({ width: 1280, height: 800 });
    const quickConnect = page.getByRole('button', { name: 'Conectar com 1 clique' });
    await quickConnect.waitFor({ state: 'visible', timeout: 5000 });
    // Old or damaged preferences must not hide provider accounts.
    await page.evaluate(() => localStorage.setItem('nexus.usage.linkedAccounts', '{}'));
    await quickConnect.click();
    await page.getByText('Conta de codex conectada com sucesso!').waitFor({
      state: 'visible',
      timeout: 5000,
    });
    assert.equal(quickConnectRequests, 1, 'host-session connect must register once');
    await page.getByText('Codex fixture', { exact: true }).waitFor({
      state: 'visible',
      timeout: 5000,
    });

    const usageImportButton = page.getByTestId('usage-import-host-sessions');
    await usageImportButton.waitFor({ state: 'visible', timeout: 15000 });
    await usageImportButton.click();

    const usageResult = page.getByRole('status').filter({ hasText: 'Importação concluída:' });
    await usageResult.waitFor({ state: 'visible', timeout: 5000 });
    await page.getByText('Codex fixture', { exact: true }).waitFor({
      state: 'visible',
      timeout: 5000,
    });
    assert.equal(usageImportRequests, 1, 'Usage / Accounts must call the import endpoint once');
    assert.ok(usageResourceReads >= 2, 'Usage / Accounts must refresh profiles after import');
    await page.screenshot({
      path: path.join(screenshotDir, 'usage-accounts-host-session-import.png'),
      fullPage: true,
    });

    await context.route('**/api/v1/resources/select', async (route) => {
      // Keep only resource allocation deterministic. Agent creation, config
      // validation, deletion, and runtime inspection use the real Core API.
      const agentsResponse = await context.request.get(
        `${apiOrigin}/api/v1/projects/${project.id}/agents`,
      );
      assert.equal(agentsResponse.status(), 200, 'Core API must list the created Agent');
      const agents = await agentsResponse.json();
      assert.equal(agents.length, 1, 'the Agent must exist before config validation');
      directSetupAgentId = agents[0].id;
      assert.ok(directSetupAgentId, 'Core API must return the real Agent ID');
      return route.fulfill({ status: 200, contentType: 'application/json', body: '{}' });
    });
    await page.evaluate(() => window.dispatchEvent(new CustomEvent('nexus:new-ai-session')));
    const directDialog = page.getByRole('dialog');
    await directDialog.waitFor({ state: 'visible', timeout: 5000 });
    await directDialog.getByRole('radio', { name: /Codex fixture/ }).click();
    await directDialog.getByRole('textbox').first().fill('Fixture Direct Agent');
    await directDialog.getByRole('button', { name: /^Iniciar$/i }).click();
    await directDialog.getByText('resource codex:default was not found').waitFor({
      state: 'visible',
      timeout: 5000,
    });
    assert.deepEqual(
      directSetupRequests,
      ['create', 'select-resource', 'apply-config', 'delete'],
      'Core API config rejection must delete the created Agent without starting a PTY',
    );
    const remainingAgentsResponse = await context.request.get(
      `${apiOrigin}/api/v1/projects/${project.id}/agents`,
    );
    assert.equal(remainingAgentsResponse.status(), 200);
    const remainingAgents = await remainingAgentsResponse.json();
    assert.equal(
      remainingAgents.some((candidate) => candidate.id === directSetupAgentId),
      false,
      'the Core API must confirm compensating deletion removed the Agent',
    );
    const runtimesResponse = await context.request.get(`${apiOrigin}/api/v1/runtimes`);
    assert.equal(runtimesResponse.status(), 200);
    const runtimes = await runtimesResponse.json();
    assert.equal(
      runtimes.some((runtime) => runtime.agent_id === directSetupAgentId),
      false,
      'pre-start failure must leave no runtime or PTY for the deleted Agent',
    );

    await context.unroute('**/api/v1/resources/select');
    await context.route('**/api/v1/resources/select', (route) =>
      route.fulfill({ status: 200, contentType: 'application/json', body: '{}' }),
    );
    await context.route('**/api/v1/agents/*/config/apply', (route) =>
      route.fulfill({ status: 200, contentType: 'application/json', body: '{"impact":{}}' }),
    );
    let releaseStartResponse;
    let startRequestReached = () => {};
    const startReached = new Promise((resolve) => {
      startRequestReached = resolve;
    });
    await context.route('**/api/v1/agents/*/start', async (route) => {
      cancelledSetupAgentId = new URL(route.request().url()).pathname.split('/')[4] || '';
      startRequestReached();
      await new Promise((resolve) => {
        releaseStartResponse = resolve;
      });
      return route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          runtime: { runtime_id: 'fixture-direct-cancel-runtime', state: 'RUNNING' },
        }),
      });
    });
    directSetupRequests.length = 0;
    await page.setViewportSize({ width: 390, height: 844 });
    await page.evaluate(() => window.dispatchEvent(new CustomEvent('nexus:new-ai-session')));
    const cancellingDialog = page.getByRole('dialog');
    await cancellingDialog.waitFor({ state: 'visible', timeout: 5000 });
    await cancellingDialog.getByRole('radio', { name: /Codex fixture/ }).click();
    await cancellingDialog.getByRole('textbox').first().fill('Cancelable Direct Agent');
    await cancellingDialog.getByRole('button', { name: /^Iniciar$/i }).click();
    await startReached;
    await cancellingDialog.getByRole('button', { name: 'Cancelar' }).click();
    await cancellingDialog.getByText(/Aguardando a conclusão da configuração/).waitFor({
      state: 'visible',
      timeout: 5000,
    });
    const cancelMobileWidth = await page.evaluate(() => ({
      document: document.documentElement.scrollWidth,
      viewport: document.documentElement.clientWidth,
    }));
    assert.ok(
      cancelMobileWidth.document <= cancelMobileWidth.viewport,
      `Direct session cancellation must not overflow at 390px: ${JSON.stringify(cancelMobileWidth)}`,
    );
    await page.screenshot({
      path: path.join(screenshotDir, 'direct-session-cancel-mobile.png'),
      fullPage: true,
    });
    releaseStartResponse?.();
    await cancellingDialog.waitFor({ state: 'hidden', timeout: 10000 });
    await page.setViewportSize({ width: 1280, height: 800 });
    assert.deepEqual(
      directSetupRequests,
      ['create', 'select-resource', 'apply-config', 'start', 'stop', 'delete'],
      'cancel during start must wait, stop the runtime and only then delete the Agent',
    );
    const cancelledAgentsResponse = await context.request.get(
      `${apiOrigin}/api/v1/projects/${project.id}/agents`,
    );
    assert.equal(cancelledAgentsResponse.status(), 200);
    assert.deepEqual(await cancelledAgentsResponse.json(), []);
    const cancelledRuntimesResponse = await context.request.get(`${apiOrigin}/api/v1/runtimes`);
    assert.equal(cancelledRuntimesResponse.status(), 200);
    const cancelledRuntimes = await cancelledRuntimesResponse.json();
    assert.equal(
      cancelledRuntimes.some((runtime) => runtime.agent_id === cancelledSetupAgentId),
      false,
      'cancelled setup must not leave a runtime attached to the deleted Agent',
    );

    console.log('First-run host-session import feedback E2E: PASS');
    console.log('Usage / Accounts host-session discovery and quick-connect E2E: PASS');
    console.log('Usage / Accounts host-session import and profile refresh E2E: PASS');
    console.log('Direct session pre-start rollback E2E (real Core create/config/delete): PASS');
    console.log('Direct session in-flight cancellation E2E (stop then delete): PASS');
  } catch (error) {
    console.error(`First-run import E2E server output:\n${getOutput()}`);
    throw error;
  } finally {
    if (context) await context.close().catch(() => {});
    if (browser) await browser.close().catch(() => {});
    await terminateProcess(server);
    if (!process.env.NEXUS_E2E_DATA_DIR && isolatedDataDir) {
      rmSync(isolatedDataDir, { recursive: true, force: true });
    }
  }
}

main().catch((error) => {
  console.error(`First-run host-session import E2E: FAIL: ${error?.stack || error}`);
  process.exit(1);
});
