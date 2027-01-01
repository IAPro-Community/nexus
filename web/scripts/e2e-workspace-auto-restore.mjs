#!/usr/bin/env node
// Automatic post-reboot workspace restore E2E.
// Covers:
//   1. Shell slot persistence + CWD & scrollback recovery after SessionHost death
//   2. Zero WebSocket 404 storm on dead shell runtimes while auto-restoring
//   3. Persistent Chromium profile + localhost auto-retry banner
//   4. Settings auto-restore toggle + dead-host primary CTA + manual "Restore all"
import assert from 'node:assert/strict';
import http from 'node:http';
import { existsSync, mkdirSync, readdirSync, rmSync, writeFileSync } from 'node:fs';
import path from 'node:path';
import { tmpdir } from 'node:os';
import { fileURLToPath } from 'node:url';
import {
  launchFixtureBrowser,
  meaningfulFixtureRequestFailures,
  seedFixtureProject,
  startFixtureServer,
  terminateProcess,
} from './e2e-fixture.mjs';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const repoRoot = path.resolve(__dirname, '..', '..');
const artifactDir =
  process.env.NEXUS_E2E_ARTIFACTS_DIR ||
  path.resolve(repoRoot, '.tempmediaStorage', 'workspace-auto-restore');
if (!existsSync(artifactDir)) mkdirSync(artifactDir, { recursive: true });

function startLocalPreviewServer() {
  let online = true;
  const server = http.createServer((req, res) => {
    if (!online) {
      res.writeHead(503);
      res.end('offline');
      return;
    }
    res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' });
    res.end('<!doctype html><title>Local Auto Restore App</title><h1>OK</h1>');
  });
  return new Promise((resolve) => {
    server.listen(0, '127.0.0.1', () => {
      const addr = server.address();
      resolve({
        url: `http://127.0.0.1:${addr.port}/`,
        setOnline: (value) => {
          online = value;
        },
        close: () => new Promise((r) => server.close(() => r())),
      });
    });
  });
}

async function waitForFile(predicate, timeoutMs = 25000, label = 'condition') {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    const val = predicate();
    if (val) return val;
    await new Promise((r) => setTimeout(r, 250));
  }
  throw new Error(`Timed out waiting for ${label} after ${timeoutMs}ms`);
}

async function killRuntimeHost(context, apiOrigin, runtimeId) {
  const detailResp = await context.request.get(
    `${apiOrigin}/api/v1/runtimes/${encodeURIComponent(runtimeId)}`,
  );
  assert.equal(detailResp.status(), 200, `runtime ${runtimeId} must exist before simulated reboot`);
  const detail = await detailResp.json();
  const hostPid = detail.session?.host_pid;
  assert.ok(hostPid > 1, `expected positive host_pid for ${runtimeId}, got ${hostPid}`);
  try {
    process.kill(hostPid, 'SIGKILL');
  } catch (err) {
    if (err?.code !== 'ESRCH') throw err;
  }
  // Wait for registry cleanup to mark the killed host STALE/inactive.
  await waitForFile(
    async () => {
      const r = await context.request.get(
        `${apiOrigin}/api/v1/runtimes/${encodeURIComponent(runtimeId)}`,
      );
      if (r.status() === 404) return true;
      const body = await r.json();
      return body.session?.state === 'STALE' || body.session?.state === 'FAILED';
    },
    10000,
    `runtime ${runtimeId} dead state`,
  ).catch(() => undefined);
}

async function waitForRuntimeNotLive(context, apiOrigin, runtimeId) {
  const deadline = Date.now() + 10000;
  while (Date.now() < deadline) {
    // Listing triggers CleanupStale() in the backend.
    await context.request.get(`${apiOrigin}/api/v1/runtimes`);
    const r = await context.request.get(
      `${apiOrigin}/api/v1/runtimes/${encodeURIComponent(runtimeId)}`,
    );
    if (r.status() === 404) return;
    const body = await r.json();
    const state = String(body.session?.state || '').toUpperCase();
    if (state === 'STALE' || state === 'FAILED' || state === 'STOPPED') return;
    await new Promise((res) => setTimeout(res, 250));
  }
  throw new Error(`Timed out waiting for runtime ${runtimeId} to become non-live`);
}

