#!/usr/bin/env node
// Real local first-run screen, isolated fixture data, responsive screenshots.
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { execFileSync } from 'node:child_process';
import { mkdirSync, rmSync, writeFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import AxeBuilder from '@axe-core/playwright';
import {
  launchFixtureBrowser,
  meaningfulFixtureRequestFailures,
  startFixtureServer,
  terminateProcess,
} from './e2e-fixture.mjs';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../..');
const runId = process.argv[2] || new Date().toISOString().replace(/[:.]/g, '-');
assert.match(runId, /^[a-z0-9][a-z0-9_-]*$/i);
const output = path.join(root, '.tempmediaStorage', 'iapro-design', runId);
const viewports = [
  [320, 568],
  [390, 844],
  [768, 1024],
  [1024, 768],
  [1280, 800],
  [1440, 900],
];

rmSync(output, { recursive: true, force: true });
mkdirSync(output, { recursive: true });
const { server, bootstrapUrl, isolatedDataDir } = await startFixtureServer();
let browser;
try {
  const session = await launchFixtureBrowser(bootstrapUrl, {
    blockServiceWorkers: true,
    clearStorage: true,
    showWelcome: true,
  });
  browser = session.browser;
  const { page, collectors } = session;
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await page.addInitScript(() => {
    window.__nexusCopiedText = '';
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: {
        writeText: async (value) => {
          window.__nexusCopiedText = value;
        },
      },
    });
  });
  await page.goto(bootstrapUrl, { waitUntil: 'domcontentloaded' });
  const dialog = page.getByRole('dialog');
  await dialog.waitFor({ state: 'visible' });
  assert.equal(await page.getByRole('tab').nth(1).getAttribute('aria-selected'), 'true');
  // Without any provider CLI the guide starts from a local folder instead of the
  // provider list. Both are valid first runs: CI hosts have none installed.
  await dialog
    .getByRole('heading', { name: /^(Provedores nesta máquina|Comece com uma pasta local)$/ })
    .waitFor({ state: 'visible' });
  const localLink = page.getByRole('link', { name: /nexus\.localhost/i });
  await localLink.waitFor({ state: 'visible' });
  const localAddress = await localLink.getAttribute('href');
  assert.match(localAddress, /^http:\/\/nexus\.localhost(?::\d+)?\/?$/);
  await page.getByRole('button', { name: 'Copiar' }).click();
  await page.getByRole('button', { name: 'Copiado' }).waitFor({ state: 'visible' });
  assert.equal(await page.evaluate(() => window.__nexusCopiedText), localAddress);
  const localAddressResponse = await page.request.get(localAddress);
  assert.equal(localAddressResponse.status(), 200, 'nexus.localhost must reach the local server');

  const captures = [];
  for (const [width, height] of viewports) {
    await page.setViewportSize({ width, height });
    await localLink.scrollIntoViewIfNeeded();
    await page.evaluate(async () => {
      await document.fonts.ready;
      await new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve)));
    });
    const imagePath = path.join(output, `welcome-quickstart-${width}x${height}.png`);
    const image = await page.screenshot({ path: imagePath, animations: 'disabled' });
    const layout = await page.evaluate(() => {
      const dialogElement = document.querySelector('[role="dialog"]');
      const link = dialogElement?.querySelector('a[href*="nexus.localhost"]');
      const dialogRect = dialogElement?.getBoundingClientRect();
      const linkRect = link?.getBoundingClientRect();
      const copy = dialogElement?.querySelector('[data-tour="welcome-local-setup"] button');
      const copyRect = copy?.getBoundingClientRect();
      return {
        viewport: [innerWidth, innerHeight],
        theme: document.documentElement.dataset.theme,
        documentWidth: document.documentElement.scrollWidth,
        dialog: dialogRect && [dialogRect.x, dialogRect.y, dialogRect.width, dialogRect.height],
        localLink: linkRect && [linkRect.x, linkRect.y, linkRect.width, linkRect.height],
        copyButton: copyRect && [copyRect.x, copyRect.y, copyRect.width, copyRect.height],
      };
    });
    const axe = await new AxeBuilder({ page }).analyze();
    const serious = axe.violations
      .filter((violation) => ['critical', 'serious'].includes(violation.impact))
      .map(({ id, nodes }) => ({ id, targets: nodes.map((node) => node.target) }));
    assert.equal(layout.documentWidth, width, `document horizontal overflow at ${width}px`);
    assert.ok(
      layout.dialog && layout.dialog[0] >= 0 && layout.dialog[0] + layout.dialog[2] <= width + 1,
      `dialog extends beyond viewport at ${width}px: ${JSON.stringify(layout.dialog)}`,
    );
    assert.ok(
      layout.localLink &&
        layout.localLink[0] >= 0 &&
        layout.localLink[0] + layout.localLink[2] <= width + 1,
      `local address extends beyond viewport at ${width}px: ${JSON.stringify(layout.localLink)}`,
    );
    assert.ok(
      layout.copyButton &&
        layout.copyButton[0] >= 0 &&
        layout.copyButton[0] + layout.copyButton[2] <= width + 1 &&
        layout.copyButton[3] >= 44,
      `copy button is clipped or below the touch target at ${width}px: ${JSON.stringify(layout.copyButton)}`,
    );
    assert.equal(
      serious.length,
      0,
      `critical/serious accessibility findings at ${width}px: ${JSON.stringify(serious)} layout=${JSON.stringify(layout)}`,
    );
    captures.push({
      file: path.basename(imagePath),
      sha256: createHash('sha256').update(image).digest('hex'),
      layout,
      axe: serious,
    });
    console.log(path.basename(imagePath), JSON.stringify(layout));
  }

  const report = {
    sourceSha: execFileSync('git', ['rev-parse', 'HEAD'], { cwd: root, encoding: 'utf8' }).trim(),
    runtime: {
      pageErrors: collectors.pageErrors.length,
      // The native Wails shell injects this optional bridge; web fixtures do not.
      consoleErrors: collectors.consoleErrors.filter(
        (message) => !message.includes('/wails/custom.js'),
      ),
      requestFailures: meaningfulFixtureRequestFailures(collectors.requestFailures),
    },
    captures,
  };
  assert.equal(report.runtime.pageErrors, 0);
  assert.equal(
    report.runtime.consoleErrors.length,
    0,
    `browser console errors: ${JSON.stringify(report.runtime.consoleErrors)}`,
  );
  assert.equal(
    report.runtime.requestFailures.length,
    0,
    `browser request failures: ${JSON.stringify(report.runtime.requestFailures)}`,
  );
  writeFileSync(path.join(output, 'report.json'), JSON.stringify(report, null, 2) + '\n');
  console.log(output, JSON.stringify(report.runtime));
} finally {
  await browser?.close().catch(() => {});
  await terminateProcess(server);
  rmSync(isolatedDataDir, { recursive: true, force: true });
}
