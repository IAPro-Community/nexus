#!/usr/bin/env node
// Browser E2E of the phone flow over a real server and real terminals. Only
// the attention state of the runtimes is controlled, so no AI provider runs.
import assert from 'node:assert/strict';
import AxeBuilder from '@axe-core/playwright';
import { execFileSync } from 'node:child_process';
import { existsSync, mkdirSync, rmSync, writeFileSync } from 'node:fs';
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
const fixtureHome = path.join(artifacts, '.fixture-home');
mkdirSync(fixtureHome, { recursive: true });
const fixtureShell = path.join(fixtureHome, 'nexus-e2e-shell');
writeFileSync(fixtureShell, '#!/bin/sh\nexec /bin/bash --noprofile --norc "$@"\n', {
  mode: 0o755,
});

// A first-run wizard of the operator's own shell would swallow the typing.
// Skip host startup files too: global bashrc files can overwrite PS1 and put
// the workstation username, hostname, and home path into captured screenshots.
process.env.SHELL = fixtureShell;
process.env.HOME = fixtureHome;
process.env.USERPROFILE = fixtureHome;
process.env.NEXUS_REAL_HOME = fixtureHome;
process.env.AI_REAL_HOME = fixtureHome;
process.env.PS1 = 'nexus-e2e$ ';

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
  {
    title: 'Documentação da API',
    attention_reason: 'WORKING',
    attention_kind: 'working',
    attention_source: 'SIGNALLED',
  },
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
async function presentAsAgents(context, ids, states = QUESTIONS) {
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
        ...states[index],
      });
    }
    await route.fulfill({ response, body: JSON.stringify(runtimes) });
  });
}