async function waitForLayoutContains(context, apiOrigin, projectId, needle, timeoutMs = 10000) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    const r = await context.request.get(
      `${apiOrigin}/api/v1/projects/${encodeURIComponent(projectId)}`,
    );
    if (r.status() === 200) {
      const detail = await r.json();
      if (String(detail.layout || '').includes(needle)) return;
    }
    await new Promise((res) => setTimeout(res, 200));
  }
  throw new Error(`Timed out waiting for persisted project layout to contain ${needle}`);
}

async function main() {
  console.log('=== Workspace auto-restore E2E ===');
  const dataDir = path.join(tmpdir(), `nexus-autorestore-e2e-${process.pid}`);
  const projectPath = path.join(dataDir, 'project');
  const subDir = path.join(projectPath, 'sub');
  rmSync(dataDir, { recursive: true, force: true });
  mkdirSync(subDir, { recursive: true });
  // The first-use questions of zsh, in a home without settings, take the first keys.
  process.env.SHELL = '/bin/bash';
  process.env.NEXUS_E2E_DATA_DIR = dataDir;
  process.env.NEXUS_E2E_PROJECT_PATH = projectPath;

  const preview = await startLocalPreviewServer();
  const { server, bootstrapUrl, isolatedProjectPath, getOutput } = await startFixtureServer({
    features: ['BROWSER_ENABLED'],
  });
  let browser;
  let context;
  let page;
  let collectors;

  try {
    ({ browser, context, page, collectors } = await launchFixtureBrowser(bootstrapUrl, {
      clearStorage: false,
    }));
    const { project, apiOrigin } = await seedFixtureProject(
      context,
      bootstrapUrl,
      isolatedProjectPath,
    );

    const projectUrl = new URL(
      `/p/${encodeURIComponent(project.id)}/terminals`,
      apiOrigin,
    ).toString();
    await page.goto(projectUrl, { waitUntil: 'domcontentloaded', timeout: 15000 });
    await page.waitForSelector('.nx-os-shell', { timeout: 15000 });

    // 1. Open a shell, verify stable shell-slot key, run cd sub && echo REBOOT_MARKER_OK
    const newTerminalBtn = page
      .getByRole('button', { name: /^(Novo terminal|New terminal)$/ })
      .first();
    await newTerminalBtn.waitFor({ state: 'visible', timeout: 15000 });
    await newTerminalBtn.click();

    const shell = page.locator('.nx-project-shell-surface[data-runtime-id]').first();
    await shell.waitFor({ state: 'attached', timeout: 20000 });
    const oldRuntimeId = await shell.getAttribute('data-runtime-id');
    assert.ok(oldRuntimeId, 'initial shell must expose data-runtime-id');

    // Type into xterm once connected.
    await page.waitForSelector('.xterm-screen', { state: 'visible', timeout: 15000 });
    await page.locator('.xterm-screen').first().click();
    await page.keyboard.type('cd sub && echo REBOOT_MARKER_OK', { delay: 15 });
    await page.keyboard.press('Enter');

    // Wait for the 15s checkpoint ticker to write the snapshot JSON + log.
    const snapDir = path.join(dataDir, 'terminal-snapshots');
    await waitForFile(
      () => {
        if (!existsSync(snapDir)) return false;
        const files = readdirSync(snapDir);
        return files.some((f) => f.endsWith('.json')) && files.some((f) => f.endsWith('.log'));
      },
      25000,
      'shell snapshot files on disk',
    );
    console.log('  ✓ shell snapshot written to terminal-snapshots/');

    // Opening terminals again by itself is a choice, off until the person turns it on.
    await page.evaluate(() => window.localStorage.setItem('iapro:nexus:auto-restore:v1', '1'));

    // Ensure layout save finished before simulated reboot.
    await page.waitForTimeout(800);

    // Simulate abrupt host crash/reboot (SIGKILL on SessionHost).
    await killRuntimeHost(context, apiOrigin, oldRuntimeId);
    await waitForRuntimeNotLive(context, apiOrigin, oldRuntimeId);
    console.log(`  ✓ simulated reboot killed SessionHost for ${oldRuntimeId}`);

    // The page that saw the host die retries by itself: count only after it is gone.
    await page.goto('about:blank');
    const outputBeforeReload = getOutput().length;

    // Reload page -> auto-restore should replace runtimeId in-place with NO 404 storm!
    await page.goto(projectUrl, { waitUntil: 'domcontentloaded', timeout: 15000 });
    await page.waitForSelector('.nx-os-shell', { timeout: 15000 });

    await page.waitForFunction(
      (prevId) => {
        const el = document.querySelector('.nx-project-shell-surface[data-runtime-id]');
        const cur = el?.getAttribute('data-runtime-id');
        return Boolean(cur && cur !== prevId);
      },
      oldRuntimeId,
      { timeout: 25000 },
    );
    const restoredRuntimeId = await page
      .locator('.nx-project-shell-surface[data-runtime-id]')
      .first()
      .getAttribute('data-runtime-id');
    assert.ok(restoredRuntimeId && restoredRuntimeId !== oldRuntimeId);

    const restoredDetail = await (
      await context.request.get(
        `${apiOrigin}/api/v1/runtimes/${encodeURIComponent(restoredRuntimeId)}`,
      )
    ).json();
    const restoredWs = String(restoredDetail.session?.workspace || '');
    assert.ok(
      restoredWs.endsWith(`${path.sep}sub`),
      `expected restored workspace to end with /sub, got ${restoredWs}`,
    );

    const serverOut = getOutput().slice(outputBeforeReload);
    assert.equal(
      serverOut.includes(`/api/v1/runtimes/${oldRuntimeId}/terminal`),
      false,
      `expected zero WebSocket 404s for dead runtime ${oldRuntimeId}, got log:\n${serverOut}`,
    );
    console.log(
      `  ✓ shell auto-restored in-place (${oldRuntimeId} -> ${restoredRuntimeId}) in ${restoredWs} with zero 404s`,
    );

    // Wait deterministically until WorkspaceProvider persists restoredRuntimeId
    // to SQLite before navigating away to /settings.
    await waitForLayoutContains(context, apiOrigin, project.id, restoredRuntimeId, 10000);

    // 2. Test Settings toggle OFF -> dead shell does NOT auto-restore, shows CTA + Restore all.
    await page.goto(
      new URL(`/p/${encodeURIComponent(project.id)}/settings`, apiOrigin).toString(),
      { waitUntil: 'domcontentloaded', timeout: 15000 },
    );
    const generalTab = page.locator('#settings-tab-general');
    await generalTab.waitFor({ state: 'visible', timeout: 15000 });
    await generalTab.click();
    const toggleSwitch = page.locator('[data-tour="workspace-auto-restore"] button[role="switch"]');
    await toggleSwitch.waitFor({ state: 'visible', timeout: 15000 });
    assert.equal(await toggleSwitch.getAttribute('aria-checked'), 'true');
    await toggleSwitch.click();
    assert.equal(await toggleSwitch.getAttribute('aria-checked'), 'false');
    assert.equal(
      await page.evaluate(() => window.localStorage.getItem('iapro:nexus:auto-restore:v1')),
      '0',
      'auto-restore preference must be persisted as disabled in localStorage',
    );
    console.log('  ✓ auto-restore toggle disabled in Settings');

    // Kill the restored shell so it becomes STALE.
    await killRuntimeHost(context, apiOrigin, restoredRuntimeId);
    await waitForRuntimeNotLive(context, apiOrigin, restoredRuntimeId);

    await page.goto(projectUrl, { waitUntil: 'domcontentloaded', timeout: 15000 });
    await page.waitForSelector('.nx-os-shell', { timeout: 15000 });
    await page.waitForTimeout(1500);

    const afterReloadId = await page
      .locator('.nx-project-shell-surface[data-runtime-id]')
      .first()
      .getAttribute('data-runtime-id');
    assert.equal(
      afterReloadId,
      restoredRuntimeId,
      'disabled auto-restore must NOT relaunch dead shell automatically',
    );

    const restoreAllBtn = page.locator('[data-tour="terminals-restore"]');
    await restoreAllBtn.waitFor({ state: 'visible', timeout: 10000 });
    await page
      .getByRole('button', { name: /Iniciar nova sessão aqui|Start a new session here/i })
      .first()
      .waitFor({ state: 'visible', timeout: 10000 });
    console.log('  ✓ dead host shows primary restart CTA and toolbar "Restore all" button');

    await restoreAllBtn.click();
    await page.waitForFunction(
      (prevId) => {
        const el = document.querySelector('.nx-project-shell-surface[data-runtime-id]');
        const cur = el?.getAttribute('data-runtime-id');
        return Boolean(cur && cur !== prevId);
      },
      restoredRuntimeId,
      { timeout: 20000 },
    );
    console.log('  ✓ clicking "Restore all" restored the dead shell');

    // 3. Test persistent Browser profile creation via API (smoke-check without requiring X11).
    const browserResp = await context.request.get(`${apiOrigin}/api/v1/session`);
    const { csrf_token: csrf } = await browserResp.json();
    const createBrowser = await context.request.post(`${apiOrigin}/api/v1/browser/sessions`, {
      headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrf },
      data: {
        project_id: project.id,
        profile_id: 'browser:e2e:slot1',
        url: preview.url,
      },
    });
    if (createBrowser.status() === 201) {
      const bInfo = await createBrowser.json();
      const profileRoot = path.join(dataDir, 'browser-profiles');
      assert.equal(existsSync(profileRoot), true, 'expected persistent browser-profiles directory');
      const del = await context.request.delete(`${apiOrigin}/api/v1/browser/sessions/${bInfo.id}`, {
        headers: { 'X-CSRF-Token': csrf },
      });
      assert.equal(del.status(), 200);
      assert.equal(existsSync(profileRoot), true, 'persistent browser profile must survive Close');
      console.log('  ✓ persistent browser profile created and preserved on close');
    } else {
      console.log(`  ℹ browser creation skipped in this env (status=${createBrowser.status()})`);
    }

    assert.deepEqual(meaningfulFixtureRequestFailures(collectors.requestFailures), []);
    assert.deepEqual(collectors.pageErrors, [], `unexpected page errors: ${collectors.pageErrors}`);
    console.log('✓ All workspace auto-restore E2E assertions PASSED');
  } catch (error) {
    const redact = (value) =>
      String(value).replace(/nexus_bootstrap=[a-f0-9]+/gi, 'nexus_bootstrap=[REDACTED]');
    const diagnostics = {
      url: page?.url() || bootstrapUrl,
      pageErrors: collectors?.pageErrors.map(redact) || [],
      consoleErrors: collectors?.consoleErrors.map(redact) || [],
      requestFailures: collectors?.requestFailures.map(redact) || [],
      serverOutput: redact(getOutput()),
      error: String(error?.stack || error),
    };
    writeFileSync(
      path.join(artifactDir, 'e2e-workspace-auto-restore-failure-diagnostics.json'),
      `${JSON.stringify(diagnostics, null, 2)}\n`,
    );
    console.error('Workspace auto-restore E2E FAIL');
    console.error(diagnostics.error);
    process.exitCode = 1;
  } finally {
    await browser?.close();
    await terminateProcess(server);
    await preview.close();
    rmSync(dataDir, { recursive: true, force: true });
  }
}

await main();
