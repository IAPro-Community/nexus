#!/usr/bin/env node
// Keyboard-only fixture. Run with NEXUS_E2E_BINARY and NEXUS_E2E_DIST_DIR
// from the same source revision. On Linux, Orca runs on a private desktop.
import assert from 'node:assert/strict';
import { spawn, spawnSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { setTimeout as wait } from 'node:timers/promises';
import { fileURLToPath } from 'node:url';
import { chromium } from 'playwright';
import {
  playwrightExecutablePath,
  seedFixtureProject,
  startFixtureServer,
  terminateProcess,
} from './e2e-fixture.mjs';

const out = process.env.NEXUS_E2E_ARTIFACTS_DIR || mkdtempSync(path.join(tmpdir(), 'nex-ax-'));
mkdirSync(out, { recursive: true });
const dist = process.env.NEXUS_E2E_DIST_DIR || fileURLToPath(new URL('../dist/', import.meta.url));
const localReader = ['orca', 'xvfb-run', 'dbus-run-session', 'xauth'].every((name) =>
  existsSync('/usr/bin/' + name),
);
const isolated =
  process.argv.includes('--isolated-reader') &&
  Boolean(process.env.NEXUS_E2E_ORCA_HOME) &&
  process.env.HOME === process.env.NEXUS_E2E_ORCA_HOME;
if (!isolated) await validate();
if (localReader && !isolated) {
  const home = mkdtempSync(path.join(tmpdir(), 'nex-screen-reader-'));
  try {
    const env = {
      ...Object.fromEntries(
        Object.entries(process.env).filter(([k]) => k.startsWith('NEXUS_E2E_')),
      ),
      PATH: process.env.PATH,
      PLAYWRIGHT_EXECUTABLE_PATH:
        process.env.PLAYWRIGHT_EXECUTABLE_PATH ||
        (existsSync(chromium.executablePath())
          ? chromium.executablePath()
          : playwrightExecutablePath()),
      SKIP_BUILD: process.env.SKIP_BUILD || '1',
      NEXUS_E2E_ARTIFACTS_DIR: path.join(out, 'orca'),
      LANG: 'C.UTF-8',
      HOME: home,
      NEXUS_E2E_ORCA_HOME: home,
      XDG_RUNTIME_DIR: home,
      XDG_SESSION_TYPE: 'x11',
      XDG_CONFIG_HOME: path.join(home, 'config'),
      XDG_CACHE_HOME: path.join(home, 'cache'),
      XDG_DATA_HOME: path.join(home, 'data'),
      PULSE_SERVER: 'unix:' + path.join(home, 'muted'),
      ALSA_CONFIG_PATH: '/dev/null',
      GTK_A11Y: 'atspi',
      ACCESSIBILITY_ENABLED: '1',
    };
    const run = spawnSync(
      '/usr/bin/xvfb-run',
      [
        '-a',
        '-s',
        '-screen 0 1920x1200x24 -nolisten tcp',
        '/usr/bin/dbus-run-session',
        '--',
        process.execPath,
        fileURLToPath(import.meta.url),
        '--isolated-reader',
      ],
      { env, stdio: 'inherit' },
    );
    if (run.error) throw run.error;
    if (run.status !== 0) process.exitCode = run.status ?? 1;
  } finally {
    // XDG portals can outlive the session briefly. Never traverse live FUSE mounts.
    for (
      let i = 0;
      i < 100 && readFileSync('/proc/self/mountinfo', 'utf8').includes(home + '/');
      i++
    )
      await wait(100);
    assert.ok(
      !readFileSync('/proc/self/mountinfo', 'utf8').includes(home + '/'),
      'Private desktop mounts still active',
    );
    rmSync(home, { recursive: true, force: true, maxRetries: 5 });
  }
} else if (isolated) {
  await validate();
}

async function validate() {
  const { server, bootstrapUrl, isolatedProjectPath } = await startFixtureServer();
  let browser, reader, wm;
  const trace = path.join(process.env.HOME || tmpdir(), 'orca-ax-' + process.pid + '.log');
  const report = {
    revision: process.env.NEXUS_E2E_REVISION || 'unspecified',
    assets: {},
    chromium: '',
    reader: { available: localReader, enabled: isolated, speech: [] },
    assistant: 'intercepted local reply',
    complete: false,
    keyboard: [],
    screens: [],
    findings: [],
    pageErrors: 0,
    assistantPosts: 0,
  };
  const record = (file, value) =>
    writeFileSync(path.join(out, file + '.json'), JSON.stringify(value, null, 2) + '\n');
  const note = (state, issue) => report.findings.push({ state, issue });
  const spoken = () =>
    !isolated || !existsSync(trace)
      ? []
      : [...readFileSync(trace, 'utf8').matchAll(/SPEECH OUTPUT: '([^'\n]+)'/g)].map((m) => m[1]);
  try {
    if (isolated) {
      if (existsSync('/usr/bin/xfwm4'))
        wm = spawn('/usr/bin/xfwm4', ['--compositor=off'], { stdio: 'ignore' });
      spawnSync('gsettings', [
        'set',
        'org.gnome.desktop.interface',
        'toolkit-accessibility',
        'true',
      ]);
      reader = spawn('/usr/bin/orca', ['--debug-file', trace], { stdio: 'ignore' });
      for (let i = 0; i < 48 && !spoken().length && reader.exitCode === null; i++) await wait(125);
    }
    browser = await chromium.launch({
      headless: !isolated,
      executablePath: playwrightExecutablePath(),
      args: [
        '--lang=pt-BR',
        '--disable-features=Translate,TranslateUI',
        '--force-renderer-accessibility=complete',
        '--disable-dev-shm-usage',
        '--no-sandbox',
      ],
    });
    report.chromium = browser.version();
    const context = await browser.newContext({
      serviceWorkers: 'block',
      reducedMotion: 'reduce',
      locale: 'pt-BR',
      viewport: { width: 1280, height: 800 },
    });
    const { apiOrigin } = await seedFixtureProject(context, bootstrapUrl, isolatedProjectPath);
    for (const key of ['nex-v2.js', 'nex-v2.css', 'nex-v2.html']) {
      const body = await (await context.request.get(apiOrigin + '/' + key)).body();
      assert.ok(body.equals(readFileSync(path.join(dist, key))), key + ' differs from dist');
      report.assets[key] = createHash('sha256').update(body).digest('hex');
    }
    const page = await context.newPage();
    page.setDefaultTimeout(6000);
    page.on('pageerror', () => report.pageErrors++);
    const response = 'Resposta de teste de acessibilidade.';
    await page.route('**/api/v1/nex/assistant', async (route) => {
      if (route.request().method() !== 'POST') return route.continue();
      report.assistantPosts++;
      return route.fulfill({ json: { answer: response, source: 'nexus_snapshot' } });
    });
    const cdp = await context.newCDPSession(page);
    await cdp.send('Accessibility.enable');
    const snapshot = async (state) => {
      const { nodes } = await cdp.send('Accessibility.getFullAXTree');
      const entries = nodes
        .filter(
          (node) =>
            !node.ignored &&
            [
              'button',
              'switch',
              'tab',
              'tablist',
              'tabpanel',
              'dialog',
              'log',
              'textbox',
              'status',
              'region',
              'main',
              'alert',
              'combobox',
              'checkbox',
            ].includes(node.role.value),
        )
        .map((node) => ({
          role: node.role.value,
          name: node.name?.value || '',
          ...Object.fromEntries(
            (node.properties || [])
              .filter((p) =>
                [
                  'selected',
                  'expanded',
                  'pressed',
                  'checked',
                  'live',
                  'focused',
                  'disabled',
                  'multiline',
                ].includes(p.name),
              )
              .map((p) => [p.name, p.value.value]),
          ),
        }));
      const unnamed = entries.filter(
        (item) => !['alert', 'status'].includes(item.role) && !item.name,
      );
      if (unnamed.length) note(state, 'Unnamed AX roles: ' + unnamed.map((e) => e.role).join(', '));
      record('ax-' + state, entries);
      return entries;
    };
    const focused = (selector) =>
      page.evaluate((s) => document.activeElement?.matches(s), selector);
    const press = async (key) => {
      await page.keyboard.press(key);
      await wait(isolated ? 900 : 100);
    };
    const reach = async (selector, key = 'Tab') => {
      await page.locator(selector).waitFor({ state: 'visible' });
      for (let i = 0; i < 35; i++) {
        if (await focused(selector)) {
          if (isolated) await wait(300);
          if (await focused(selector)) return;
        }
        await press(key);
      }
      assert.fail('Keyboard did not reach ' + selector);
    };
    const checkpoint = async (state, selector) => {
      const info = await page.evaluate((s) => {
        const el = document.activeElement;
        const rect = el.getBoundingClientRect();
        const style = getComputedStyle(el);
        return {
          target: el.matches(s),
          focusVisible: el.matches(':focus-visible'),
          indicator:
            (style.outlineStyle !== 'none' && Number.parseFloat(style.outlineWidth) > 0) ||
            style.boxShadow !== 'none',
          exposed: [rect.top + 2, rect.bottom - 2].every((y) =>
            el.contains(document.elementFromPoint(rect.left + rect.width / 2, y)),
          ),
        };
      }, selector);
      report.keyboard.push({ state, ...info });
      if (!info.target || !info.focusVisible || !info.indicator || !info.exposed)
        note(state, 'Check keyboard focus');
    };
    const avatar = '[data-nex-ready] button:not([data-wails-draggable])';
    const selected = '[data-nex-tab][aria-selected="true"]';
    const input = '[data-nex-chat-input]';
    await page.goto(apiOrigin + '/nex-v2.html', { waitUntil: 'networkidle' });
    await page.locator('[data-nex-ready="ready"]').waitFor();
    await page.bringToFront();
    if (isolated) {
      // Orca can position its browse cursor after the browser's network idle event.
      // Start the keyboard sequence only once the reader has processed the document.
      for (let i = 0; i < 60 && !spoken().some((line) => line.includes('Finished loading')); i++)
        await wait(250);
      await wait(750);
    }
    await reach(avatar);
    await checkpoint('launcher', avatar);
    const start = await snapshot('launcher');
    assert.ok(
      start.some(
        (item) =>
          item.role === 'button' && item.focused && item.name.includes('assistente do Nexus'),
      ),
    );
    const openPanel = '[data-nex-card-action="panel"]';
    await press('Enter');
    await page.locator('[data-nex-card]').waitFor();
    await checkpoint('card', '[data-nex-card-input]');
    const card = await snapshot('card');
    assert.ok(card.some((item) => item.role === 'textbox' && item.focused && item.name));
    await press('Escape');
    await checkpoint('card-restore', avatar);
    await press('Enter');
    await page.locator('[data-nex-card]').waitFor();
    await reach(openPanel);
    await press('Enter');
    await page.locator('[data-nex-panel]').waitFor();
    for (let i = 0; i < 15 && !(await focused('[data-nex-panel] *')); i++) await wait(100);
    if (!(await focused('[data-nex-panel] *')))
      note('open', 'Focus stayed outside the opened panel');
    await reach(selected);
    for (const [key, id] of [
      ['Home', 'now'],
      ['ArrowRight', 'chat'],
      ['End', 'tools'],
      ['ArrowLeft', 'chat'],
    ]) {
      await press(key);
      const state = key + '-' + id;
      await checkpoint(state, '[data-nex-tab="' + id + '"][aria-selected="true"]');
      const entries = await snapshot(state);
      const tabs = entries.filter((r) => r.role === 'tab');
      assert.equal(tabs.length, 3);
      assert.equal(tabs.filter((r) => r.selected).length, 1);
      const active = tabs.find((r) => r.selected);
      assert.ok(
        active.focused && entries.some((r) => r.role === 'tabpanel' && r.name === active.name),
      );
      const missing = await page.evaluate(() =>
        Array.from(document.querySelectorAll('[role="tab"][aria-controls]'))
          .filter((tab) => !document.getElementById(tab.getAttribute('aria-controls')))
          .map((tab) => tab.dataset.nexTab),
      );
      if (missing.length && !report.findings.some((item) => item.state === state))
        note(state, 'Missing aria-controls targets: ' + missing.join(', '));
    }
    await reach('[data-nex-receipts-toggle]');
    await press('Space');
    assert.ok((await snapshot('activity')).some((item) => item.focused && item.expanded));
    await press('Space');
    await reach('[data-nex-chat-persistence-toggle]');
    await press('Space');
    await page.locator('[data-nex-chat-mode="temporary"]').waitFor();
    const temporary = await snapshot('temporary');
    assert.ok(temporary.some((item) => item.focused && String(item.pressed) === 'false'));
    assert.ok(temporary.some((item) => item.role === 'status' && item.live === 'polite'));
    await reach(input);
    await checkpoint('input', input);
    await page.keyboard.type('teste');
    await press('Shift+Enter');
    assert.equal(await page.locator(input).inputValue(), 'teste\n');
    assert.equal(report.assistantPosts, 0);
    const chat = await snapshot('chat');
    assert.ok(chat.some((item) => item.role === 'log' && item.live === 'polite' && item.name));
    assert.ok(
      chat.some((item) => item.role === 'textbox' && item.focused && item.multiline && item.name),
    );
    if (!isolated)
      for (const [width, height] of [
        [320, 568],
        [390, 844],
        [768, 1024],
        [820, 900],
        [821, 900],
        [1024, 768],
        [1280, 800],
        [1440, 900],
      ]) {
        await page.setViewportSize({ width, height });
        await wait(125);
        await page.screenshot({ path: path.join(out, 'keyboard-' + width + '.png') });
        await checkpoint('input-' + width, input);
        const overflow = await page
          .locator('[data-nex-panel]')
          .evaluate((el) =>
            Math.max(
              el.scrollWidth - el.clientWidth,
              document.documentElement.scrollWidth - innerWidth,
            ),
          );
        report.screens.push({ width, height, overflow });
        if (overflow) note('input-' + width, 'Horizontal overflow');
      }
    if (!(await focused(input))) {
      note('pre-submit', 'Focus moved away during typing');
      await reach(input);
    }
    await press('Enter');
    await page.getByText(response, { exact: true }).waitFor();
    await wait(700);
    if (reader) {
      for (let i = 0; i < 20 && !spoken().some((item) => item.includes(response)); i++)
        await wait(250);
    }
    await checkpoint('reply', input);
    await snapshot('reply');
    assert.equal(report.assistantPosts, 1);
    await reach('[data-nex-panel-settings]', 'Shift+Tab');
    await press('Enter');
    await page.locator('[data-nex-settings]').waitFor();
    await checkpoint('settings', '[data-nex-settings-close]');
    const settings = await snapshot('settings');
    assert.ok(settings.some((item) => item.role === 'dialog' && item.name));
    assert.ok(settings.some((item) => item.role === 'switch' && item.name));
    await press('Escape');
    await checkpoint('settings-restore', '[data-nex-panel-settings]');
    await press('Escape');
    await checkpoint('panel-restore', avatar);
    await snapshot('closed');
    await press('Space');
    await page.locator('[data-nex-card]').waitFor();
    await reach(openPanel);
    await press('Space');
    await page.locator('[data-nex-panel]').waitFor();
    await checkpoint('reopen', selected);
    await snapshot('reopened');
    await press('Escape');
    await checkpoint('reopen-restore', avatar);
    await wait(750);
    assert.equal(report.pageErrors, 0);
    report.complete = true;
  } finally {
    if (reader) {
      report.reader.speech = [
        ...new Set(
          spoken().filter(
            (line) =>
              /Nex|Agora|Ferramentas|Conversa|^teste|Resposta de teste|mensagens|configurações|atividade/i.test(
                line,
              ) &&
              !/https?:|\\|\/|@|\d{4,}/.test(line) &&
              line.length < 200,
          ),
        ),
      ];
      if (
        !report.reader.speech.some((line) => line.includes('Resposta de teste de acessibilidade'))
      )
        note('orca', 'The reply was not detected in the speech trace');
    }
    report.status = !report.complete ? 'INCOMPLETE' : report.findings.length ? 'REVIEW' : 'PASS';
    if (report.status !== 'PASS') process.exitCode = 1;
    record('summary', report);
    console.log(JSON.stringify(report, null, 2));
    await browser?.close().catch(() => {});
    reader?.kill();
    wm?.kill();
    await terminateProcess(server);
  }
}