async function checkAxe(page, label, exclude = []) {
  let builder = new AxeBuilder({ page });
  for (const selector of exclude) builder = builder.exclude(selector);
  const report = await builder.analyze();
  const nodeMarkup = await page.evaluate(
    (selectors) => {
      return selectors.map((selector) => {
        const element = document.querySelector(selector);
        return element?.outerHTML.slice(0, 1200) ?? '';
      });
    },
    report.violations.flatMap(({ nodes }) => nodes.map(({ target }) => target[0])),
  );
  let nodeIndex = 0;
  assert.deepEqual(
    report.violations.map(({ id, impact, description, nodes }) => ({
      id,
      impact,
      description,
      nodes: nodes.map(({ target, failureSummary }) => ({
        target,
        failureSummary,
        markup: nodeMarkup[nodeIndex++],
      })),
    })),
    [],
    `${label} accessibility violations`,
  );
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
    if (variant.width === 390 && variant.theme === 'dark' && variant.language === 'pt-BR') {
      await checkAxe(page, 'mobile agent inbox (390x844)');
    }
    assert.deepEqual(await smallTargets(page, '[data-tour="mobile-agent-inbox"]'), [], label);
    assert.deepEqual(await smallTargets(page, 'nav'), [], label);
    assert.deepEqual(errors, [], label);
  } finally {
    await context.unrouteAll({ behavior: 'wait' });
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
    await context.unrouteAll({ behavior: 'wait' });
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

// Chromium supplies a virtual microphone. Only provider transcription is stubbed.
async function simulateDictation(context, origin) {
  let uploads = 0;
  await context.route('**/api/v1/voice/settings', (route) =>
    route.fulfill({
      json: {
        enabled: true,
        terminal_enabled: true,
        language: 'pt-BR',
        max_capture_seconds: 60,
        providers: [{ enabled: true, configured: true }],
      },
    }),
  );
  await context.route('**/api/v1/voice/transcribe', (route) => {
    uploads++;
    assert.match(route.request().headers()['content-type'], /multipart\/form-data/);
    return route.fulfill({
      json: { text: 'ditado em revisão', provider: 'fixture', model: 'test' },
    });
  });
  await context.addInitScript(() => {
    let denyNextRequest = true;
    window.stoppedTracks = 0;
    const nativeGetUserMedia = navigator.mediaDevices.getUserMedia.bind(navigator.mediaDevices);
    const nativeStopTrack = MediaStreamTrack.prototype.stop;
    MediaStreamTrack.prototype.stop = function stopTrack() {
      window.stoppedTracks++;
      nativeStopTrack.call(this);
    };
    navigator.mediaDevices.getUserMedia = async (constraints) => {
      if (denyNextRequest) {
        denyNextRequest = false;
        throw new DOMException('denied', 'NotAllowedError');
      }
      const stream = await nativeGetUserMedia(constraints);
      return stream;
    };
  });
  return {
    uploads: () => uploads,
    grantMicrophone: () => context.grantPermissions(['microphone'], { origin }),
  };
}

async function checkTerminal(browser, storageState, ids, apiOrigin, project) {
  const [, runtimeId] = ids;
  const desktop = await browser.newContext({
    storageState,
    viewport: { width: 1440, height: 900 },
    serviceWorkers: 'block',
  });
  await desktop.addInitScript(() => localStorage.setItem('iapro:welcome:v1:seen', '1'));
  await desktop.addInitScript(() => {
    const Native = window.WebSocket;
    window.__terminalPaneSockets = [];
    window.WebSocket = class extends Native {
      constructor(...args) {
        super(...args);
        window.__terminalPaneSockets.push(this);
      }
    };
  });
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
    const initialTerminalText = await until(
      async () => (await screenText(computer)).trim(),
      'computer prompt',
    );
    assert.match(initialTerminalText, /nexus-e2e\$/i, 'fixture shell prompt is deterministic');
    assert.doesNotMatch(
      initialTerminalText,
      /[\w.-]+@[\w.-]+|\/home\/[^/\s]+/i,
      'fixture shell prompt must not expose host identity or home paths',
    );
    const before = await sizeFromShell(computer, onComputer, 'before');
    assert.ok(before.cols > 65, `computer terminal is wide: ${before.cols}`);
    await computer.evaluate(() => {
      const socket = window.__terminalPaneSockets.at(-1);
      const originalSend = socket.send.bind(socket);
      window.__terminalPanePromotionAnswers = [];
      socket.send = (raw) => {
        const frame = JSON.parse(raw);
        if (frame.type === 'promotion_answer') {
          window.__terminalPanePromotionAnswers.push(frame.data);
          // ASK is injected locally below, so sending its answer to the live
          // server would correctly produce PROMOTION_EXPIRED and race the
          // next synthetic ASK. This assertion is about the UI contract only.
          return;
        }
        originalSend(raw);
      };
    });
    await computer.evaluate(() => {
      window.__terminalPaneSockets.at(-1).dispatchEvent(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'promotion',
            role: 'ASK',
            data: 'E2E_MISSION_CONFIRMATION',
          }),
        }),
      );
    });
    await computer.getByText('E2E_MISSION_CONFIRMATION', { exact: true }).waitFor();
    const promotionDialog = computer.getByRole('dialog');
    await promotionDialog.getByRole('button', { name: 'Manter com o Lead' }).click();
    await until(
      async () =>
        (await computer.evaluate(() => window.__terminalPanePromotionAnswers)).length === 1,
      'desktop confirmation dialog sends promotion_answer',
    );
    assert.deepEqual(await computer.evaluate(() => window.__terminalPanePromotionAnswers), ['n']);
    await promotionDialog.waitFor({ state: 'detached' });
    await computer.evaluate(() => {
      const socket = window.__terminalPaneSockets.at(-1);
      socket.dispatchEvent(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'promotion',
            role: 'ASK',
            data: 'E2E_MISSION_CONFIRMATION_DROPPED',
          }),
        }),
      );
    });
    const disconnectedPromotionDialog = computer.getByRole('dialog');
    await disconnectedPromotionDialog.waitFor();
    await computer.evaluate(() => {
      window.__terminalPaneSockets.at(-1).dispatchEvent(
        new MessageEvent('message', {
          data: JSON.stringify({ type: 'lease', role: 'VIEW_ONLY' }),
        }),
      );
    });
    await disconnectedPromotionDialog.waitFor({ state: 'detached' });
    assert.deepEqual(await computer.evaluate(() => window.__terminalPanePromotionAnswers), ['n']);
    await computer.evaluate(() => {
      window.__terminalPaneSockets.at(-1).dispatchEvent(
        new MessageEvent('message', {
          data: JSON.stringify({ type: 'lease', role: 'CONTROL' }),
        }),
      );
    });
    await computer.evaluate(() => {
      window.__terminalPaneSockets.at(-1).dispatchEvent(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'promotion',
            role: 'STARTING',
            id: 'terminal-pane-mission',
            prompt: 'Crie uma Mission de teste',
          }),
        }),
      );
    });
    await computer
      .getByText('A admissão da Mission está pendente. Aguarde a confirmação antes de continuar.')
      .waitFor();
    await computer.evaluate(() => {
      window.__terminalPaneSockets.at(-1).dispatchEvent(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'promotion',
            role: 'PROMOTED',
            id: 'terminal-pane-mission',
            data: 'E2E_MISSION_STARTED',
          }),
        }),
      );
    });
    await computer
      .getByText('Mission iniciada; o Lead receberá a síntese ao concluir.', { exact: true })
      .waitFor();
    await computer.evaluate(() => {
      const socket = window.__terminalPaneSockets.at(-1);
      socket.dispatchEvent(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'promotion',
            role: 'BLOCKED',
            id: 'blocked-prompt-a',
            prompt: 'Pedido A para restaurar',
            code: 'MISSION_ADMISSION_BLOCKED',
          }),
        }),
      );
      socket.dispatchEvent(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'promotion',
            role: 'STARTING',
            id: 'pending-prompt-b',
            prompt: 'Pedido B em admissão',
            code: 'MISSION_ADMISSION_INPUT_PAUSED',
          }),
        }),
      );
    });
    await computer
      .getByText(
        'A admissão da Mission está em andamento. A entrada do terminal foi pausada; digite novamente depois.',
        { exact: true },
      )
      .waitFor();
    const restorePrompt = computer.getByRole('button', {
      name: 'Reinserir pedido no terminal',
    });
    await restorePrompt.waitFor();
    assert.equal(await restorePrompt.isDisabled(), true, 'restore waits for the active admission');
    await computer.evaluate(() => {
      window.__terminalPaneSockets.at(-1).dispatchEvent(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'promotion',
            role: 'PROMOTED',
            id: 'pending-prompt-b',
          }),
        }),
      );
    });
    await until(() => restorePrompt.isEnabled(), 'restoring prompt A is available after B settles');
    await computer.getByRole('button', { name: 'Descartar pedido preservado da Mission' }).click();
    await computer.evaluate(() => {
      window.__terminalPaneSockets.at(-1).dispatchEvent(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'lease',
            role: 'VIEW_ONLY',
            code: 'MISSION_ADMISSION_RELEASED',
          }),
        }),
      );
    });
    const terminalStatus = computer.locator('[data-terminal-promotion-status]');
    await terminalStatus.waitFor({ state: 'detached' });
    const terminalBeforeLeaseError = await computer.locator('.xterm').first().boundingBox();
    const terminalRowsBeforeLeaseError = await computer.locator('.xterm-rows > div').count();
    await computer.evaluate(() => {
      const socket = window.__terminalPaneSockets.at(-1);
      socket.dispatchEvent(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'error',
            code: 'HOST_LEASE_WRITE_FAILED',
            data: 'E2E_HOST_LEASE_ERROR',
          }),
        }),
      );
    });
    await computer
      .getByText('Não foi possível assumir o terminal. Tente novamente.', { exact: true })
      .waitFor();
    const terminalAfterLeaseError = await computer.locator('.xterm').first().boundingBox();
    const terminalRowsAfterLeaseError = await computer.locator('.xterm-rows > div').count();
    assert.equal(
      Math.round(terminalAfterLeaseError.height),
      Math.round(terminalBeforeLeaseError.height),
      'status overlays do not change the usable PTY height',
    );
    assert.equal(
      terminalRowsAfterLeaseError,
      terminalRowsBeforeLeaseError,
      'status overlays do not change the xterm row count',
    );
    assert.equal(
      await terminalStatus.count(),
      1,
      'terminal exposes a localized later lease error in its status overlay',
    );
    assert.equal(
      (await terminalStatus.innerText()).trim(),
      'Não foi possível assumir o terminal. Tente novamente.',
    );
    await computer.screenshot({ path: path.join(artifacts, 'terminal-status-overlay.png') });
    await computer.evaluate(() => {
      window.__terminalPaneSockets.at(-1).dispatchEvent(
        new MessageEvent('message', {
          data: JSON.stringify({ type: 'lease', role: 'CONTROL' }),
        }),
      );
    });
    await terminalStatus.waitFor({ state: 'detached' });
    await computer.evaluate(() => {
      window.__terminalPaneSockets.at(-1).dispatchEvent(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'error',
            code: 'HOST_LEASE_TRANSFER_FAILED',
            data: 'E2E_HOST_LEASE_TRANSFER_ERROR',
          }),
        }),
      );
    });
    await computer
      .getByText('Não foi possível assumir o terminal. Tente novamente.', { exact: true })
      .waitFor();
    await computer.evaluate(() => {
      window.__terminalPaneSockets.at(-1).dispatchEvent(
        new MessageEvent('message', {
          data: JSON.stringify({ type: 'lease', role: 'CONTROL' }),
        }),
      );
    });
    await terminalStatus.waitFor({ state: 'detached' });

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
    const dictation = await simulateDictation(context, apiOrigin);
    await page.goto(`${apiOrigin}/agents`, { waitUntil: 'domcontentloaded' });
    await page.locator(`li[data-runtime-id="${runtimeId}"] button`).first().tap();
    const screen = page.locator('[data-tour="mobile-terminal"]');
    const status = (expected) =>
      until(async () => (await screen.getAttribute('data-status')) === expected, expected);
    await status('watching');
    await until(async () => (await screenText(page)).includes('before='), 'replayed screen');
    await page.waitForTimeout(300);
    await page.screenshot({ path: path.join(artifacts, 'terminal-watching.png') });
    await page.evaluate(() => {
      window.__sockets.at(-1).dispatchEvent(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'lease',
            role: 'VIEW_ONLY',
            code: 'MISSION_ADMISSION_IN_PROGRESS',
          }),
        }),
      );
    });
    const missionPaused = screen.getByText(
      'A admissão da Mission está em andamento; a entrada do terminal foi pausada. Aguarde e digite novamente depois.',
      { exact: true },
    );
    await missionPaused.waitFor();
    await page.evaluate(() => {
      window.__sockets.at(-1).dispatchEvent(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'lease',
            role: 'VIEW_ONLY',
            code: 'MISSION_ADMISSION_RELEASED',
          }),
        }),
      );
    });
    await missionPaused.waitFor({ state: 'detached' });
    await noSidewaysScroll(page, 'watching');
    const watched = await sizeFromShell(computer, onComputer, 'watched');
    assert.deepEqual(watched, before, 'watching never resizes the computer');
    assert.deepEqual(await smallTargets(page, '[data-tour="mobile-terminal"]'), []);
    await page.evaluate(() => {
      window.__copiedTerminal = '';
      Object.defineProperty(navigator, 'clipboard', {
        configurable: true,
        value: {
          writeText: async (text) => {
            window.__copiedTerminal = text;
          },
        },
      });
    });
    await screen.getByRole('button', { name: 'Ler e copiar terminal' }).tap();
    const readerDialog = page.getByRole('dialog');
    await readerDialog.waitFor();
    await readerDialog.getByRole('button', { name: 'Copiar tela' }).tap();
    await readerDialog.getByText('Texto do terminal copiado.').waitFor();
    const copied = await page.evaluate(() => window.__copiedTerminal);
    assert.ok(copied && copied.trim().length > 0, 'reader copies visible terminal text');
    await page.keyboard.press('Escape');
    await readerDialog.waitFor({ state: 'detached' });
    console.log('PASS the phone watches without control and without resizing the computer');

    await page.getByRole('button', { name: 'Digitar' }).tap();
    await status('typing');
    const field = page.getByRole('textbox', { name: 'Mensagem para o terminal' });
    const direct = screen.locator('.xterm textarea');
    assert.equal(await field.count(), 0, 'typing starts in the terminal');
    await until(
      () => direct.evaluate((el) => !el.readOnly && el === document.activeElement),
      'direct focus',
    );
    const live = async (command) => {
      await page.keyboard.type(command);
      await page.keyboard.press('Enter');
    };
    const dimensions = await sizeFromShell(page, live, 'direct');
    assert.ok(dimensions.cols < 60);
    await direct.evaluate((el) => el.blur());
    await screen.locator('.xterm-screen').tap();
    await until(
      () => direct.evaluate((el) => el === document.activeElement),
      'tap restores keyboard',
    );
    await page.keyboard.type('echo MOBILE_OKx');
    await direct.evaluate((el) => {
      for (const inputType of ['deleteContentBackward', 'insertLineBreak']) {
        el.dispatchEvent(
          new InputEvent('beforeinput', { inputType, bubbles: true, cancelable: true }),
        );
      }
    });
    await until(
      async () => (await screenText(page)).split('\n').some((line) => line.trim() === 'MOBILE_OK'),
      'software delete and return',
    );
    await page.keyboard.type('echo ');
    await page.keyboard.insertText('ação');
    await page.keyboard.press('Enter');
    await until(
      async () => (await screenText(page)).split('\n').some((line) => line.trim() === 'ação'),
      'UTF-8 input',
    );
    await page.keyboard.type('echo nx_compl');
    await screen.getByRole('button', { name: 'Tab', exact: true }).tap();
    await until(
      async () => (await screenText(page)).replace(/\s+/g, '').includes('nx_completion.txt'),
      'real bash tab',
    );
    await page.keyboard.press('Enter');
    await page.screenshot({ path: path.join(artifacts, 'terminal-direct.png') });
    await noSidewaysScroll(page, 'direct');
    await screen.getByRole('button', { name: 'Abrir editor de texto' }).tap();
    await field.fill('echo ACK_GUARD');
    await page.evaluate(() => {
      const socket = window.__sockets.at(-1);
      const originalSend = socket.send.bind(socket);
      const originalMessage = socket.onmessage;
      const inputById = new Map();
      socket.send = (raw) => {
        const frame = JSON.parse(raw);
        if (frame.type === 'input' && frame.id) inputById.set(frame.id, frame.data);
        originalSend(raw);
      };
      socket.onmessage = (event) => {
        const frame = JSON.parse(event.data);
        if (frame.type === 'input_ack' && inputById.get(frame.id) === '\r') {
          window.setTimeout(() => originalMessage.call(socket, event), 500);
          return;
        }
        originalMessage.call(socket, event);
      };
      window.__restoreDelayedEnterAck = () => {
        socket.send = originalSend;
        socket.onmessage = originalMessage;
      };
    });
    await page.getByRole('button', { name: 'Enviar' }).tap();
    await until(
      async () => (await screenText(page)).includes('ACK_GUARD'),
      'submitted terminal line',
    );
    const done = screen.getByRole('button', { name: 'Concluir' });
    assert.equal(
      await done.isDisabled(),
      true,
      'terminal control stays locked until Enter is confirmed',
    );
    await until(async () => done.isEnabled(), 'Enter acknowledgement');
    await page.evaluate(() => window.__restoreDelayedEnterAck());
    assert.equal(await field.inputValue(), '', 'a confirmed submission clears the draft');
    await screen.getByRole('button', { name: 'Voltar à digitação direta' }).tap();
    console.log(
      'PASS terminal control stays locked across paste and delayed Enter acknowledgement',
    );
    await screen.getByRole('button', { name: 'Abrir editor de texto' }).tap();
    await field.fill('Crie uma Mission de teste');
    await page.evaluate(() => {
      const socket = window.__sockets.at(-1);
      const originalSend = socket.send.bind(socket);
      window.__restoreMissionBlock = () => {
        socket.send = originalSend;
        delete window.__restoreMissionBlock;
      };
      socket.send = (raw) => {
        const frame = JSON.parse(raw);
        if (frame.type === 'input' && frame.id && frame.data === '\r') {
          queueMicrotask(() => {
            socket.dispatchEvent(
              new MessageEvent('message', {
                data: JSON.stringify({
                  type: 'promotion',
                  role: 'BLOCKED',
                  code: 'MISSION_ADMISSION_BLOCKED',
                  id: frame.id,
                  data: 'Mission admission was blocked before startup.',
                  prompt: 'Crie uma Mission de teste',
                }),
              }),
            );
            socket.dispatchEvent(
              new MessageEvent('message', {
                data: JSON.stringify({ type: 'input_rejected', id: frame.id }),
              }),
            );
          });
          return;
        }
        originalSend(raw);
      };
    });
    await page.getByRole('button', { name: 'Enviar' }).tap();
    await screen.getByText(/A Mission não foi iniciada\. O pedido foi mantido no editor/).waitFor();
    assert.equal(await field.inputValue(), 'Crie uma Mission de teste');
    await page.screenshot({ path: path.join(artifacts, 'terminal-mission-blocked.png') });
    await field.fill('Pedido composto para avaliar');
    await page.evaluate(() => {
      const socket = window.__sockets.at(-1);
      const originalSend = socket.send.bind(socket);
      window.__promotionAnswers = [];
      window.__restorePromotionAnswer = () => {
        socket.send = originalSend;
        delete window.__restorePromotionAnswer;
      };
      socket.send = (raw) => {
        const frame = JSON.parse(raw);
        if (frame.type === 'promotion_answer') {
          window.__promotionAnswers.push(frame.data);
          return;
        }
        if (frame.type === 'input' && frame.id) {
          queueMicrotask(() => {
            window.__promotionInput = (window.__promotionInput || '') + frame.data;
            if (window.__promotionInput.includes('\r')) {
              window.__promotionInput = '';
              socket.dispatchEvent(
                new MessageEvent('message', {
                  data: JSON.stringify({
                    type: 'promotion',
                    role: 'ASK',
                    data: 'Este pedido deve virar uma Mission?',
                  }),
                }),
              );
            }
            socket.dispatchEvent(
              new MessageEvent('message', {
                data: JSON.stringify({ type: 'input_ack', id: frame.id }),
              }),
            );
          });
          return;
        }
        originalSend(raw);
      };
    });
    await page.getByRole('button', { name: 'Enviar' }).tap();
    await until(async () => (await field.inputValue()) === '', 'confirmed editor delivery');
    await page.getByRole('button', { name: 'Promover', exact: true }).waitFor();
    await page.getByRole('button', { name: 'Manter com o Lead', exact: true }).tap();
    await until(
      async () => (await page.evaluate(() => window.__promotionAnswers)).length === 1,
      'explicit phone promotion answer',
    );
    assert.deepEqual(await page.evaluate(() => window.__promotionAnswers), ['n']);
    assert.equal(
      await page.getByRole('button', { name: 'Promover', exact: true }).count(),
      0,
      'the explicit answer closes the pending phone prompt',
    );
    await page.evaluate(() => window.__restorePromotionAnswer());
    console.log('PASS an editor-delivered ASK stays visible until the phone confirms it');
    await page.evaluate(() => {
      const socket = window.__sockets.at(-1);
      socket.send(JSON.stringify({ type: 'input', data: '\u0015' }));
      window.__restoreMissionBlock();
    });
    await field.fill('');
    const backToTyping = screen.getByRole('button', { name: 'Voltar à digitação direta' });
    // Fonts decide whether the row overflows here; a narrow screen always does.
    const editorPhone = page.viewportSize();
    await page.setViewportSize({ width: 240, height: 700 });
    await until(
      () =>
        backToTyping.evaluate((button) => {
          let row = button.parentElement;
          while (row && getComputedStyle(row).overflowX !== 'auto') row = row.parentElement;
          if (row) row.scrollLeft = row.scrollWidth;
          return Boolean(row && row.scrollLeft > 0);
        }),
      'editor keys scrolled sideways',
    );
    await backToTyping.tap();
    const firstKey = screen.getByRole('button', { name: 'Tab', exact: true });
    await until(async () => {
      const box = await firstKey.boundingBox();
      return Boolean(box && box.x >= 0);
    }, 'first key in view after leaving the editor');
    await page.setViewportSize(editorPhone);
    console.log('PASS a blocked Mission keeps the complete prompt in the phone editor');
    const phoneSize = page.viewportSize();
    await page.setViewportSize({ width: 320, height: 400 });
    const extraKeys = screen.getByRole('button', { name: 'Mais teclas do terminal' });
    const leftKey = screen.getByRole('button', { name: 'Seta para a esquerda' });
    const visibleKeys = [
      'Tab',
      'Ctrl',
      'Esc',
      'Mais teclas do terminal',
      'Abrir editor de texto',
      'Enter',
    ];
    for (const name of visibleKeys) {
      const button = screen.getByRole('button', { name, exact: true });
      // Resizing and leaving the editor settle one render later, not at once.
      await until(async () => {
        const box = await button.boundingBox();
        return Boolean(box && box.x >= 0 && box.x + box.width <= 320);
      }, `${name} inside a 320 px screen`);
    }
    assert.equal(await extraKeys.getAttribute('aria-expanded'), 'false');
    assert.equal(await leftKey.count(), 0);
    await extraKeys.tap();
    assert.equal(await extraKeys.getAttribute('aria-expanded'), 'true');
    await noSidewaysScroll(page, 'extra terminal keys');
    await checkAxe(page, 'mobile terminal (320x400)', [
      '.xterm-helper-textarea',
      // xterm appends an offscreen text-width measurement node to body. It is
      // internal layout machinery, not visible page content or an app control.
      'body > div[style*="top: -50000px"]',
    ]);
    assert.deepEqual(await smallTargets(page, '[data-tour="mobile-terminal"]'), []);
    await page.keyboard.type('echo NX_NA_OK');
    for (let step = 0; step < 3; step++) await leftKey.tap();
    await page.keyboard.type('V');
    await screen.getByRole('button', { name: 'Enter', exact: true }).tap();
    await until(
      async () => (await screenText(page)).split('\n').some((line) => line.trim() === 'NX_NAV_OK'),
      'touch cursor editing',
    );
    await page.screenshot({ path: path.join(artifacts, 'terminal-shortcuts.png') });
    await screen.getByRole('button', { name: 'Shift + ←' }).waitFor();
    await screen.getByRole('button', { name: 'Shift + →' }).waitFor();
    await screen.getByRole('tab', { name: 'Símbolos' }).tap();
    await screen.getByRole('button', { name: 'Alt + <' }).waitFor();
    await screen.getByRole('button', { name: '<', exact: true }).waitFor();
    await screen.getByRole('tab', { name: 'Navegação' }).tap();
    await extraKeys.tap();
    assert.equal(await extraKeys.getAttribute('aria-expanded'), 'false');
    await page.waitForTimeout(500);
    const short = await sizeFromShell(page, live, 'short');
    assert.ok(short.rows >= 8, `rows left at 320x400: ${short.rows}`);
    console.log(`PASS ${short.rows} terminal lines stay usable at 320x400`);
    await page.setViewportSize({ width: 844, height: 390 });
    await page.waitForTimeout(300);
    await noSidewaysScroll(page, 'landscape terminal');
    assert.deepEqual(await smallTargets(page, '[data-tour="mobile-terminal"]'), []);
    const landscape = await sizeFromShell(page, live, 'landscape');
    assert.ok(landscape.rows >= 6, `rows left in landscape 844x390: ${landscape.rows}`);
    console.log(`PASS ${landscape.rows} terminal lines stay usable in landscape 844x390`);
    await page.setViewportSize(phoneSize);
    await live('sleep 60');
    await screen.getByRole('button', { name: 'Ctrl', exact: true }).tap();
    await page.keyboard.type('c');
    await sizeFromShell(page, live, 'ctrl');
    const editor = screen.getByRole('button', { name: 'Abrir editor de texto' });
    await editor.tap();
    const originalSize = page.viewportSize();
    await page.setViewportSize({ width: 320, height: 400 });
    await field.fill('git st');
    await screen.getByRole('button', { name: 'git status', exact: true }).waitFor();
    await until(
      () =>
        screen.evaluate((root) => {
          const terminal = root.querySelector('.xterm-screen');
          const tools = root.querySelector('footer');
          return (
            terminal.getBoundingClientRect().bottom <= tools.getBoundingClientRect().top + 1 &&
            terminal.innerText.includes('ctrl=')
          );
        }),
      'terminal refits above editor',
    );
    await noSidewaysScroll(page, 'short editor');
    assert.deepEqual(await smallTargets(page, '[data-tour="mobile-terminal"]'), []);
    await page.screenshot({ path: path.join(artifacts, 'terminal-suggestions.png') });
    await screen.getByRole('button', { name: 'git status', exact: true }).tap();
    assert.equal(await field.inputValue(), 'git status');
    assert.ok(!(await screenText(page)).includes('git status'));
    await page.setViewportSize(originalSize);
    await field.fill('/st');
    await screen.getByRole('button', { name: '/status', exact: true }).tap();
    assert.equal(await field.inputValue(), '/status');
    await screen.getByRole('button', { name: 'Voltar à digitação direta' }).tap();
    assert.equal(await field.count(), 0);
    await editor.tap();
    assert.equal(await field.inputValue(), '/status');
    await field.fill('');
    await screen.getByRole('button', { name: 'Voltar à digitação direta' }).tap();
    await direct.evaluate((el) => {
      const clipboardData = new DataTransfer();
      clipboardData.setData('text/plain', 'echo PASTE_ONE\x03\necho PASTE_TWO');
      el.dispatchEvent(
        new ClipboardEvent('paste', { bubbles: true, cancelable: true, clipboardData }),
      );
    });
    await field.waitFor();
    assert.equal(await field.inputValue(), 'echo PASTE_ONE\necho PASTE_TWO');
    assert.ok(!(await screenText(page)).match(/PASTE_ONE|PASTE_TWO/));
    await screen.getByRole('button', { name: 'Juntar linhas' }).tap();
    assert.equal(await field.inputValue(), 'echo PASTE_ONE echo PASTE_TWO');
    await field.fill('');
    await screen.getByRole('button', { name: 'Voltar à digitação direta' }).tap();
    const mic = screen.getByRole('button', { name: 'Ditar no terminal' });
    await mic.tap();
    await screen.getByText(/Permita o uso do microfone/).waitFor();
    await dictation.grantMicrophone();
    await mic.tap();
    await screen.getByRole('button', { name: 'Parar e transcrever' }).waitFor();
    await screen.getByRole('button', { name: 'Cancelar gravação' }).tap();
    assert.equal(dictation.uploads(), 0);
    await mic.tap();
    await page.evaluate(() => window.__sockets.at(-1).close());
    await status('reconnecting');
    const stopRecording = screen.getByRole('button', { name: 'Parar e transcrever' });
    await stopRecording.waitFor();
    await status('watching');
    await stopRecording.tap();
    await until(async () => dictation.uploads() === 1, 'voice transcription upload');
    await screen.getByText(/A transcrição está guardada neste rascunho/).waitFor();
    await page.getByText('ditado em revisão').waitFor();
    await screen.getByRole('button', { name: 'Digitar' }).tap();
    await status('typing');
    await until(
      async () => (await field.inputValue()) === 'ditado em revisão',
      'review voice in draft',
    );
    assert.ok(!(await screenText(page)).includes('ditado em revisão'));
    assert.equal(dictation.uploads(), 1);
    assert.equal(await page.evaluate(() => window.stoppedTracks), 2);
    await page.screenshot({ path: path.join(artifacts, 'terminal-dictation.png') });
    console.log(
      'PASS direct input, real Tab, optional draft, local suggestions, fake-device MediaRecorder dictation',
    );
    await page.evaluate(() => {
      const socket = window.__sockets.at(-1);
      const originalSend = socket.send.bind(socket);
      window.__restoreSocketSend = () => {
        socket.send = originalSend;
        delete window.__restoreSocketSend;
      };
      socket.send = (data) => {
        const frame = JSON.parse(data);
        if (frame.type === 'input' && frame.id) {
          queueMicrotask(() => {
            socket.dispatchEvent(
              new MessageEvent('message', {
                data: JSON.stringify({ type: 'input_rejected', id: frame.id }),
              }),
            );
          });
          return;
        }
        originalSend(data);
      };
    });
    await field.fill('echo REJECTED_INPUT');
    await page.getByRole('button', { name: 'Enviar' }).tap();
    await screen.getByText(/O terminal não aceitou o envio/).waitFor();
    assert.equal(await field.inputValue(), 'echo REJECTED_INPUT');
    assert.ok(!(await screenText(page)).includes('REJECTED_INPUT'));
    await page.evaluate(() => window.__restoreSocketSend());
    await field.fill('');
    console.log('PASS a rejected terminal send explains the failure and keeps the draft');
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
    assert.ok(await direct.evaluate((el) => el.readOnly && el.inputMode === 'none'));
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

    await page.getByRole('button', { name: 'Digitar' }).tap();
    await status('typing');
    await field.fill('echo NX_ONCE');
    // The connection dies with the text on its way.
    await page.evaluate(() => {
      const socket = window.__sockets.at(-1);
      const originalSend = socket.send.bind(socket);
      socket.send = (data) => {
        try {
          const frame = JSON.parse(data);
          if (frame.type === 'input') {
            socket.close();
            return;
          }
        } catch {
          // Forward non-JSON frames untouched.
        }
        originalSend(data);
      };
    });
    await page.getByRole('button', { name: 'Enviar' }).tap();
    await screen.getByText(/Sem confirmação de que o computador recebeu/).waitFor();
    await status('watching');
    await page.getByRole('button', { name: 'Digitar' }).tap();
    await status('typing');
    assert.equal(await field.inputValue(), 'echo NX_ONCE', 'the unconfirmed draft stays');
    assert.ok(!(await screenText(page)).includes('NX_ONCE'), 'nothing is resent by itself');
    await field.fill('');
    console.log('PASS a text lost with the connection stays in the field and is not resent');

    await field.fill('Crie uma Mission lenta');
    await page.evaluate(() => {
      const socket = window.__sockets.at(-1);
      const originalSend = socket.send.bind(socket);
      let heartbeat;
      let pendingFrameId = '';
      const emit = (role, id) =>
        socket.dispatchEvent(
          new MessageEvent('message', {
            data: JSON.stringify({
              type: 'promotion',
              role,
              id,
              ...(role === 'STARTING' ? { prompt: 'Crie uma Mission lenta' } : {}),
              ...(role === 'PROMOTED' ? { data: 'A Mission foi iniciada pelo Nexus.' } : {}),
            }),
          }),
        );
      window.__completeSlowMission = () => {
        clearInterval(heartbeat);
        if (!pendingFrameId) return;
        const id = pendingFrameId;
        pendingFrameId = '';
        emit('PROMOTED', id);
        socket.dispatchEvent(
          new MessageEvent('message', {
            data: JSON.stringify({ type: 'input_ack', id }),
          }),
        );
      };
      window.__restoreSlowMission = () => {
        clearInterval(heartbeat);
        socket.send = originalSend;
        delete window.__completeSlowMission;
        delete window.__restoreSlowMission;
      };
      socket.send = (raw) => {
        const frame = JSON.parse(raw);
        if (frame.type === 'input' && frame.id && frame.data === '\r') {
          queueMicrotask(() => {
            pendingFrameId = frame.id;
            emit('STARTING', frame.id);
            heartbeat = setInterval(() => emit('STARTING', frame.id), 3000);
          });
          return;
        }
        originalSend(raw);
      };
    });
    await page.getByRole('button', { name: 'Enviar' }).tap();
    const submit = page.getByRole('button', { name: 'Enviar', exact: true });
    await screen.getByText(/A confirmação da Mission está pendente/).waitFor();
    await page.waitForTimeout(10_500);
    assert.equal(await submit.isDisabled(), true, 'slow Mission admission cannot be resubmitted');
    assert.equal(await field.inputValue(), 'Crie uma Mission lenta');
    await page.screenshot({ path: path.join(artifacts, 'terminal-mission-starting.png') });
    await page.evaluate(() => window.__completeSlowMission());
    await screen.getByText('A Mission foi iniciada pelo Nexus.').waitFor({ timeout: 5000 });
    assert.equal(await field.inputValue(), '', 'confirmed slow Mission clears its prompt');
    assert.equal(
      await screen
        .getByRole('button', { name: 'Já conferi a atividade; liberar outro envio' })
        .count(),
      0,
      'a confirmed Mission releases the retry guard without a manual check',
    );
    await page.evaluate(() => window.__restoreSlowMission());
    console.log('PASS slow Mission admission stays locked beyond the original ACK timeout');

    await field.fill('Crie uma Mission cancelada');
    await page.evaluate(() => {
      const socket = window.__sockets.at(-1);
      const originalSend = socket.send.bind(socket);
      let admissionId = '';
      let heartbeat;
      let cancelTimer;
      window.__restoreCancelledMission = () => {
        clearInterval(heartbeat);
        clearTimeout(cancelTimer);
        socket.send = originalSend;
        delete window.__restoreCancelledMission;
      };
      socket.send = (raw) => {
        const frame = JSON.parse(raw);
        if (frame.type === 'input' && frame.id && frame.data === '\r') {
          admissionId = frame.id;
          queueMicrotask(() => {
            socket.dispatchEvent(
              new MessageEvent('message', {
                data: JSON.stringify({
                  type: 'promotion',
                  role: 'STARTING',
                  id: admissionId,
                  prompt: 'Crie uma Mission cancelada',
                }),
              }),
            );
          });
          return;
        }
        if (frame.type === 'input' && frame.data === '\x03') {
          queueMicrotask(() => {
            socket.dispatchEvent(
              new MessageEvent('message', {
                data: JSON.stringify({
                  type: 'promotion',
                  role: 'STARTING',
                  code: 'MISSION_ADMISSION_CANCEL_REQUESTED',
                  id: admissionId,
                  prompt: 'Crie uma Mission cancelada',
                }),
              }),
            );
            heartbeat = setInterval(() => {
              socket.dispatchEvent(
                new MessageEvent('message', {
                  data: JSON.stringify({
                    type: 'promotion',
                    role: 'STARTING',
                    code: 'MISSION_ADMISSION_CANCEL_REQUESTED',
                    id: admissionId,
                    prompt: 'Crie uma Mission cancelada',
                  }),
                }),
              );
            }, 700);
            cancelTimer = setTimeout(() => {
              clearInterval(heartbeat);
              socket.dispatchEvent(
                new MessageEvent('message', {
                  data: JSON.stringify({
                    type: 'promotion',
                    role: 'CANCELLED',
                    id: admissionId,
                    code: 'MISSION_ADMISSION_CANCELLED',
                  }),
                }),
              );
              socket.dispatchEvent(
                new MessageEvent('message', {
                  data: JSON.stringify({ type: 'input_rejected', id: admissionId }),
                }),
              );
            }, 4000);
          });
          return;
        }
        originalSend(raw);
      };
    });
    await page.getByRole('button', { name: 'Enviar' }).tap();
    await screen.getByText(/A confirmação da Mission está pendente/).waitFor();
    await field.fill('rascunho preservado');
    await screen.getByRole('button', { name: 'Voltar à digitação direta' }).tap();
    await screen.getByRole('button', { name: 'Mais teclas do terminal' }).tap();
    await screen.getByRole('button', { name: 'Ctrl + C' }).tap();
    const cancelPending = screen.getByText(
      'Cancelamento solicitado; aguardando confirmação da admissão.',
    );
    await cancelPending.waitFor();
    await page.waitForTimeout(2200);
    assert.equal(
      await cancelPending.isVisible(),
      true,
      'STARTING heartbeats keep cancellation feedback',
    );
    await screen.getByRole('button', { name: 'Abrir editor de texto' }).tap();
    assert.equal(
      await field.inputValue(),
      'rascunho preservado',
      'a repeated STARTING frame does not overwrite a draft edited during admission',
    );
    await screen.getByText('A admissão da Mission foi cancelada antes de terminar.').waitFor();
    assert.equal(
      await field.inputValue(),
      'rascunho preservado\nCrie uma Mission cancelada',
      'the cached admission request is restored without replacing the newer phone draft',
    );
    assert.equal(
      await screen
        .getByRole('button', { name: 'Já conferi a atividade; liberar outro envio' })
        .count(),
      0,
      'a confirmed pre-admission cancellation clears the retry guard',
    );
    await page.evaluate(() => window.__restoreCancelledMission());
    console.log('PASS cancelled Mission recovery preserves the returned request and phone draft');

    const openEditor = screen.getByRole('button', { name: 'Abrir editor de texto' });
    if (await openEditor.count()) await openEditor.tap();
    await field.fill('rascunho mais novo');
    await page.evaluate(() => {
      const socket = window.__sockets.at(-1);
      socket.dispatchEvent(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'promotion',
            role: 'STARTING',
            prompt: 'Crie uma Mission\tcom tab',
          }),
        }),
      );
    });
    await until(
      async () => (await field.inputValue()) === 'rascunho mais novo\nCrie uma Mission\tcom tab',
      'direct Mission prompt is recoverable while admission is pending',
    );
    await page.evaluate(() => {
      window.__sockets.at(-1).dispatchEvent(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'promotion',
            role: 'PROMOTED',
          }),
        }),
      );
    });
    await until(
      async () => (await field.inputValue()) === 'rascunho mais novo',
      'confirmed direct Mission removes only its own recovered prompt',
    );
    console.log('PASS confirmed direct Mission removes only its prompt and keeps newer draft');

    await field.fill('Crie uma Mission para cancelar após reconexão');
    await page.evaluate(() => {
      const socket = window.__sockets.at(-1);
      const originalSend = socket.send.bind(socket);
      let admissionId = '';
      window.__restoreReconnectedMission = () => {
        socket.send = originalSend;
        delete window.__restoreReconnectedMission;
      };
      const emit = (payload) =>
        socket.dispatchEvent(new MessageEvent('message', { data: JSON.stringify(payload) }));
      socket.send = (raw) => {
        const frame = JSON.parse(raw);
        if (frame.type === 'input' && frame.id && frame.data === '\r') {
          admissionId = frame.id;
          queueMicrotask(() =>
            emit({
              type: 'promotion',
              role: 'STARTING',
              id: admissionId,
              prompt: 'Crie uma Mission para cancelar após reconexão',
            }),
          );
          return;
        }
        if (frame.type === 'mission_cancel') {
          queueMicrotask(() => {
            emit({
              type: 'promotion',
              role: 'STARTING',
              code: 'MISSION_ADMISSION_CANCEL_REQUESTED',
              id: admissionId,
              prompt: 'Crie uma Mission para cancelar após reconexão',
            });
            setTimeout(() => {
              emit({
                type: 'promotion',
                role: 'CANCELLED',
                code: 'MISSION_ADMISSION_CANCELLED',
                id: admissionId,
                prompt: 'Crie uma Mission para cancelar após reconexão',
              });
              emit({ type: 'input_ack', id: admissionId });
            }, 100);
          });
          return;
        }
        originalSend(raw);
      };
    });
    await page.getByRole('button', { name: 'Enviar', exact: true }).tap();
    await screen.getByText(/A confirmação da Mission está pendente/).waitFor();
    await page.evaluate(() => {
      window.__sockets.at(-1).dispatchEvent(
        new MessageEvent('message', {
          data: JSON.stringify({ type: 'lease', role: 'VIEW_ONLY' }),
        }),
      );
    });
    await status('watching');
    await page.evaluate(() => {
      window.__sockets.at(-1).dispatchEvent(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'promotion',
            role: 'STARTING',
            id: 'mission-reconnected',
            prompt: 'Crie uma Mission para cancelar após reconexão',
          }),
        }),
      );
    });
    const cancelAdmission = screen.getByRole('button', { name: 'Cancelar admissão' });
    await cancelAdmission.waitFor();
    await page.screenshot({
      path: path.join(artifacts, 'terminal-mission-reconnected-starting.png'),
    });
    await cancelAdmission.tap();
    await screen.getByText('A admissão da Mission foi cancelada antes de terminar.').waitFor();
    const preservedMission = screen.getByText('Crie uma Mission para cancelar após reconexão', {
      exact: true,
    });
    await preservedMission.waitFor();
    assert.equal(
      await preservedMission.textContent(),
      'Crie uma Mission para cancelar após reconexão',
      'the reconnection cancellation preserves the Mission request for review',
    );
    await page.evaluate(() => window.__restoreReconnectedMission());
    console.log('PASS a watching terminal can cancel Mission admission after reconnecting');

    await screen.getByRole('button', { name: 'Digitar' }).tap();
    await status('typing');
    await field.fill('Crie uma Mission incerta');
    await page.evaluate(() => {
      const socket = window.__sockets.at(-1);
      const originalSend = socket.send.bind(socket);
      window.__inputFrameCount = 0;
      window.__restoreUncertainMission = () => {
        socket.send = originalSend;
        delete window.__restoreUncertainMission;
      };
      socket.send = (raw) => {
        const frame = JSON.parse(raw);
        if (frame.type === 'input') window.__inputFrameCount++;
        if (frame.type === 'input' && frame.id && frame.data === '\r') {
          queueMicrotask(() => {
            socket.dispatchEvent(
              new MessageEvent('message', {
                data: JSON.stringify({
                  type: 'promotion',
                  role: 'BLOCKED',
                  code: 'MISSION_ADMISSION_UNKNOWN',
                  id: frame.id,
                  data: 'Mission admission could not be confirmed.',
                  prompt: 'Crie uma Mission incerta',
                }),
              }),
            );
            socket.dispatchEvent(
              new MessageEvent('message', {
                data: JSON.stringify({ type: 'input_rejected', id: frame.id }),
              }),
            );
          });
          return;
        }
        originalSend(raw);
      };
    });
    await page.getByRole('button', { name: 'Enviar' }).tap();
    await screen
      .getByRole('button', { name: 'Já conferi a atividade; liberar outro envio' })
      .waitFor();
    assert.equal(await field.inputValue(), 'Crie uma Mission incerta');
    await page.screenshot({ path: path.join(artifacts, 'terminal-mission-uncertain.png') });
    await screen.getByRole('button', { name: 'Voltar à digitação direta' }).tap();
    const moreKeys = screen.getByRole('button', { name: 'Mais teclas do terminal' });
    if ((await moreKeys.getAttribute('aria-expanded')) !== 'true') await moreKeys.tap();
    const framesBeforeEnter = await page.evaluate(() => window.__inputFrameCount);
    await screen.getByRole('button', { name: 'Enter', exact: true }).tap();
    assert.equal(
      await page.evaluate(() => window.__inputFrameCount),
      framesBeforeEnter,
      'the terminal Enter shortcut cannot submit while Mission state is uncertain',
    );
    await screen.getByRole('button', { name: 'Ctrl + C' }).tap();
    assert.ok(
      (await page.evaluate(() => window.__inputFrameCount)) > framesBeforeEnter,
      'interrupt remains available so the user can inspect and stop terminal work',
    );
    await screen.getByRole('button', { name: 'Já conferi a atividade; liberar outro envio' }).tap();
    await page.evaluate(() => window.__restoreUncertainMission());
    console.log('PASS uncertain Mission guard blocks Enter while leaving interrupt available');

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
    await context.unrouteAll({ behavior: 'wait' });
    await context.close();
    await desktop.close();
  }
}

