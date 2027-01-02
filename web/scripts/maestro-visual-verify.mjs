#!/usr/bin/env node
import { spawn, spawnSync } from 'node:child_process';
import assert from 'node:assert/strict';
import { existsSync, mkdirSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { chromium } from 'playwright';
import { ensureNexusBinary, nexusBinaryPath } from './e2e-platform.mjs';
import { terminateProcess, terminateProcessOnExit } from './e2e-fixture.mjs';
import AxeBuilder from '@axe-core/playwright';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../..');
const output = path.join(root, '.tempmediaStorage', 'maestro');
mkdirSync(output, { recursive: true });

const binPath = nexusBinaryPath(root);
ensureNexusBinary(root);

const server = spawn(binPath, ['web', '--port', '0', '--listen', '127.0.0.1', '--no-open'], {
  cwd: root,
  detached: true,
  stdio: 'ignore',
});

const stop = async () => {
  await terminateProcess(server);
};
process.on('exit', () => terminateProcessOnExit(server));

// The server no longer prints its access link; the CLI hands it out instead.
const deadline = Date.now() + 12000;
let bootstrap = '';
while (!bootstrap && Date.now() < deadline) {
  await new Promise((resolve) => setTimeout(resolve, 150));
  const { stdout } = spawnSync(binPath, ['web', 'url'], { cwd: root, encoding: 'utf8' });
  if (/nexus_bootstrap=/.test(stdout || '')) bootstrap = stdout.trim();
}
if (!bootstrap) throw new Error('Timed out waiting for Nexus bootstrap');

const browser = await chromium.launch({
  executablePath: existsSync('/usr/bin/google-chrome') ? '/usr/bin/google-chrome' : undefined,
  headless: true,
  args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage'],
});
const context = await browser.newContext({ viewport: { width: 1440, height: 900 } });
await context.addInitScript(() => localStorage.setItem('iapro:welcome:v1:seen', '1'));
// Maestro lives under "More" in the menu; keep it open for the run.
await context.addInitScript(() => localStorage.setItem('nexus.rail.more', '1'));
const page = await context.newPage();
const errors = [];
page.on('pageerror', (error) => errors.push(String(error?.message || error)));

try {
  await page.goto(bootstrap, { waitUntil: 'domcontentloaded', timeout: 15000 });
  await page.waitForSelector('.nx-os-shell', { timeout: 10000 });
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.locator('.nx-project-rail button[data-surface="maestro"]').click();
  await page.getByTestId('maestro-surface').waitFor({ state: 'visible', timeout: 10000 });

  for (const viewport of [
    [320, 568],
    [390, 844],
    [768, 1024],
    [1024, 768],
    [1440, 900],
  ]) {
    const [width, height] = viewport;
    await page.setViewportSize({ width, height });
    await page.waitForTimeout(150);
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth + 1);
    assert.equal(overflow, false, `Maestro must not overflow horizontally at ${width}px`);
    await page.screenshot({ path: path.join(output, `maestro-${width}x${height}.png`), fullPage: true });
  }

  await page.getByRole('radio', { name: 'Skills', exact: true }).click();
  const search = page.getByPlaceholder(/Buscar skills|Search skills/i);
  // Without an installed Maestro the screen explains where skills come from.
  await search.or(page.getByText('~/.orquestrador')).first().waitFor({ timeout: 10000 });
  if (await search.isVisible()) {
    await search.fill('security');
    await search.fill('');
    assert.equal(await page.evaluate(() => document.activeElement?.tagName), 'INPUT');
  }

  const axe = await new AxeBuilder({ page }).analyze();
  const serious = axe.violations.filter((item) => ['serious', 'critical'].includes(item.impact));
  if (serious.length > 0) {
    console.error(
      serious
        .map(
          (item) =>
            `${item.id}: ${item.nodes.map((node) => `${node.html} (${node.failureSummary || 'no summary'})`).join(' | ')}`,
        )
        .join('\n'),
    );
  }
  assert.equal(serious.length, 0, `A11y violations: ${serious.map((item) => item.id).join(', ')}`);
  assert.equal(errors.length, 0, `Browser errors: ${errors.join(' | ')}`);
  console.log(`Maestro visual verification PASS; screenshots: ${output}`);
} finally {
  await context.close();
  await browser.close();
  await stop();
}
