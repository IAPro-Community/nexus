#!/usr/bin/env node
// Browser E2E of the phone flow over a real server and real terminals. Only
// the attention state of the runtimes is controlled, so no AI provider runs.
import assert from 'node:assert/strict';
import { mkdirSync, rmSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import {
  launchFixtureBrowser,
  seedFixtureProject,
  startFixtureServer,
  terminateProcess,
} from './e2e-fixture.mjs';

const repoRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', '..');
const artifacts =
  process.env.NEXUS_E2E_ARTIFACTS_DIR || path.join(repoRoot, '.tempmediaStorage/mobile-flow');
mkdirSync(artifacts, { recursive: true });

// A first-run wizard of the operator's own shell would swallow the typing.
process.env.SHELL = '/bin/bash';

const VIEWPORTS = [
  { width: 360, height: 740 },
  { width: 390, height: 844 },
  { width: 430, height: 932 },
  { width: 768, height: 1024 },
];
const LANGUAGES = ['pt-BR', 'en', 'es'];
const THEMES = ['dark', 'light'];

const QUESTIONS = [
  {
    title: 'Revisor de checkout',
    attention_reason: 'QUESTION',
    attention_kind: 'needs_user',
    prompt_kind: 'yn',
    attention_context: 'Posso aplicar a migração que altera a tabela de pedidos? [y/N]',
    attention_source: 'INFERRED',
  },
  { title: 'Documentação da API', attention_reason: 'WORKING', attention_kind: 'working' },
];

async function startShells(context, apiOrigin, project, count) {
  const session = await (await context.request.get(`${apiOrigin}/api/v1/session`)).json();
  const ids = [];
  for (let index = 0; index < count; index += 1) {
    const response = await context.request.post(
      `${apiOrigin}/api/v1/projects/${project.id}/shell`,
      {
        headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': session.csrf_token },
        data: {},
      },
    );
    assert.equal(response.status(), 201, 'project shell must start');
    ids.push((await response.json()).runtime.runtime_id);
  }
  return ids;
}

/** Presents real shells as agents: terminals stay real, attention is scripted. */
async function presentAsAgents(context, ids) {
  await context.route('**/api/v1/runtimes', async (route) => {
    const response = await route.fetch();
    const runtimes = (await response.json()) || [];
    for (const runtime of runtimes) {
      const index = ids.indexOf(runtime.runtime_id);
      if (index < 0) continue;
      Object.assign(runtime, {
        provider_id: 'claude',
        provider: 'claude',
        state: 'RUNNING',
        attention_fingerprint: `fixture-${index}`,
        attention_revision: 1,
        attention_generation: 'fixture:1',
        ...QUESTIONS[index],
      });
    }
    await route.fulfill({ response, body: JSON.stringify(runtimes) });
  });
}

async function noSidewaysScroll(page, label) {
  const overflow = await page.evaluate(
    () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
  );
  assert.ok(overflow <= 0, `${label}: page scrolls sideways by ${overflow}px`);
}

async function smallTargets(page, scope) {
  return page.evaluate((selector) => {
    const found = [];
    for (const element of document.querySelectorAll(
      `${selector} button, ${selector} input, ${selector} textarea`,
    )) {
      if (element.closest('.xterm')) continue;
      const box = element.getBoundingClientRect();
      if (box.width > 0 && (box.height < 43.5 || box.width < 43.5))
        found.push(
          `${element.getAttribute('aria-label') || element.textContent.trim().slice(0, 30)} ${Math.round(box.width)}x${Math.round(box.height)}`,
        );
    }
    return found;
  }, scope);
}

async function phonePage(browser, storageState, { width, height, language, theme }) {
  const context = await browser.newContext({
    storageState,
    viewport: { width, height },
    hasTouch: true,
    isMobile: true,
    deviceScaleFactor: 2,
    serviceWorkers: 'block',
  });
  await context.addInitScript(
    ([lang, mode]) => {
      localStorage.setItem('iapro:welcome:v1:seen', '1');
      localStorage.setItem('iapro:nexus:language:v1', lang);
      localStorage.setItem(
        'iapro:nexus:theme:v1',
        JSON.stringify({ scheme: mode, preset: `nexus-${mode}` }),
      );
    },
    [language, theme],
  );
  const page = await context.newPage();
  const errors = [];
  page.on('pageerror', (error) => errors.push(String(error?.message || error)));
  return { context, page, errors };
}

async function checkList(browser, storageState, ids, apiOrigin, variant) {
  const { context, page, errors } = await phonePage(browser, storageState, variant);
  const label = `${variant.width}-${variant.theme}-${variant.language}`;
  try {
    await presentAsAgents(context, ids);
    await page.goto(`${apiOrigin}/`, { waitUntil: 'domcontentloaded' });
    await page.waitForURL('**/agents', { timeout: 15000 });
    const rows = page.locator('[data-tour="mobile-agent-inbox"] li');
    await rows.first().waitFor({ state: 'visible', timeout: 15000 });
    await page.screenshot({ path: path.join(artifacts, `list-${label}.png`) });
    assert.equal(await rows.first().getAttribute('data-kind'), 'needs_user', label);
    assert.equal(await rows.count(), 2, label);
    await noSidewaysScroll(page, label);
    assert.deepEqual(await smallTargets(page, '[data-tour="mobile-agent-inbox"]'), [], label);
    assert.deepEqual(await smallTargets(page, 'nav'), [], label);
    assert.deepEqual(errors, [], label);
  } finally {
    await context.close();
  }
}

async function checkReply(browser, storageState, ids, apiOrigin) {
  const { context, page } = await phonePage(browser, storageState, {
    ...VIEWPORTS[1],
    language: 'pt-BR',
    theme: 'dark',
  });
  try {
    await presentAsAgents(context, ids);
    const sent = [];
    await context.route('**/respond-attention', async (route) => {
      sent.push(route.request().postDataJSON());
      await route.fulfill({ status: 202, json: { status: 'submitted', runtime_id: ids[0] } });
    });
    await page.goto(`${apiOrigin}/agents`, { waitUntil: 'domcontentloaded' });
    await page.getByRole('button', { name: 'Sim (y)' }).tap();
    await page.getByText(/Resposta enviada/).waitFor({ timeout: 5000 });
    assert.equal(sent.length, 1, 'one tap sends one answer');
    assert.equal(sent[0].input, 'y');
    assert.equal(sent[0].attention_fingerprint, 'fixture-0');
    assert.ok(await page.getByRole('button', { name: 'Sim (y)' }).isDisabled());
    await page.screenshot({ path: path.join(artifacts, 'reply-sent.png') });
  } finally {
    await context.close();
  }
}

const screenText = (page, scope = '') => page.locator(`${scope} .xterm-rows`).first().innerText();

async function until(check, label, timeout = 12000) {
  const limit = Date.now() + timeout;
  let last;
  for (;;) {
    last = await check();
    if (last) return last;
    if (Date.now() > limit) throw new Error(`timed out: ${label}`);
    await new Promise((resolve) => setTimeout(resolve, 150));
  }
}

/** Asks the shell itself for its size; the marker keeps old answers apart. */
async function sizeFromShell(page, type, marker) {
  await type(`echo ${marker}=$(stty size | tr ' ' x)`);
  const text = await until(async () => {
    const match = (await screenText(page)).match(new RegExp(`${marker}=(\\d+)x(\\d+)`));
    return match && { rows: Number(match[1]), cols: Number(match[2]) };
  }, `${marker} answer`);
  return text;
}

async function checkTerminal(browser, storageState, ids, apiOrigin, project) {
  const [, runtimeId] = ids;
  const desktop = await browser.newContext({
    storageState,
    viewport: { width: 1440, height: 900 },
    serviceWorkers: 'block',
  });
  await desktop.addInitScript(() => localStorage.setItem('iapro:welcome:v1:seen', '1'));
  const computer = await desktop.newPage();
  const { context, page, errors } = await phonePage(browser, storageState, {
    ...VIEWPORTS[1],
    language: 'pt-BR',
    theme: 'dark',
  });
  try {
    const link = `${apiOrigin}/p/${project.id}/terminals/${runtimeId}`;
    await computer.goto(link, { waitUntil: 'domcontentloaded' });
    await computer.locator('.xterm').first().click();
    const onComputer = async (command) => {
      await computer.locator('.xterm').first().click();
      await computer.keyboard.type(`${command}\n`);
    };
    await until(async () => (await screenText(computer)).trim(), 'computer prompt');
    const before = await sizeFromShell(computer, onComputer, 'before');
    assert.ok(before.cols > 65, `computer terminal is wide: ${before.cols}`);

    await context.addInitScript(() => {
      const Native = window.WebSocket;
      window.__sockets = [];
      window.WebSocket = class extends Native {
        constructor(...args) {
          super(...args);
          window.__sockets.push(this);
        }
      };
    });
    await presentAsAgents(context, ids);
    await page.goto(`${apiOrigin}/agents`, { waitUntil: 'domcontentloaded' });
    await page.locator(`li[data-runtime-id="${runtimeId}"] button`).first().tap();
    const screen = page.locator('[data-tour="mobile-terminal"]');
    const status = (expected) =>
      until(async () => (await screen.getAttribute('data-status')) === expected, expected);
    await status('watching');
    await until(async () => (await screenText(page)).includes('before='), 'replayed screen');
    await page.waitForTimeout(300);
    await page.screenshot({ path: path.join(artifacts, 'terminal-watching.png') });
    await noSidewaysScroll(page, 'watching');
    const watched = await sizeFromShell(computer, onComputer, 'watched');
    assert.deepEqual(watched, before, 'watching never resizes the computer');
    assert.deepEqual(await smallTargets(page, '[data-tour="mobile-terminal"]'), []);
    console.log('PASS the phone watches without control and without resizing the computer');

    await page.getByRole('button', { name: 'Digitar' }).tap();
    await status('typing');
    const field = page.getByRole('textbox', { name: 'Mensagem para o terminal' });
    const onPhone = async (command) => {
      await field.fill(command);
      await page.getByRole('button', { name: 'Enviar' }).tap();
    };
    const typing = await sizeFromShell(page, onPhone, 'phone');
    assert.ok(typing.cols < 60, `the terminal fits the phone: ${typing.cols}`);
    assert.equal(await field.inputValue(), '', 'a sent message leaves the field');
    await page.screenshot({ path: path.join(artifacts, 'terminal-typing.png') });
    await noSidewaysScroll(page, 'typing');
    assert.deepEqual(await smallTargets(page, '[data-tour="mobile-terminal"]'), []);

    await onPhone('sleep 60');
    await page.getByRole('button', { name: 'Ctrl', exact: true }).tap();
    await field.pressSequentially('c');
    await sizeFromShell(page, onPhone, 'interrupted');
    console.log('PASS typing fits the phone; the latched Ctrl interrupts a command');

    await field.fill('rascunho guardado');
    await page.getByRole('button', { name: 'Concluir' }).tap();
    await status('watching');
    await until(async () => {
      const after = await sizeFromShell(computer, onComputer, `after${Date.now() % 1000}`);
      return after.cols === before.cols && after.rows === before.rows;
    }, 'computer size restored');
    console.log('PASS the computer gets control and its size back');

    await page.getByRole('button', { name: 'Digitar' }).tap();
    await status('typing');
    assert.equal(await field.inputValue(), 'rascunho guardado');
    await page.evaluate(() => {
      Object.defineProperty(document, 'hidden', { configurable: true, get: () => true });
      document.dispatchEvent(new Event('visibilitychange'));
    });
    await status('watching');
    await page.evaluate(() => {
      Object.defineProperty(document, 'hidden', { configurable: true, get: () => false });
      window.__sockets.at(-1).close();
    });
    await status('reconnecting');
    await status('watching');
    console.log('PASS leaving the app returns control; a lost connection comes back watching');

    await page.goBack();
    await page.waitForURL('**/agents');
    assert.deepEqual(errors, []);
  } catch (error) {
    await page.screenshot({ path: path.join(artifacts, 'failure-phone.png') }).catch(() => {});
    await computer
      .screenshot({ path: path.join(artifacts, 'failure-computer.png') })
      .catch(() => {});
    throw error;
  } finally {
    await context.close();
    await desktop.close();
  }
}

async function main() {
  const started = Date.now();
  const { server, bootstrapUrl, isolatedDataDir, isolatedProjectPath, getOutput } =
    await startFixtureServer({ composerFlow: true });
  let browser;
  try {
    const launched = await launchFixtureBrowser(bootstrapUrl, { clearStorage: false });
    browser = launched.browser;
    const { project, apiOrigin } = await seedFixtureProject(
      launched.context,
      bootstrapUrl,
      isolatedProjectPath,
    );
    const ids = await startShells(launched.context, apiOrigin, project, 2);
    const storageState = await launched.context.storageState();
    const variants = VIEWPORTS.flatMap((viewport) =>
      LANGUAGES.flatMap((language) => THEMES.map((theme) => ({ ...viewport, language, theme }))),
    );
    for (let index = 0; index < variants.length; index += 6) {
      await Promise.all(
        variants
          .slice(index, index + 6)
          .map((variant) => checkList(browser, storageState, ids, apiOrigin, variant)),
      );
    }
    console.log(`PASS agent list in ${variants.length} size, theme and language combinations`);
    await checkReply(browser, storageState, ids, apiOrigin);
    console.log('PASS a question is answered once, from the list, under the server guard');
    await checkTerminal(browser, storageState, ids, apiOrigin, project);
    console.log(`done in ${Math.round((Date.now() - started) / 1000)}s`);
  } catch (error) {
    console.error(
      getOutput()
        .replace(/nexus_bootstrap=[a-f0-9]+/gi, '[REDACTED]')
        .slice(-2000),
    );
    throw error;
  } finally {
    if (browser) await browser.close().catch(() => {});
    await terminateProcess(server);
    if (!process.env.NEXUS_E2E_DATA_DIR) rmSync(isolatedDataDir, { recursive: true, force: true });
  }
}

main().catch((error) => {
  console.error(error);
  process.exitCode = 1;
});
