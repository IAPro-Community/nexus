#!/usr/bin/env node
// Run in a disposable Linux development environment without configured provider
// CLIs. Use the real project terminal, no API or socket interception.
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { mkdirSync, rmSync, writeFileSync } from 'node:fs';
import path from 'node:path';
import AxeBuilder from '@axe-core/playwright';
import { startFixtureServer, launchFixtureBrowser, terminateProcess } from './e2e-fixture.mjs';

assert(
  !process.env.NEXUS_E2E_DATA_DIR && !process.env.NEXUS_E2E_PROJECT_PATH,
  'Use only an isolated fixture',
);
const output = process.env.NEXUS_E2E_ARTIFACTS_DIR || '.tempmediaStorage/local-first';
mkdirSync(output, { recursive: true });
// The first-use questions of zsh, in a home without settings, take the first key.
process.env.SHELL = '/bin/bash';
const { server, bootstrapUrl, isolatedDataDir, isolatedProjectPath } = await startFixtureServer();
let browser;
try {
  const fixture = await launchFixtureBrowser(bootstrapUrl, {
    showWelcome: true,
    clearStorage: false,
  });
  browser = fixture.browser;
  const { page, collectors } = fixture;
  page.setDefaultTimeout(20000);
  await page.setViewportSize({ width: 1366, height: 768 });
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await page.addInitScript(() => window.localStorage.setItem('i18nextLng', 'pt-BR'));
  const git = (...args) =>
    execFileSync('git', ['-C', isolatedProjectPath, ...args], { encoding: 'utf8' }).trim();
  git('symbolic-ref', 'HEAD', 'refs/heads/fixture/local-first');
  const sub = path.join(isolatedProjectPath, 'package');
  mkdirSync(sub);
  const capture = async (name) => {
    await page.screenshot({ path: path.join(output, name + '.png'), animations: 'disabled' });
    const { passes, incomplete, violations } = await new AxeBuilder({ page }).analyze();
    const issues = violations.map(({ id, impact, nodes }) => ({ id, impact, count: nodes.length }));
    writeFileSync(
      path.join(output, name + '.json'),
      JSON.stringify({ passes: passes.length, incomplete: incomplete.length, issues }, null, 2) +
        '\n',
    );
    assert.deepEqual(
      issues.filter((item) => ['serious', 'critical'].includes(item.impact)),
      [],
      name,
    );
  };
  const click = async (name) => page.getByRole('button', { name }).first().click();
  await page.goto(bootstrapUrl);
  const local = page.locator('[data-tour="onboarding-local"]');
  await local.waitFor();
  await capture('inicio');
  await local.press('Enter');
  const folder = page.locator('#nexus-hub-project-path');
  await folder.waitFor();
  await page.waitForFunction(() => document.activeElement?.id === 'nexus-hub-project-path');
  await capture('hub');
  const bad = path.join(sub, 'missing');
  await folder.fill(bad);
  await folder.press('Enter');
  await page.locator('#nexus-hub-project-path[aria-invalid=true]').waitFor();
  assert.equal(await folder.inputValue(), bad);
  await capture('erro');
  await folder.fill(sub);
  await folder.press('Enter');
  const branch = git('branch', '--show-current');
  for (const selector of ['.nx-project-rail small', '.nx-statusbar-branch span']) {
    await page.locator(selector).filter({ hasText: branch }).first().waitFor();
  }
  await capture('projeto');
  const shellAction = page.getByTestId('overview-terminal-btn');
  for (const width of [390, 320]) {
    await page.setViewportSize({ width, height: 844 });
    await shellAction.waitFor();
    await page.screenshot({ path: path.join(output, 'projeto-' + width + '.png') });
    assert(
      await shellAction.locator('span').isVisible(),
      'Project terminal must have a visible label',
    );
    assert(
      await shellAction.evaluate((button) => {
        const box = button.getBoundingClientRect();
        return box.left >= 0 && box.right <= window.innerWidth && box.bottom <= window.innerHeight;
      }),
    );
  }
  await page.setViewportSize({ width: 1366, height: 768 });
  await click('Abrir IA no terminal');
  await page.getByText(/Para trabalhar localmente/).waitFor();
  await capture('sessao');
  await page.keyboard.press('Escape');
  await click('Terminal do Projeto');
  const input = page.locator('.xterm textarea').first();
  await input.focus();
  await page.keyboard.type("printf 'LOCAL_%s\\n' RETOMADO; git branch --show-current");
  await page.keyboard.press('Enter');
  const terminal = page.locator('.nx-project-shell-surface');
  const marker = terminal.getByText('LOCAL_RETOMADO', { exact: false }).first();
  await marker.waitFor({ state: 'attached' });
  await capture('ramo');
  await page.setViewportSize({ width: 390, height: 844 });
  await page.locator('#nexus-workspace h1').first().waitFor({ state: 'attached' });
  await capture('mobile');
  await page.setViewportSize({ width: 1366, height: 768 });
  await page.locator('.nx-statusbar-branch span').filter({ hasText: branch }).waitFor();
  await page.reload();
  // A new project can restore its overview. Following the active shell
  // must reconnect to the same process without creating a second shell.
  const tab = page.getByRole('tab', { name: 'Terminais' }).first();
  await tab.waitFor();
  if ((await tab.getAttribute('aria-selected')) !== 'true') {
    const resume = page
      .locator('section[aria-labelledby="overview-runtimes-title"]')
      .getByRole('button', { name: /^Abrir / })
      .first();
    await resume.waitFor();
    await page.screenshot({ path: path.join(output, 'retomada.png') });
    await resume.click();
  }
  try {
    await marker.waitFor({ state: 'attached' });
  } catch (error) {
    await page.screenshot({ path: path.join(output, 'reload-failure.png') });
    console.error('Live shells after reload', await terminal.count());
    throw error;
  }
  assert.equal(await terminal.count(), 1);
  await capture('reload');
  await input.focus();
  await page.keyboard.type('exit');
  await page.keyboard.press('Enter');
  // An external HEAD change is an observation, never a change of preference.
  const origin = new URL(bootstrapUrl).origin;
  const [project] = await (await page.request.get(origin + '/api/v1/projects')).json();
  git('symbolic-ref', 'HEAD', 'refs/heads/fixture/other');
  await page.goto(origin + '/p/' + encodeURIComponent(project.id) + '/projects');
  const read = page.waitForResponse((res) => res.url().endsWith('/git/branches'));
  await page.getByRole('button', { name: /^Ações de / }).click();
  await page.getByRole('menuitem', { name: 'Configurações do Projeto' }).click();
  const dialog = page.getByRole('dialog');
  assert.equal((await (await read).json()).current_branch, 'fixture/other');
  await dialog.locator('input').first().fill('Renamed');
  const saved = page.waitForResponse((res) => res.request().method() === 'PATCH');
  await dialog.getByRole('button', { name: 'Salvar Alterações' }).click();
  const updated = await (await saved).json();
  assert.equal(updated.name, 'Renamed');
  assert.equal(updated.default_branch, project.default_branch);
  assert.equal(git('branch', '--show-current'), 'fixture/other');
  assert.equal(collectors.pageErrors.length, 0);
  console.log(
    'PASS keyboard setup, invalid path recovery, subfolder HEAD, empty accounts, mobile and live PTY reload',
  );
} finally {
  await browser?.close();
  await terminateProcess(server);
  rmSync(isolatedDataDir, { recursive: true, force: true });
}
