#!/usr/bin/env node
import assert from 'node:assert/strict';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { chromium } from 'playwright';
import {
  playwrightExecutablePath,
  seedFixtureProject,
  startFixtureServer,
  terminateProcess,
} from './e2e-fixture.mjs';

// Use Chromium's real page zoom in an isolated profile. Viewport emulation
// alone would not exercise browser text, scrolling and focus at 200%.
const out = process.env.NEXUS_E2E_ARTIFACTS_DIR || path.resolve('.tempmediaStorage/nex-zoom');
mkdirSync(out, { recursive: true });
const profile = mkdtempSync(path.join(tmpdir(), 'nex-zoom-'));
const { server, bootstrapUrl, isolatedProjectPath } = await startFixtureServer();
let context;
try {
  mkdirSync(path.join(profile, 'Default'));
  writeFileSync(
    path.join(profile, 'Default/Preferences'),
    JSON.stringify({ partition: { default_zoom_level: { x: Math.log(2) / Math.log(1.2) } } }),
  );
  context = await chromium.launchPersistentContext(profile, {
    executablePath: playwrightExecutablePath() ?? chromium.executablePath(),
    headless: true,
    viewport: null,
    reducedMotion: 'reduce',
    args: ['--window-size=1440,1050', '--disable-dev-shm-usage'],
  });
  const { apiOrigin } = await seedFixtureProject(context, bootstrapUrl, isolatedProjectPath);
  const page = await context.newPage();
  const errors = [];
  page.on('pageerror', (error) => errors.push(error.message));
  await page.goto(`${apiOrigin}/nex-v2.html`, { waitUntil: 'networkidle' });
  const zoom = await page.evaluate(() => ({
    scale: devicePixelRatio,
    width: innerWidth,
    height: innerHeight,
    outer: outerWidth,
  }));
  assert.equal(zoom.scale, 2);
  assert.equal(zoom.width * 2, zoom.outer);
  await page.locator('[data-nex-ready] button:not([data-wails-draggable])').click();
  await page.locator('[data-nex-tab="chat"]').click();
  const input = page.locator('[data-nex-chat-input]');
  await input.fill('status');
  await page.locator('[data-nex-chat-send]').click();
  await page.locator('[data-nex-chat-source="nexus_snapshot"]').waitFor();
  await page.locator('[data-nex-regenerate]').press('Enter');
  const cancel = page.locator('[data-nex-regenerate-cancel]');
  await cancel.waitFor();
  const measurements = await cancel.evaluate((button) => {
    const log = button.closest('[data-nex-chat-messages]');
    const bounds = log.getBoundingClientRect();
    const box = button.getBoundingClientRect();
    const message = document.querySelector('[data-nex-chat-input]').getBoundingClientRect();
    return {
      visibleHistoryHeight: log.clientHeight,
      horizontalOverflow: log.scrollWidth - log.clientWidth,
      cancelFocused: button === document.activeElement,
      cancelVisible: box.top >= bounds.top - 1 && box.bottom <= bounds.bottom + 1,
      inputVisible: message.top >= 0 && message.bottom <= window.innerHeight,
    };
  });
  const cdp = await context.newCDPSession(page);
  const screenshot = await cdp.send('Page.captureScreenshot', { format: 'png' });
  writeFileSync(path.join(out, 'nex-zoom-200.png'), Buffer.from(screenshot.data, 'base64'));
  console.log(JSON.stringify({ zoom, measurements, errors }));
  assert.equal(measurements.horizontalOverflow, 0);
  assert.ok(measurements.cancelFocused && measurements.cancelVisible && measurements.inputVisible);
  await cancel.press('Escape');
  assert.equal(
    await page.locator('[data-nex-regenerate]').evaluate((el) => el === document.activeElement),
    true,
  );
  assert.deepEqual(errors, []);
} finally {
  await context?.close().catch(() => {});
  await terminateProcess(server);
  rmSync(profile, { recursive: true, force: true });
}
