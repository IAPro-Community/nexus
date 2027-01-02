#!/usr/bin/env node
// Typing `claude` in a project terminal: Nexus shows it, tells when it asks
// something and, only after a confirmation, continues the same conversation
// with a Nexus account. The agent is simulated; the shell, the terminal and the
// `nexus claude:<account>` command that is typed are real.
import assert from 'node:assert/strict';
import {
  existsSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  symlinkSync,
  writeFileSync,
} from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { nexusBinaryPath } from './e2e-platform.mjs';

if (process.platform !== 'linux') {
  console.log('SKIP: recognizing a typed agent needs /proc');
  process.exit(0);
}
const scratch = mkdtempSync(path.join(tmpdir(), 'nx-typed-'));
const home = path.join(scratch, 'home');
const bin = path.join(scratch, 'bin');
const calls = path.join(scratch, 'calls.jsonl');
const shots = process.env.NEXUS_E2E_SHOTS || '';
mkdirSync(path.join(home, '.claude'), { recursive: true });
mkdirSync(bin);
const CONVERSATION = '0199aaaa-1111-7222-8333-444455556666';
writeFileSync(
  path.join(bin, 'claude'),
  `#!${process.execPath}
const fs = require('fs'), path = require('path');
const args = process.argv.slice(2);
if (args.includes('--version')) { console.log('9.9.9 (Claude Code)'); process.exit(0); }
const dir = process.env.CLAUDE_CONFIG_DIR || path.join(process.env.HOME, '.claude');
const resumed = args[args.indexOf('--resume') + 1];
const id = args.includes('--resume') ? resumed : '${CONVERSATION}';
const talk = path.join(dir, 'projects', 'loja', id + '.jsonl');
fs.appendFileSync(${JSON.stringify(calls)}, JSON.stringify({ args, known: fs.existsSync(talk), account: /profiles/.test(dir) }) + '\\n');
fs.mkdirSync(path.dirname(talk), { recursive: true });
fs.appendFileSync(talk, JSON.stringify({ type: 'user', sessionId: id, message: { role: 'user', content: 'oi' } }) + '\\n');
fs.mkdirSync(path.join(dir, 'sessions'), { recursive: true });
const start = fs.readFileSync('/proc/self/stat', 'utf8').replace(/^.*\\) /s, '').split(' ')[19];
const say = (state) => process.stdout.write('\\x1b]7501;' + state + ':app=claude-code\\x1b\\\\');
const record = (status) => fs.writeFileSync(path.join(dir, 'sessions', process.pid + '.json'), JSON.stringify({ sessionId: id, procStart: start, status }));
record('idle');
console.log('Agente de teste pronto' + (args.includes('--resume') ? ', conversa retomada' : ''));
process.stdin.on('data', (data) => {
  const word = String(data).trim();
  if (word === 'pergunta') { record('waiting'); say('state=blocked:kind=permission:msg=' + Buffer.from('Posso apagar o arquivo?').toString('base64')); }
  if (word === 'trabalha') { record('busy'); say('state=working'); }
  if (word === 'pronto') { record('idle'); say('state=idle'); }
  if (word === 'sair') process.exit(0);
});
process.on('SIGTERM', () => process.exit(0));
`,
  { mode: 0o755 },
);
const shell = path.join(scratch, 'shell');
writeFileSync(
  shell,
  `#!/bin/sh\nunset CLAUDE_CONFIG_DIR CODEX_HOME\nexport HOME='${home}' PS1='$ '\nexec /bin/bash --noprofile --norc -i\n`,
  { mode: 0o755 },
);
delete process.env.CLAUDE_CONFIG_DIR;
Object.assign(process.env, {
  SHELL: shell,
  NEXUS_REAL_HOME: home,
  // Projects are only accepted inside the person's folder.
  NEXUS_E2E_PROJECT_PATH: path.join(home, 'loja'),
  NEXUS_E2E_DATA_DIR: path.join(scratch, 'data'),
  PATH: `${bin}${path.delimiter}${process.env.PATH}`,
});

