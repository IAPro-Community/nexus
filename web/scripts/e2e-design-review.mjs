#!/usr/bin/env node
// Local evidence only. Never collect images from an existing user profile.
import { strict as assert } from 'node:assert';
import { createHash } from 'node:crypto';
import { mkdirSync, rmSync, writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import path from 'node:path';
import AxeBuilder from '@axe-core/playwright';
import {
  launchFixtureBrowser,
  meaningfulFixtureRequestFailures,
  seedFixtureProject,
  startFixtureServer,
  terminateProcess,
} from './e2e-fixture.mjs';

const sizes = [
  [320, 568],
  [390, 844],
  [768, 1024],
  [775, 483],
  [820, 900],
  [821, 900],
  [1024, 768],
  [1280, 800],
  [1440, 900],
];

async function measure(root) {
  await root.locator('h1,#overview-resume-title').waitFor({ state: 'visible' });
  await root.evaluate(async (element) => {
    await document.fonts.ready;
    element.scrollTop = 0;
    await new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve)));
  });
  return root.evaluate((element) => {
    const doc = document.documentElement;
    const box = element.getBoundingClientRect();
    const heading = element.querySelector('h1,#overview-resume-title').getBoundingClientRect();
    const controls = [...element.querySelectorAll('button, input, a[href]')].filter(
      (node) => node.getClientRects().length,
    );
    const touchMin = parseFloat(getComputedStyle(doc).getPropertyValue('--nx-touch-min'));
    const undersized = controls
      .filter((node) => {
        if (innerWidth > 820 || node.tagName === 'A') return false;
        const { width, height } = node.getBoundingClientRect();
        return Math.min(width, height) < touchMin - 1;
      })
      .map((node) => [node.tagName, node.offsetWidth, node.offsetHeight]);
    const clipped = controls
      .filter((node) => {
        const rect = node.getBoundingClientRect();
        return (
          rect.left < box.left - 1 ||
          rect.right > box.right + 1 ||
          (node.tagName === 'BUTTON' && node.scrollWidth > node.clientWidth + 1)
        );
      })
      .map((node) => node.tagName);
    return {
      viewportOverflow: doc.scrollWidth - doc.clientWidth,
      surfaceOverflow: element.scrollWidth - element.clientWidth,
      headingVisible: heading.top >= box.top - 1 && heading.top < Math.min(box.bottom, innerHeight),
      controls: controls.length,
      clipped,
      undersized,
      lang: doc.lang,
      fontScale: doc.dataset.fontScale,
      preset: doc.dataset.preset,
      theme: doc.dataset.theme,
    };
  });
}

async function capture(page, root, surface, output, viewports = sizes) {
  const results = [];
  for (const [width, height] of viewports) {
    await page.setViewportSize({ width, height });
    const layout = await measure(root);
    const file = surface + '-' + width + 'x' + height + '.png';
    const image = await page.screenshot({ path: path.join(output, file), animations: 'disabled' });
    const scan = await new AxeBuilder({ page }).analyze();
    const violations = scan.violations.map(({ id, impact, nodes }) => ({
      id,
      impact,
      targets: nodes.map((node) => node.target),
    }));
    const errors = [];
    if (layout.viewportOverflow > 1 || layout.surfaceOverflow > 1) errors.push('overflow');
    if (!layout.headingVisible || (await page.getByRole('heading', { level: 1 }).count()) !== 1)
      errors.push('heading');
    if (layout.undersized.length) errors.push('touch');
    if (!layout.controls || layout.clipped.length) errors.push('controls');
    for (const v of violations) if (['critical', 'serious'].includes(v.impact)) errors.push(v.id);
    const result = {
      file,
      sha256: createHash('sha256').update(image).digest('hex'),
      layout,
      violations,
      errors,
    };
    results.push(result);
    console.log(file, JSON.stringify(layout), JSON.stringify(errors));
  }
  return results;
}

async function checkKeyboard(page, root) {
  await root.locator('button:enabled').first().focus();
  await page.keyboard.press('Tab');
  const focused = await root.evaluate((element) => {
    const target = document.activeElement;
    if (!element.contains(target) || !target.matches(':focus-visible')) return false;
    const style = getComputedStyle(target);
    const rect = target.getBoundingClientRect();
    return (
      (style.outlineStyle !== 'none' || style.boxShadow !== 'none') &&
      rect.top >= 0 &&
      rect.bottom <= innerHeight
    );
  });
  assert(focused, 'Tab must reach a visible control with a focus ring');
}