function git(repo, ...args) {
  return execFileSync(
    'git',
    ['-C', repo, '-c', 'user.name=Fixture', '-c', 'user.email=fixture@example.invalid', ...args],
    { encoding: 'utf8' },
  );
}

/** Two pending files on top of one commit, so the review reads real Git. */
function pendingChanges(repo) {
  if (!existsSync(path.join(repo, '.git'))) git(repo, 'init', '-q');
  git(repo, 'config', 'user.name', 'Fixture');
  git(repo, 'config', 'user.email', 'fixture@example.invalid');
  mkdirSync(path.join(repo, 'src/checkout'), { recursive: true });
  const total = path.join(repo, 'src/checkout/total.ts');
  const tax = path.join(repo, 'src/checkout/tax.ts');
  writeFileSync(total, 'export const total = (items: number[]) => items.length;\n');
  writeFileSync(tax, 'export const tax = 0.1;\n');
  git(repo, 'add', '-A');
  git(repo, 'commit', '-qm', 'chore: base');
  writeFileSync(
    total,
    'export const total = (items: number[]) => items.reduce((sum, value) => sum + value, 0);\n',
  );
  writeFileSync(tax, 'export const tax = 0.12;\n');
}

async function checkReview(
  browser,
  storageState,
  ids,
  apiOrigin,
  project,
  repo,
  variant,
  missingWorkspace = false,
) {
  const { context, page, errors } = await phonePage(browser, storageState, variant);
  const label = `${variant.width}-${variant.theme}-${variant.language}`;
  const asked = [];
  try {
    await presentAsAgents(context, ids, [
      {
        title: 'Revisor de checkout',
        agent_id: 'unavailable-origin',
        attention_reason: 'COMPLETED',
        attention_kind: 'completed',
        // Only what the CLI reported counts as finished.
        attention_source: 'SIGNALLED',
        ...(missingWorkspace ? { workspace: path.join(repo, 'removed-worktree') } : {}),
      },
      QUESTIONS[1],
    ]);
    await context.route(`**/projects/${project.id}/agents`, (route) =>
      route.request().method() === 'GET'
        ? route.fulfill({
            json: [
              { id: 'reviewer', project_id: project.id, name: 'Revisor', status: 'RUNNING' },
              {
                id: 'reviewer-alt',
                project_id: project.id,
                name: 'Outro revisor',
                status: 'RUNNING',
              },
            ],
          })
        : route.continue(),
    );
    await context.route('**/agents/reviewer/ask', async (route) => {
      asked.push(route.request().postDataJSON());
      // The first answer is lost on the way back.
      if (asked.length === 1) return route.abort('connectionreset');
      await route.fulfill({ status: 202, json: { agent_id: 'reviewer', accepted: true } });
    });
    await page.goto(`${apiOrigin}/agents`, { waitUntil: 'domcontentloaded' });
    await page.locator('li[data-kind="completed"] button:not([data-stop-state])').nth(1).tap();
    const review = page.locator('[data-tour="mobile-diff-review"]');
    const files = review.locator('ul button');
    if (missingWorkspace) {
      await review.getByText(/A pasta de trabalho desta sessão não está mais disponível/).waitFor();
      assert.equal(await files.count(), 0, 'an unavailable worktree never opens the primary diff');
      assert.equal(await review.getByText('Fazer commit', { exact: true }).count(), 0);
      assert.equal(await review.getByText('Pedir ajuste ao agente', { exact: true }).count(), 0);
      assert.deepEqual(errors, []);
      console.log('PASS a missing agent worktree never falls back to the primary diff');
      return;
    }
    await files.first().waitFor({ timeout: 15000 });
    assert.equal(await files.count(), 2, label);
    if (variant.language === 'pt-BR') {
      await review.locator('[data-verification-status]').waitFor();
    }
    await page.screenshot({ path: path.join(artifacts, `changes-${label}.png`) });
    await noSidewaysScroll(page, `changes ${label}`);
    assert.deepEqual(await smallTargets(page, '[data-tour="mobile-diff-review"]'), [], label);
    await files.filter({ hasText: 'total.ts' }).tap();
    await review.getByText('items.reduce').waitFor();
    await page.screenshot({ path: path.join(artifacts, `change-${label}.png`) });
    await noSidewaysScroll(page, `change ${label}`);
    assert.deepEqual(await smallTargets(page, '[data-tour="mobile-diff-review"]'), [], label);
    if (variant.language !== 'pt-BR') {
      await page.goBack();
      await review.waitFor({ state: 'detached' });
      assert.deepEqual(errors, [], label);
      return;
    }

    await page.getByRole('button', { name: 'Voltar aos arquivos' }).tap();
    // Reading is the default: nothing that writes shows before the release.
    assert.equal(await review.getByText('Fazer commit', { exact: true }).count(), 0, label);
    await review.locator('[data-tour="review-lock"]').tap();
    await review.getByText('Fazer commit', { exact: true }).tap();
    await page.getByRole('button', { name: /Adicionar todos/ }).tap();
    const commit = page.getByRole('button', { name: /^Commit \(/ });
    await page
      .getByRole('textbox', { name: /Mensagem do commit/ })
      .fill('fix(checkout): sum the items');
    await until(() => commit.isEnabled(), 'files staged');
    await commit.tap();
    const confirm = page.getByRole('alertdialog');
    await confirm.waitFor();
    assert.match(git(repo, 'log', '-1', '--format=%s'), /^chore: base/, 'no commit before the yes');
    await page.screenshot({ path: path.join(artifacts, 'commit-confirm.png') });
    await confirm.getByRole('button', { name: 'Fazer commit' }).tap();
    await page.getByText('Nenhuma alteração pendente').waitFor();
    assert.match(git(repo, 'log', '-1', '--format=%s'), /^fix\(checkout\): sum the items/);
    console.log('PASS a commit happens only after the confirmation');

    writeFileSync(path.join(repo, 'src/checkout/tax.ts'), 'export const tax = 0.15;\n');
    await page.getByRole('button', { name: 'Atualizar' }).tap();
    await files.first().tap();
    await review.getByText('Pedir ajuste neste arquivo').tap();
    assert.ok(
      await review.evaluate((root) => {
        const patch = root.querySelector('pre');
        const ask = [...root.querySelectorAll('summary')].find((item) =>
          item.textContent?.includes('Pedir ajuste neste arquivo'),
        );
        return Boolean(patch && ask && patch.compareDocumentPosition(ask) & 4);
      }),
      'the file diff remains before the adjustment form',
    );
    const target = review.getByRole('combobox').last();
    const comment = review.getByRole('textbox');
    assert.equal(await target.inputValue(), '', 'no implicit fallback to another agent');
    assert.ok(await comment.isDisabled());
    await target.selectOption('reviewer');
    await comment.fill('Leia a taxa da configuração');
    await target.selectOption('reviewer-alt');
    assert.equal(await comment.inputValue(), '', 'an agent does not inherit another draft');
    await target.selectOption('reviewer');
    assert.equal(await comment.inputValue(), 'Leia a taxa da configuração');
    assert.equal(asked.length, 0, 'choosing an agent does not send an adjustment');
    await checkAxe(page, 'mobile diff review and ask form (390x844)');
    await page.screenshot({ path: path.join(artifacts, 'change-ask.png') });
    await review.getByRole('button', { name: 'Enviar comentário ao agente' }).tap();
    await until(() => asked.length === 1, 'request to the agent');
    assert.match(asked[0].prompt, /File: src\/checkout\/tax\.ts/);
    assert.match(asked[0].prompt, /Leia a taxa/);
    await review.getByText(/O computador não respondeu/).waitFor();
    assert.equal(await comment.inputValue(), 'Leia a taxa da configuração');
    await review.getByRole('button', { name: 'Enviar comentário ao agente' }).tap();
    await until(() => asked.length === 2, 'repeated request');
    assert.equal(asked[1].request_id, asked[0].request_id, 'a repeat keeps its ID');
    await review.waitFor({ state: 'detached' });
    assert.ok(
      new URL(page.url()).pathname.endsWith('/agents/reviewer'),
      'a successful request opens the selected agent without navigating back first',
    );
    // The browser logs the aborted request; anything else is a failure.
    assert.deepEqual(
      errors.filter((entry) => !String(entry).includes('ERR_CONNECTION_RESET')),
      [],
    );
  } catch (error) {
    await page.screenshot({ path: path.join(artifacts, 'failure-review.png') }).catch(() => {});
    throw error;
  } finally {
    await context.unrouteAll({ behavior: 'wait' });
    await context.close();
  }
}

/** The form is real; the provider is not, so a shell stands for the new agent. */
async function checkStart(browser, storageState, ids, apiOrigin, project) {
  const { context, page, errors } = await phonePage(browser, storageState, {
    ...VIEWPORTS[0],
    language: 'pt-BR',
    theme: 'light',
  });
  const calls = [];
  const agent = { id: 'fresh', project_id: project.id, name: 'Claude', status: 'RUNNING' };
  const states = [QUESTIONS[0], { ...QUESTIONS[1] }];
  try {
    await presentAsAgents(context, ids, states);
    await context.route('**/api/v1/resources', (route) =>
      route.fulfill({
        json: {
          policy: 'BALANCED',
          accounts: [
            {
              id: 'claude:pessoal',
              provider: 'claude',
              profile: 'pessoal',
              authenticated: true,
              available: true,
              health: 'healthy',
            },
          ],
        },
      }),
    );
    await context.route(`**/projects/${project.id}/agents`, async (route) => {
      if (route.request().method() === 'POST') {
        calls.push('create');
        await route.fulfill({ status: 201, json: agent });
      } else await route.fulfill({ json: calls.length ? [agent] : [] });
    });
    await context.route('**/api/v1/resources/select', (route) => {
      calls.push('select');
      return route.fulfill({ json: {} });
    });
    await context.route('**/api/v1/agents/fresh/**', async (route) => {
      const action = new URL(route.request().url()).pathname.split('/').pop();
      if (route.request().method() === 'GET') return route.fulfill({ json: {} });
      calls.push(action);
      if (action === 'start') states[1].agent_id = 'fresh';
      return route.fulfill({ json: { status: 'ok' } });
    });
    await page.goto(`${apiOrigin}/agents`, { waitUntil: 'domcontentloaded' });
    await page.getByRole('button', { name: 'Novo', exact: true }).tap();
    const dialog = page.getByRole('dialog');
    const account = dialog.getByLabel('Conta');
    await account.locator('option', { hasText: 'pessoal' }).waitFor({ state: 'attached' });
    if (!(await account.inputValue())) await account.selectOption('claude:pessoal');
    await dialog.getByRole('textbox', { name: 'Pedido' }).fill('Corrija o total do carrinho');
    await page.screenshot({ path: path.join(artifacts, 'start.png') });
    await noSidewaysScroll(page, 'start');
    assert.deepEqual(await smallTargets(page, '[role="dialog"] form'), []);
    await dialog.getByRole('button', { name: 'Iniciar agente' }).tap();
    const screen = page.locator('[data-tour="mobile-terminal"]');
    await screen.waitFor({ timeout: 15000 });
    await page.getByRole('button', { name: 'Digitar' }).tap();
    await until(async () => (await screen.getAttribute('data-status')) === 'typing', 'typing');
    assert.equal(
      await page.getByRole('textbox', { name: 'Mensagem para o terminal' }).inputValue(),
      'Corrija o total do carrinho',
    );
    assert.ok(!(await screenText(page)).includes('Corrija o total'), 'nothing is sent by itself');
    assert.equal(calls.filter((call) => call === 'create').length, 1);
    assert.equal(calls.filter((call) => call === 'start').length, 1);
    const draftAfterReload = async () => {
      await page.reload({ waitUntil: 'domcontentloaded' });
      await page.getByRole('button', { name: 'Digitar' }).tap();
      await until(async () => (await screen.getAttribute('data-status')) === 'typing', 'typing');
      await page.getByRole('button', { name: 'Abrir editor de texto' }).tap();
      return page.getByRole('textbox', { name: 'Mensagem para o terminal' });
    };
    let request = await draftAfterReload();
    assert.equal(await request.inputValue(), 'Corrija o total do carrinho', 'kept on reload');
    await page.getByRole('button', { name: 'Enviar' }).tap();
    await until(async () => (await request.inputValue()) === '', 'request delivered');
    request = await draftAfterReload();
    assert.equal(await request.inputValue(), '', 'a sent request is not offered again');
    assert.deepEqual(errors, []);
  } catch (error) {
    await page.screenshot({ path: path.join(artifacts, 'failure-start.png') }).catch(() => {});
    console.error('start calls', calls);
    throw error;
  } finally {
    await context.unrouteAll({ behavior: 'wait' });
    await context.close();
  }
}

async function main() {
  const started = Date.now();
  const { server, bootstrapUrl, isolatedDataDir, isolatedProjectPath, getOutput } =
    await startFixtureServer({ composerFlow: true, features: ['VOICE_ACTIONS'] });
  let browser;
  try {
    const launched = await launchFixtureBrowser(bootstrapUrl, {
      clearStorage: false,
      fakeMicrophone: true,
    });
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
    const parallelPages = 3;
    for (let index = 0; index < variants.length; index += parallelPages) {
      await Promise.all(
        variants
          .slice(index, index + parallelPages)
          .map((variant) => checkList(browser, storageState, ids, apiOrigin, variant)),
      );
    }
    console.log(`PASS agent list in ${variants.length} size, theme and language combinations`);
    await checkReply(browser, storageState, ids, apiOrigin);
    console.log('PASS a question is answered once, from the list, under the server guard');
    const completion = path.join(isolatedProjectPath, 'nx_completion.txt');
    writeFileSync(completion, '', { flag: 'wx' });
    try {
      await checkTerminal(browser, storageState, ids, apiOrigin, project);
    } finally {
      rmSync(completion);
    }
    pendingChanges(isolatedProjectPath);
    const review = (variant) =>
      checkReview(browser, storageState, ids, apiOrigin, project, isolatedProjectPath, variant);
    await Promise.all([
      review({ ...VIEWPORTS[0], language: 'es', theme: 'light' }),
      review({ ...VIEWPORTS[2], language: 'en', theme: 'dark' }),
      review({ ...VIEWPORTS[3], language: 'en', theme: 'light' }),
    ]);
    await review({ ...VIEWPORTS[1], language: 'pt-BR', theme: 'dark' });
    console.log('PASS changes are read file by file and a request reaches the agent');
    await checkReview(
      browser,
      storageState,
      ids,
      apiOrigin,
      project,
      isolatedProjectPath,
      { ...VIEWPORTS[1], language: 'pt-BR', theme: 'dark' },
      true,
    );
    await checkStart(browser, storageState, ids, apiOrigin, project);
    console.log('PASS a new agent opens with the request waiting in the field');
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