const fx = await import('./e2e-fixture.mjs');
const { server, bootstrapUrl, isolatedProjectPath } = await fx.startFixtureServer();
// The command typed in the terminal finds this very build.
symlinkSync(nexusBinaryPath(path.resolve(import.meta.dirname, '../..')), path.join(bin, 'nexus'));
let browser;
try {
  const session = await fx.launchFixtureBrowser(bootstrapUrl, { clearStorage: false });
  browser = session.browser;
  const { context, page, collectors } = session;
  const { project, apiOrigin } = await fx.seedFixtureProject(
    context,
    bootstrapUrl,
    isolatedProjectPath,
  );
  const account = path.join(scratch, 'data/profiles/claude/trabalho');
  mkdirSync(path.join(account, 'home/.claude'), { recursive: true });
  writeFileSync(
    path.join(account, 'profile.json'),
    JSON.stringify({ provider: 'claude', name: 'trabalho', created_at: '2027-01-01T00:00:00Z' }),
  );
  writeFileSync(
    path.join(account, 'home/.claude/.credentials.json'),
    JSON.stringify({
      claudeAiOauth: { accessToken: 'fixture', refreshToken: 'fixture', expiresAt: 4102444800000 },
    }),
  );
  const shot = async (name) => {
    if (!shots) return;
    mkdirSync(shots, { recursive: true });
    await page.waitForTimeout(400);
    await page.screenshot({ path: path.join(shots, `${name}.png`) });
  };

  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto(`${apiOrigin}/p/${project.id}/terminals`, { waitUntil: 'domcontentloaded' });
  await page.evaluate(() => localStorage.setItem('nexus_lang', 'pt-BR'));
  await page.getByRole('button', { name: /^(Novo terminal|New terminal)$/ }).click();
  await page.locator('.xterm').first().waitFor({ timeout: 30000 });
  const type = async (text) => {
    await page.locator('[data-terminal-role="CONTROL"]').first().waitFor({ timeout: 20000 });
    await page.locator('.xterm-screen').first().click();
    await page.keyboard.type(text);
    await page.keyboard.press('Enter');
  };
  const badge = page.locator('[data-typed-agent]');
  const state = page.locator('[data-terminal-state]');
  const screen = async () => (await page.locator('.xterm-rows').first().textContent()) ?? '';
  const until = async (label, check) => {
    const deadline = Date.now() + 20000;
    while (!(await check())) {
      if (Date.now() > deadline) throw new Error(`never happened: ${label}\n${await screen()}`);
      await page.waitForTimeout(100);
    }
  };

  assert.equal(await badge.count(), 0, 'a plain terminal names no agent');
  await type("claude --model 'opus[1m]' --add-dir /tmp");
  await until('agent shown', async () => (await badge.count()) > 0);
  assert.match((await badge.first().textContent()) ?? '', /Claude/);
  assert.equal(await state.count(), 0, 'no state is invented');
  await shot('agent');

  await type('pergunta');
  await page.locator('[data-terminal-state="needs_user"]').first().waitFor({ timeout: 20000 });
  // The notice says who asks, not the kind of terminal.
  await page
    .getByText(/^Claude · /)
    .first()
    .waitFor({ timeout: 20000 });
  await shot('question');
  const use = badge.first().getByRole('button');
  await use.click();
  const dialog = page.getByRole('dialog');
  const confirm = dialog.locator('button[data-tone="brand"]');
  await dialog.getByRole('status').first().waitFor({ timeout: 20000 });
  assert.equal(await confirm.count(), 0, 'an agent that waits for an answer is not closed');
  await shot('blocked');
  await page.keyboard.press('Escape');

  await page.goto(`${apiOrigin}/p/${project.id}/sessions`, { waitUntil: 'domcontentloaded' });
  const row = page.getByRole('listitem').filter({ hasText: 'login deste computador' });
  for (const [name, width, height] of [
    ['phone', 390, 844],
    ['tablet', 768, 1024],
    ['desktop', 1440, 900],
  ]) {
    await page.setViewportSize({ width, height });
    await row.getByRole('button', { name: /Usar conta do Nexus/ }).waitFor({ timeout: 20000 });
    await row.scrollIntoViewIfNeeded();
    await shot(`sessions-${name}`);
  }
  await page.goto(`${apiOrigin}/p/${project.id}/terminals`, { waitUntil: 'domcontentloaded' });
  await badge.first().waitFor({ timeout: 20000 });
  for (const mode of ['Abas', 'Mosaico']) {
    await page
      .getByRole('button', { name: mode, exact: true })
      .or(page.getByRole('radio', { name: mode, exact: true }))
      .first()
      .click();
    await shot(`mode-${mode.toLowerCase()}`);
  }
  await type('pronto');
  await until(
    'agent idle',
    async () => (await page.locator('[data-terminal-state="idle"]').count()) > 0,
  );
  await use.focus();
  await page.keyboard.press('Enter');
  await confirm.waitFor({ timeout: 20000 });
  const typed = (await dialog.locator('code').textContent()) ?? '';
  assert.equal(typed, `nexus claude:trabalho --resume ${CONVERSATION} --model 'opus[1m]'`);
  assert.match((await dialog.textContent()) ?? '', /--add-dir/);
  for (const [name, width, height] of [
    ['desktop', 1440, 900],
    ['tablet', 768, 1024],
    ['phone', 390, 844],
    ['narrow', 320, 640],
  ]) {
    await page.setViewportSize({ width, height });
    await page.waitForTimeout(300);
    const box = await dialog.boundingBox();
    assert.ok(box && box.x >= 0 && box.x + box.width <= width + 1, `dialog fits at ${width}`);
    await shot(`dialog-${name}`);
  }
  await page.setViewportSize({ width: 1440, height: 900 });
  assert.equal(
    readFileSync(calls, 'utf8').trim().split('\n').length,
    1,
    'nothing ran before confirming',
  );
  await confirm.click();
  await dialog.getByText(`claude --resume ${CONVERSATION}`).waitFor({ timeout: 30000 });
  await shot('sent');
  await page.keyboard.press('Escape');
  await until('conversation continued', async () => /conversa retomada/.test(await screen()));
  const ran = readFileSync(calls, 'utf8').trim().split('\n').map(JSON.parse);
  assert.equal(ran.length, 2);
  assert.ok(ran[1].known, 'the account reads the same conversation');
  assert.ok(ran[1].account, 'the account folder is used');
  assert.equal(ran[1].args[ran[1].args.indexOf('--resume') + 1], CONVERSATION);
  assert.ok(ran[1].args.includes('opus[1m]'), 'the model followed');
  await until('terminal is plain again', async () => (await badge.count()) === 0);
  await shot('after');
  // Side by side, the name of each terminal still fits; the menu has the offer.
  const ready = page.locator('[data-terminal-role="CONTROL"]');
  for (let extra = 0; extra < 3; extra += 1) {
    await page.getByRole('button', { name: 'Novo terminal', exact: true }).first().click();
    await until('another terminal ready', async () => (await ready.count()) === extra + 2);
  }
  // The page order of the panes varies: never type into the first terminal, where the
  // continued conversation is still reading.
  const fresh = page.locator('.xterm:visible').filter({ hasNotText: 'conversa retomada' }).last();
  await until('prompt shown', async () => /\$/.test((await fresh.textContent()) ?? ''));
  await fresh.locator('.xterm-screen').click();
  await page.keyboard.type('claude');
  await page.keyboard.press('Enter');
  await badge.first().waitFor({ timeout: 20000 });
  for (const width of [1440, 900]) {
    await page.setViewportSize({ width, height: 800 });
    await shot(`narrow-${width}`);
  }
  const header = page.locator('[data-terminal-header]').filter({ has: badge });
  await header.getByRole('button', { name: /^Mais ações/ }).click();
  await page.getByRole('menuitem', { name: 'Usar conta do Nexus' }).waitFor();
  await shot('menu');
  fx.assertNoUnexpectedErrors?.(collectors);
  console.log(JSON.stringify({ status: 'PASS', command: typed }));
} finally {
  await browser?.close();
  await fx.terminateProcess(server);
  if (!process.env.NEXUS_E2E_KEEP && existsSync(scratch))
    rmSync(scratch, { recursive: true, force: true });
}