async function main() {
  assert(
    !process.env.NEXUS_E2E_DATA_DIR && !process.env.NEXUS_E2E_PROJECT_PATH,
    'Fresh fixture required',
  );
  const label = process.argv[2] || new Date().toISOString().replace(/[:.]/g, '-');
  assert.match(label, /^[a-z0-9][a-z0-9_-]*$/i);
  const output = fileURLToPath(
    new URL('../../.tempmediaStorage/iapro-design/' + label + '/', import.meta.url),
  );
  mkdirSync(output, { recursive: true });
  const { server, bootstrapUrl, isolatedProjectPath, isolatedDataDir } = await startFixtureServer();
  let browser;
  try {
    const session = await launchFixtureBrowser(bootstrapUrl, {
      blockServiceWorkers: true,
      clearStorage: false,
    });
    browser = session.browser;
    const { context, page, collectors } = session;
    await page.emulateMedia({ reducedMotion: 'reduce' });
    await page.goto(bootstrapUrl, { waitUntil: 'domcontentloaded' });
    const hub = page.getByTestId('project-hub-root');
    const ready = () =>
      hub.getByTestId('project-hub-readiness').locator('button:has(svg):enabled').first().waitFor();
    await ready();
    const captures = await capture(page, hub, 'hub', output);
    await checkKeyboard(page, hub);
    const { project, apiOrigin } = await seedFixtureProject(
      context,
      bootstrapUrl,
      isolatedProjectPath,
    );
    await page.goto(new URL('/p/' + encodeURIComponent(project.id) + '/overview', apiOrigin).href, {
      waitUntil: 'domcontentloaded',
    });
    const overviewUrl = page.url();
    const overview = page.locator('[data-feature-tour-scope="overview"]');
    captures.push(...(await capture(page, overview, 'overview', output)));
    await checkKeyboard(page, overview);
    for (const [lang, scheme, preset, fontScale, size] of [
      ['en', 'dark', 'nexus-dark', 1, [390, 844]],
      ['es', 'high-contrast', 'high-contrast-dark', 1, [768, 1024]],
      ['pt-BR', 'light', 'nexus-light', 2, [1440, 900]],
    ]) {
      await page.evaluate(
        ({ lang, scheme, preset, fontScale }) => {
          localStorage.setItem('iapro:nexus:language:v1', lang);
          localStorage.setItem(
            'iapro:nexus:theme:v1',
            JSON.stringify({ scheme, preset, fontScale }),
          );
        },
        { lang, scheme, preset, fontScale },
      );
      for (const [name, root, url] of [
        ['hub', hub, apiOrigin + '/projects'],
        ['overview', overview, overviewUrl],
      ]) {
        await page.goto(url, { waitUntil: 'domcontentloaded' });
        if (name === 'hub') await ready();
        const [shot] = await capture(page, root, name + '-' + lang, output, [size]);
        assert.equal(shot.layout.lang, lang);
        assert.equal(shot.layout.theme, scheme);
        assert.equal(shot.layout.fontScale, String(fontScale));
        captures.push(shot);
      }
    }
    const runtime = {
      pageErrors: collectors.pageErrors.length,
      consoleErrors: collectors.consoleErrors.length,
      requestFailures: meaningfulFixtureRequestFailures(collectors.requestFailures).length,
    };
    const report = { browser: browser.version(), runtime, captures };
    writeFileSync(path.join(output, 'report.json'), JSON.stringify(report, null, 2) + '\n');
    console.log(output, runtime);
    assert(
      !captures.some((result) => result.errors.length) && !Object.values(runtime).some(Boolean),
      'Review findings in report.json',
    );
  } finally {
    await browser?.close().catch(() => {});
    await terminateProcess(server);
    rmSync(isolatedDataDir, { recursive: true, force: true });
  }
}

main().catch((error) => {
  console.error(String(error).replace(/nexus_bootstrap=[a-f0-9]+/gi, 'nexus_bootstrap=[redacted]'));
  process.exitCode = 1;
});
