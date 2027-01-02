// Sweeps the main screens in every registered theme with axe, at 200% zoom and
// with reduced motion. NEXUS_A11Y_THEMES=a,b limits the themes. Same bench as the work journeys: real server, projects,
// terminals and agents waiting for an answer.
import AxeBuilder from '@axe-core/playwright';
import assert from 'node:assert/strict';
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import path from 'node:path';
import { startWorkBench } from './work-bench.mjs';

const output = path.resolve(
  process.env.NEXUS_E2E_ARTIFACTS_DIR ||
    path.join(import.meta.dirname, '../../.tempmediaStorage/accessibility'),
);
mkdirSync(output, { recursive: true });

// The registry is the list: a new theme is swept without editing this script.
const themes = [
  ...readFileSync(
    path.join(import.meta.dirname, '../src/design-system/theme/themePresets.ts'),
    'utf8',
  ).matchAll(/^ {4}id: '([a-z0-9-]+)',$/gm),
].map(([, id]) => id);
assert.ok(themes.length >= 2, 'no themes found in the registry');
const chosen = process.env.NEXUS_A11Y_THEMES?.split(',') ?? themes;
assert.deepEqual(
  chosen.filter((theme) => !themes.includes(theme)),
  [],
  'unknown themes',
);

const bench = await startWorkBench({ projects: 3, agents: 6 });
const findings = new Map();
const note = (kind, where, detail) => {
  const key = `${kind} ${detail}`;
  if (!findings.has(key)) findings.set(key, []);
  findings.get(key).push(where);
};
try {
  const project = bench.projects[0].id;
  const screens = [
    ['home', '/'],
    ['overview', `/p/${project}/overview`],
    ['terminals', `/p/${project}/terminals`],
    ['chat', `/p/${project}/chat`],
    ['sessions', `/p/${project}/sessions`],
    ['accounts', `/p/${project}/resources`],
    ['projects', '/projects'],
    ['agents', '/agents'],
    ['settings', '/settings'],
  ];
  const open = async (theme, viewport, extra = {}) => {
    const context = await bench.browser.newContext({
      storageState: await bench.context.storageState(),
      viewport,
      serviceWorkers: 'block',
      ...extra,
    });
    await context.addInitScript((preset) => {
      localStorage.setItem('iapro:nexus:language:v1', 'pt-BR');
      localStorage.setItem('iapro:welcome:v1:seen', '1');
      // The default theme follows the system unless a scheme is set, and the
      // test browser prefers light: name it so that the dark one is what is swept.
      const scheme = preset === 'nexus-dark' ? 'dark' : undefined;
      localStorage.setItem('iapro:nexus:theme:v1', JSON.stringify({ preset, scheme }));
    }, theme);
    const page = await context.newPage();
    page.setDefaultTimeout(15_000);
    return page;
  };
  const visit = async (page, route) => {
    await page.goto(`${bench.origin}${route}`);
    await page.locator('#root > *').first().waitFor();
    await page.waitForLoadState('networkidle', { timeout: 4000 }).catch(() => undefined);
    await page.waitForTimeout(600);
  };

  const sizes = [
    ['desktop', { width: 1440, height: 900 }],
    ['phone', { width: 390, height: 844 }],
  ];
  for (const theme of chosen) {
    for (const [size, viewport] of sizes) {
      const page = await open(theme, viewport, { reducedMotion: 'reduce' });
      for (const [name, route] of screens) {
        await visit(page, route);
        const { violations } = await new AxeBuilder({ page }).analyze();
        for (const violation of violations) {
          if (!['serious', 'critical'].includes(violation.impact)) continue;
          for (const node of violation.nodes) {
            note(violation.id, `${theme}/${size}/${name}`, node.target.join(' '));
          }
        }
        const moving = await page.evaluate(() =>
          document
            .getAnimations()
            .filter((animation) => {
              const target = animation.effect?.target;
              const timing = animation.effect?.getTiming();
              return (
                animation.playState === 'running' &&
                target &&
                (timing?.iterations === Infinity || Number(timing?.duration) > 200)
              );
            })
            .map((animation) => String(animation.effect.target.className).slice(0, 80)),
        );
        for (const target of moving) note('motion', `${theme}/${size}/${name}`, target);
      }
      await page.context().close();
    }
    console.log(`swept ${theme}`);
  }

  // 200% zoom of a 1280 x 800 window is a 640 x 400 layout.
  const zoomed = await open(chosen[0], { width: 640, height: 400 }, { deviceScaleFactor: 2 });
  for (const [name, route] of screens) {
    await visit(zoomed, route);
    const over = await zoomed.evaluate(
      () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
    );
    if (over > 2) note('zoom-overflow', name, `${over}px`);
    await zoomed.screenshot({ path: path.join(output, `zoom-${name}.png`) });
  }
  await zoomed.context().close();
} finally {
  await bench.stop();
}

const report = [...findings].map(([finding, places]) => ({
  finding,
  count: places.length,
  places: places.slice(0, 6),
}));
writeFileSync(path.join(output, 'accessibility.json'), JSON.stringify(report, null, 1));
for (const entry of report) console.log(`${entry.count}x ${entry.finding} @ ${entry.places[0]}`);
console.log(`${chosen.length} themes, ${report.length} distinct findings`);
process.exit(report.length ? 1 : 0);
