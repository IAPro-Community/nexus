// Exercise the production browser, authenticated API and actual isolated homes.
import assert from 'node:assert/strict';
import { mkdirSync, mkdtempSync, writeFileSync, readFileSync, existsSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import {
  launchFixtureBrowser,
  seedFixtureProject,
  startFixtureServer,
  terminateProcess,
} from './e2e-fixture.mjs';

const temp = mkdtempSync(join(tmpdir(), 'nexus-extensions-'));
const data = join(temp, 'data');
const home = join(temp, 'home');
const shots =
  process.env.NEXUS_E2E_ARTIFACTS_DIR || mkdtempSync(join(tmpdir(), 'extensions-shots-'));
mkdirSync(shots, { recursive: true });
function put(path, value) {
  mkdirSync(join(path, '..'), { recursive: true });
  writeFileSync(path, value);
}
put(join(home, '.agents/skills/review/SKILL.md'), '# Review fixture');
put(join(home, '.claude/skills/design/SKILL.md'), '# Design fixture');
put(
  join(home, '.claude/settings.json'),
  JSON.stringify({ enabledPlugins: { 'docs@fixture': true } }),
);
put(
  join(home, '.claude/plugins/installed_plugins.json'),
  JSON.stringify({ plugins: { 'docs@fixture': [{ scope: 'user', version: '1.0.0' }] } }),
);
const destinations = [];
for (let n = 0; n < 12; n++) {
  const provider = n < 9 ? 'claude' : 'codex';
  const name = 'conta-' + ((n % 9) + 1);
  const root = join(data, 'profiles', provider, name);
  put(join(root, 'profile.json'), JSON.stringify({ provider, name }));
  mkdirSync(join(root, 'home'), { recursive: true });
  for (const skill of ['design', 'review']) {
    destinations.push(
      join(root, 'home', provider === 'codex' ? '.agents' : '.claude', 'skills', skill, 'SKILL.md'),
    );
  }
}
process.env.NEXUS_E2E_DATA_DIR = data;
process.env.NEXUS_E2E_PROJECT_PATH = join(temp, 'project');
process.env.NEXUS_REAL_HOME = home;
process.env.AI_REAL_HOME = home;
const { server, bootstrapUrl, isolatedProjectPath } = await startFixtureServer();
let browser;
try {
  const fixture = await launchFixtureBrowser(bootstrapUrl, { blockServiceWorkers: true });
  browser = fixture.browser;
  const { context, page, collectors } = fixture;
  page.setDefaultTimeout(12000);
  const { apiOrigin, project } = await seedFixtureProject(
    context,
    bootstrapUrl,
    isolatedProjectPath,
  );
  await page.setViewportSize({ width: 1366, height: 1180 });
  await page.goto(new URL('/p/' + encodeURIComponent(project.id) + '/settings', apiOrigin).href);
  await page.locator('#settings-tab-extensions').click();
  const panel = page.locator('[data-tour="extension-library"]');
  await panel.getByRole('switch').click();
  await panel.locator('select').first().selectOption('plugin');
  await panel.getByRole('button', { name: /Selecionar plugins/ }).click();
  const plugin = panel.locator('article > div input:checked');
  assert.equal(await plugin.count(), 1);
  await plugin.uncheck();
  await panel.locator('select').first().selectOption('all');
  await panel.getByRole('button', { name: /Selecionar skills/ }).click();
  assert.equal(await panel.locator('article > div input:checked').count(), 2);
  await panel.scrollIntoViewIfNeeded();
  await page.screenshot({ path: join(shots, 'library.png') });
  await panel.getByRole('radio').nth(1).click();
  assert.equal(await panel.locator('fieldset input:checked').count(), 14);
  await page.screenshot({ path: join(shots, 'distribution.png') });
  const button = panel.locator('button[data-tone="brand"]');
  await button.click();
  await panel.locator('h3').waitFor();
  assert.ok(destinations.every((path) => !existsSync(path)));
  await button.click();
  await panel.locator('[role="status"]').first().waitFor();
  await page.waitForFunction(
    () =>
      document.querySelector('[data-tour="extension-library"]')?.getAttribute('aria-busy') ===
      'false',
  );
  for (const path of destinations)
    assert.equal(
      readFileSync(path, 'utf8'),
      path.includes('review') ? '# Review fixture' : '# Design fixture',
    );
  assert.equal(await panel.locator('details').count(), 12);
  await page.setViewportSize({ width: 390, height: 844 });
  await panel.waitFor();
  await panel.scrollIntoViewIfNeeded();
  assert.ok(await panel.evaluate((el) => el.scrollWidth <= el.clientWidth + 1));
  await page.screenshot({ path: join(shots, 'mobile.png') });
  await panel.getByRole('radio').nth(3).click();
  await panel.getByRole('button', { name: /Revisar restauração/ }).click();
  await panel.locator('h3').waitFor();
  assert.ok(destinations.every((path) => existsSync(path)));
  await button.click();
  await page.locator('[data-tour="extension-library"][aria-busy="false"]').waitFor();
  assert.ok(destinations.every((path) => !existsSync(path)));
  assert.deepEqual(collectors.pageErrors, []);
  console.log('Extensions verified', shots);
} finally {
  await browser?.close();
  await terminateProcess(server);
  rmSync(temp, { recursive: true, force: true });
}
