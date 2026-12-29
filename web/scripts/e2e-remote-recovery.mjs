#!/usr/bin/env node
// Remote Connect restart recovery Settings E2E & Visual QA script.
// Covers:
//   1. Renders RemoteRecoveryCard inside Settings -> Remote Access
//   2. Displays background service status badges and CLI install/seal commands
//   3. Saves a Named Tunnel config, reloads, verifies persistence without echoing token
//   4. Removes the saved Named Tunnel config cleanly
//   5. Captures real screenshots at mobile (390x844), tablet (768x1024), and desktop (1440x900)
import assert from 'node:assert/strict';
import { existsSync, mkdirSync, rmSync } from 'node:fs';
import path from 'node:path';
import { tmpdir } from 'node:os';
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
const artifactDir =
  process.env.NEXUS_E2E_ARTIFACTS_DIR ||
  path.resolve(repoRoot, '.tempmediaStorage', 'remote-recovery-qa');
if (!existsSync(artifactDir)) mkdirSync(artifactDir, { recursive: true });

const SAMPLE_TOKEN = 'eyJhIjoiZXhhbXBsZS10b2tlbi12YWx1ZS0xMjM0NTY3ODkifQ';
const SAMPLE_HOST = 'nexus.example.com';

async function checkNoHorizontalOverflow(page, label) {
  const overflow = await page.evaluate(() => {
    const doc = document.documentElement;
    return doc.scrollWidth - doc.clientWidth;
  });
  assert.ok(overflow <= 2, `${label}: unexpected horizontal overflow of ${overflow}px`);
}

async function main() {
  console.log('=== Remote recovery Settings E2E & Visual QA ===');
  const dataDir = path.join(tmpdir(), `nexus-remote-recovery-e2e-${process.pid}`);
  const projectPath = path.join(dataDir, 'project');
  rmSync(dataDir, { recursive: true, force: true });
  mkdirSync(projectPath, { recursive: true });
  process.env.NEXUS_E2E_DATA_DIR = dataDir;
  process.env.NEXUS_E2E_PROJECT_PATH = projectPath;

  const { server, bootstrapUrl, isolatedProjectPath } = await startFixtureServer();
  let browser;
  let context;
  let page;

  try {
    ({ browser, context, page } = await launchFixtureBrowser(bootstrapUrl, {
      clearStorage: false,
    }));
    const { project, apiOrigin } = await seedFixtureProject(
      context,
      bootstrapUrl,
      isolatedProjectPath,
    );

    const settingsUrl = new URL(`/p/${encodeURIComponent(project.id)}/settings`, apiOrigin).toString();
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.goto(settingsUrl, { waitUntil: 'domcontentloaded', timeout: 15000 });
    const remoteTab = page.locator('#settings-tab-remote');
    await remoteTab.waitFor({ state: 'visible', timeout: 15000 });
    await remoteTab.click();

    const recoveryCard = page.locator('[data-tour="remote-recovery-card"]');
    await recoveryCard.waitFor({ state: 'visible', timeout: 15000 });
    await recoveryCard.scrollIntoViewIfNeeded();
    await page.waitForTimeout(300);

    // Verify service status badges, CLI commands, and real localized copy (no raw i18n keys).
    const cardText = await recoveryCard.innerText();
    assert.equal(cardText.includes('settings.remote.recovery.'), false, `raw i18n key leaked:\n${cardText}`);
    assert.ok(cardText.includes('nexus service install --enable-remote'), 'missing service install command');
    assert.ok(cardText.includes('nexus tunnel seal-headless'), 'missing seal-headless command');
    console.log('  ✓ background service status, localized copy, and CLI commands rendered');

    // Save Named Tunnel configuration via UI.
    const hostInput = recoveryCard.locator('input[placeholder="nexus.example.com"]');
    const tokenInput = recoveryCard.locator('input[type="password"]');
    await hostInput.fill(SAMPLE_HOST);
    await tokenInput.fill(SAMPLE_TOKEN);
    await recoveryCard.locator('button[type="submit"]').click();
    await page.waitForFunction(
      () => {
        const card = document.querySelector('[data-tour="remote-recovery-card"]');
        const input = card?.querySelector('input[type="password"]');
        return Boolean(input && input.value === '');
      },
      null,
      { timeout: 10000 },
    );

    // Reload and confirm backend persisted hostname without exposing token.
    await page.goto(settingsUrl, { waitUntil: 'domcontentloaded', timeout: 15000 });
    await page.locator('#settings-tab-remote').click();
    await recoveryCard.waitFor({ state: 'visible', timeout: 15000 });
    await recoveryCard.scrollIntoViewIfNeeded();
    await page.waitForTimeout(400);

    const statusResp = await context.request.get(`${apiOrigin}/api/v1/tunnel/status`);
    assert.equal(statusResp.status(), 200);
    const statusJson = await statusResp.json();
    assert.equal(statusJson.named_tunnel_configured, true);
    assert.equal(statusJson.named_hostname, SAMPLE_HOST);
    assert.equal(statusJson.named_tunnel_source, 'saved');
    const bodyText = await page.locator('body').innerText();
    assert.equal(bodyText.includes(SAMPLE_TOKEN), false, 'token must never be rendered in UI');
    console.log('  ✓ Named Tunnel config persisted across reload without exposing token');

    // Capture Visual QA screenshots at desktop, tablet, and mobile viewports.
    for (const vp of [
      { name: 'desktop-1440x900', width: 1440, height: 900 },
      { name: 'tablet-768x1024', width: 768, height: 1024 },
      { name: 'mobile-390x844', width: 390, height: 844 },
    ]) {
      await page.setViewportSize({ width: vp.width, height: vp.height });
      await recoveryCard.scrollIntoViewIfNeeded();
      await page.waitForTimeout(250);
      await checkNoHorizontalOverflow(page, vp.name);
      await recoveryCard.screenshot({ path: path.join(artifactDir, `recovery-card-${vp.name}.png`) });
      await page.screenshot({ path: path.join(artifactDir, `settings-remote-${vp.name}.png`) });
      console.log(`  ✓ screenshot saved (${vp.name}, no horizontal overflow)`);
    }

    // Delete saved Named Tunnel config and verify removal.
    await page.setViewportSize({ width: 1440, height: 900 });
    await recoveryCard.scrollIntoViewIfNeeded();
    const removeBtn = recoveryCard.getByRole('button', { name: /Remover configuração|Remove configuration|Eliminar configuración/i });
    await removeBtn.click();
    const dialog = page.locator('[role="dialog"], [role="alertdialog"]');
    await dialog.waitFor({ state: 'visible', timeout: 5000 });
    await dialog.getByRole('button', { name: /Remover configuração|Remove configuration|Eliminar configuración/i }).click();
    await page.waitForTimeout(500);
    const afterResp = await context.request.get(`${apiOrigin}/api/v1/tunnel/status`);
    const afterJson = await afterResp.json();
    assert.equal(afterJson.named_tunnel_configured, false);
    console.log('  ✓ Named Tunnel config removed cleanly');

    console.log(`✓ Remote recovery E2E & Visual QA PASSED (artifacts: ${artifactDir})`);
  } finally {
    await browser?.close().catch(() => undefined);
    await terminateProcess(server).catch(() => undefined);
    rmSync(dataDir, { recursive: true, force: true });
  }
}

main().catch((err) => {
  console.error('Remote recovery E2E FAIL');
  console.error(err);
  process.exit(1);
});
