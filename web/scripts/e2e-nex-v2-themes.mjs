#!/usr/bin/env node
import assert from 'node:assert/strict';
import { mkdirSync, mkdtempSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { build } from 'esbuild';
import {
  launchFixtureBrowser,
  meaningfulFixtureRequestFailures,
  seedFixtureProject,
  startFixtureServer,
  terminateProcess,
} from './e2e-fixture.mjs';

// Load the actual registry and preference contract without a TypeScript runtime.
const { outputFiles } = await build({
  entryPoints: [fileURLToPath(new URL('../src/design-system/theme/theme.ts', import.meta.url))],
  bundle: true,
  format: 'esm',
  write: false,
});
const { THEME_PRESETS, themeStorageKey, defaultThemePreferences } = await import(
  `data:text/javascript;base64,${Buffer.from(outputFiles[0].contents).toString('base64')}`
);
const presets = Object.values(THEME_PRESETS);
const summary = { presets: presets.length, checks: [], passed: false };
const examples = ['light', 'dark', 'high-contrast'].map((scheme) => {
  const preset = presets.find((item) => item.scheme === scheme);
  assert.ok(preset, `Missing ${scheme} preset`);
  return preset;
});
const outDir =
  process.env.NEXUS_E2E_ARTIFACTS_DIR || mkdtempSync(path.join(tmpdir(), 'nex-themes-'));
mkdirSync(outDir, { recursive: true });
const compact = { width: 320, height: 568 };
const sizes = [
  [390, 844],
  [768, 1024],
  [820, 900],
  [821, 900],
  [1024, 768],
  [1280, 800],
  [1440, 900],
];

async function chooseTheme(writer, theme) {
  // A real same-origin write must update the HUD without a reload or a synthetic event.
  await writer.evaluate(({ key, prefs }) => localStorage.setItem(key, JSON.stringify(prefs)), {
    key: themeStorageKey,
    prefs: {
      ...defaultThemePreferences,
      preset: theme.id,
      scheme: theme.scheme,
      reducedMotion: true,
    },
  });
}

async function checkChat(page, theme, capture) {
  const input = page.locator('[data-nex-chat-input]');
  const metrics = await input.evaluate((field) => {
    const root = document.documentElement;
    const panel = field.closest('[data-nex-panel]');
    const chat = field.closest('[data-nex-chat]');
    const log = chat.querySelector('[data-nex-chat-messages]');
    const style = getComputedStyle(root);
    const rect = field.getBoundingClientRect();
    // Normalize browser rgb() values to the opaque hex colors used by the presets.
    const paint = new OffscreenCanvas(1, 1).getContext('2d');
    const color = (value) => {
      paint.fillStyle = value;
      return paint.fillStyle;
    };
    return {
      width: innerWidth,
      height: innerHeight,
      preset: root.dataset.preset,
      scheme: root.dataset.theme,
      reducedMotion: root.dataset.reducedMotion,
      background: style.getPropertyValue('--nx-bg').trim(),
      accent: style.getPropertyValue('--nx-accent').trim(),
      surface: color(getComputedStyle(panel).backgroundColor),
      inputBackground: color(getComputedStyle(field).backgroundColor),
      inputText: color(getComputedStyle(field).color),
      overflow: Math.max(...[root, panel, chat, log].map((el) => el.scrollWidth - el.clientWidth)),
      inputVisible:
        rect.width > 0 &&
        rect.height > 0 &&
        rect.top >= 0 &&
        rect.bottom <= innerHeight &&
        rect.left >= 0 &&
        rect.right <= innerWidth,
    };
  });
  const label = `${theme.id} at ${metrics.width}×${metrics.height}`;
  if (capture) {
    metrics.screenshot = `nex-chat-${theme.id}-${metrics.width}.png`;
    await page.screenshot({ path: path.join(outDir, metrics.screenshot) });
  }
  summary.checks.push({ expectedPreset: theme.id, ...metrics });
  assert.equal(metrics.preset, theme.id, label);
  assert.equal(metrics.scheme, theme.scheme, label);
  assert.equal(metrics.reducedMotion, 'true', label);
  assert.equal(metrics.background, theme.vars['--nx-bg'], label);
  assert.equal(metrics.accent, theme.vars['--nx-accent'], label);
  assert.equal(metrics.surface, theme.vars['--nx-surface'].toLowerCase(), label);
  assert.equal(metrics.inputBackground, theme.vars['--nx-surface-2'].toLowerCase(), label);
  assert.equal(metrics.inputText, theme.vars['--nx-text'].toLowerCase(), label);
  assert.equal(metrics.overflow, 0, label);
  assert.ok(metrics.inputVisible, label);
  assert.equal(await input.inputValue(), 'status', `Draft lost: ${label}`);
}

const { server, bootstrapUrl, isolatedProjectPath } = await startFixtureServer();
let browser;
try {
  const fixture = await launchFixtureBrowser(bootstrapUrl, {
    clearStorage: false,
    blockServiceWorkers: true,
  });
  browser = fixture.browser;
  const { context, page, collectors } = fixture;
  const { apiOrigin } = await seedFixtureProject(context, bootstrapUrl, isolatedProjectPath);
  const writer = await context.newPage();
  // An inert same-origin tab keeps the isolated storage free of Workspace side effects.
  await writer.goto(`${apiOrigin}/nex-v2.css`);
  await chooseTheme(writer, examples[0]);
  await page.bringToFront();
  await page.setViewportSize(compact);
  await page.goto(`${apiOrigin}/nex-v2.html`, { waitUntil: 'networkidle' });
  await page.locator('[data-nex-ready] button:not([data-wails-draggable])').click();
  await page.locator('[data-nex-tab="chat"]').click();
  await page.locator('[data-nex-chat-input]').fill('status');
  for (const theme of [...examples, ...presets.filter((item) => !examples.includes(item))]) {
    if (theme !== examples[0]) await chooseTheme(writer, theme);
    // The root token changes before the panel paints its new colors. Even the
    // reduced-motion stylesheet retains a short CSS transition.
    await page.waitForFunction(
      (id) => {
        const panel = document.querySelector('[data-nex-panel][data-active-tab="chat"]');
        return (
          document.documentElement.dataset.preset === id &&
          panel?.querySelector('[data-nex-chat-send]:enabled') &&
          !panel
            .getAnimations({ subtree: true })
            .some((animation) => 'transitionProperty' in animation)
        );
      },
      theme.id,
      { timeout: 5000 },
    );
    const capture = examples.includes(theme);
    await checkChat(page, theme, capture);
    if (capture) {
      for (const [width, height] of sizes) {
        await page.setViewportSize({ width, height });
        await checkChat(page, theme, true);
      }
      await page.setViewportSize(compact);
    }
  }
  assert.deepEqual(collectors.pageErrors, []);
  assert.deepEqual(collectors.consoleErrors, []);
  assert.deepEqual(meaningfulFixtureRequestFailures(collectors.requestFailures), []);
  summary.passed = true;
  console.log(
    `Nex HUD themes: ${presets.length} presets, ${summary.checks.length} checks in ${outDir}`,
  );
} finally {
  await browser?.close().catch(() => {});
  await terminateProcess(server);
  writeFileSync(path.join(outDir, 'summary.json'), `${JSON.stringify(summary, null, 2)}\n`);
}
