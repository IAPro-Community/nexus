#!/usr/bin/env node
// Bringing folders and conversations of Herdr and Orca: what is there is shown,
// a conversation that is open elsewhere is refused, and the chosen ones continue
// in terminals of Nexus with the chosen account, without any message. The data
// of both tools and the agent are invented; the shell, the terminals and the
// `nexus claude:<account>` commands are real.
import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { createHash } from 'node:crypto';
import {
  existsSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  readdirSync,
  rmSync,
  statSync,
  symlinkSync,
  writeFileSync,
} from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { DatabaseSync } from 'node:sqlite';
import { nexusBinaryPath } from './e2e-platform.mjs';

if (process.platform !== 'linux') {
  console.log('SKIP: telling which conversations are open needs /proc');
  process.exit(0);
}
const scratch = mkdtempSync(path.join(tmpdir(), 'nx-import-'));
const home = path.join(scratch, 'home');
const bin = path.join(scratch, 'bin');
const calls = path.join(scratch, 'calls.jsonl');
const shots = process.env.NEXUS_E2E_SHOTS || '';
mkdirSync(path.join(home, '.claude', 'sessions'), { recursive: true });
mkdirSync(bin);
writeFileSync(calls, '');
// It records how it was called and anything that is written to it.
writeFileSync(
  path.join(bin, 'claude'),
  `#!${process.execPath}
const fs = require('fs'), path = require('path');
const args = process.argv.slice(2);
if (args.includes('--version')) { console.log('9.9.9 (Claude Code)'); process.exit(0); }
const note = (entry) => fs.appendFileSync(${JSON.stringify(calls)}, JSON.stringify(entry) + '\\n');
const dir = process.env.CLAUDE_CONFIG_DIR || path.join(process.env.HOME, '.claude');
const id = args[args.indexOf('--resume') + 1];
note({ args, id, cwd: process.cwd(), account: (/profiles\\/claude\\/([^/]+)/.exec(dir) || [])[1] || '' });
fs.mkdirSync(path.join(dir, 'sessions'), { recursive: true });
const start = fs.readFileSync('/proc/self/stat', 'utf8').replace(/^.*\\) /s, '').split(' ')[19];
fs.writeFileSync(path.join(dir, 'sessions', process.pid + '.json'), JSON.stringify({ pid: process.pid, sessionId: id, procStart: start, status: 'idle' }));
console.log('Conversa retomada ' + id);
process.stdin.on('data', (data) => {
  // A terminal answers questions about itself with escape codes: not a message.
  const typed = String(data).replace(/\\x1b(\\[[0-9;?>]*[a-zA-Z]|\\][^\\x07\\x1b]*(\\x07|\\x1b\\\\))/g, '').trim();
  if (typed) note({ typed });
});
setInterval(() => undefined, 60000);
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

const folder = (name) => {
  const at = path.join(home, name);
  mkdirSync(at, { recursive: true });
  return at;
};
const loja = folder('loja');
const api = folder('servicos/api-de-pagamentos-com-um-nome-bem-comprido');
const site = folder('site');
for (const repo of [loja, api, site]) mkdirSync(path.join(repo, '.git'), { recursive: true });

const talk = (at, number, title) => {
  const id = `0199bbbb-1111-7222-8333-${String(number).padStart(12, '0')}`;
  const store = path.join(home, '.claude', 'projects', at.replace(/[^a-zA-Z0-9]/g, '-'));
  mkdirSync(store, { recursive: true });
  const line = (role, content) =>
    JSON.stringify({
      type: role,
      sessionId: id,
      cwd: at,
      timestamp: '2027-01-01T10:00:00Z',
      message: { role, content },
    });
  writeFileSync(
    path.join(store, `${id}.jsonl`),
    `${line('user', title)}\n${line('assistant', 'Certo.')}\n`,
  );
  return id;
};
const FIRST = 'Corrigir o cálculo do frete';
const SECOND = 'Revisar a tela de pagamento em celulares pequenos e anotar o que ficou faltando';
const BUSY = 'Migrar os pedidos antigos';
const first = talk(loja, 1, FIRST);
const busy = talk(loja, 2, BUSY);
const second = talk(api, 3, SECOND);
for (let at = 10; at < 22; at += 1) talk(site, at, `Ajuste ${at} da página inicial`);

const herdr = path.join(home, '.local/state/herdr-core/default');
mkdirSync(herdr, { recursive: true });
writeFileSync(
  path.join(herdr, 'docs.json'),
  JSON.stringify({
    'herdr-app': {
      version: 526,
      value: {
        spaces: [
          { id: 'a', name: 'Loja', folder: loja, tabs: [] },
          { id: 'b', name: 'API', folder: api, tabs: [] },
          { id: 'c', name: 'Apagada', folder: path.join(home, 'apagada'), tabs: [] },
        ],
      },
    },
  }),
);
const orca = path.join(home, '.config/orca/profiles/local-default');
mkdirSync(orca, { recursive: true });
const db = new DatabaseSync(path.join(orca, 'profile-state.db'));
db.exec('CREATE TABLE profile_state_documents (domain TEXT, payload TEXT, domain_version INTEGER)');
db.prepare('INSERT INTO profile_state_documents VALUES (?,?,1)').run(
  'repos',
  JSON.stringify([
    { path: site, displayName: 'Site', kind: 'git' },
    { path: '/srv/longe', displayName: 'Servidor', connectionId: 'ssh-1' },
  ]),
);
db.close();
/** Names, contents and dates of everything both tools keep. */
const fingerprint = () => {
  const hash = createHash('sha256');
  for (const root of [
    path.join(home, '.local/state/herdr-core'),
    path.join(home, '.config/orca'),
  ]) {
    for (const entry of readdirSync(root, { recursive: true }).sort()) {
      const file = path.join(root, entry);
      const info = statSync(file);
      hash.update(`${file} ${info.mtimeMs}`);
      if (info.isFile()) hash.update(readFileSync(file));
    }
  }
  return hash.digest('hex');
};
const before = fingerprint();

delete process.env.CLAUDE_CONFIG_DIR;
Object.assign(process.env, {
  SHELL: shell,
  NEXUS_REAL_HOME: home,
  NEXUS_E2E_PROJECT_PATH: folder('inicial'),
  NEXUS_E2E_DATA_DIR: path.join(scratch, 'data'),
  PATH: `${bin}${path.delimiter}${process.env.PATH}`,
});

// The same conversation open in a terminal of another tool.
const elsewhere = spawn(path.join(bin, 'claude'), ['--resume', busy], {
  cwd: loja,
  env: { ...process.env, HOME: home },
  stdio: ['pipe', 'ignore', 'ignore'],
});

const fx = await import('./e2e-fixture.mjs');
const { server, bootstrapUrl, isolatedProjectPath } = await fx.startFixtureServer();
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
  for (const name of ['casa', 'trabalho']) {
    const account = path.join(scratch, 'data/profiles/claude', name);
    mkdirSync(path.join(account, 'home/.claude'), { recursive: true });
    writeFileSync(
      path.join(account, 'profile.json'),
      JSON.stringify({ provider: 'claude', name, created_at: '2027-01-01T00:00:00Z' }),
    );
    writeFileSync(
      path.join(account, 'home/.claude/.credentials.json'),
      JSON.stringify({
        claudeAiOauth: {
          accessToken: 'fixture',
          refreshToken: 'fixture',
          expiresAt: 4102444800000,
        },
      }),
    );
  }

  const dialog = page.getByRole('dialog');
  const sizes = [
    ['1440', 1440, 900],
    ['1024', 1024, 768],
    ['768', 768, 1024],
    ['390', 390, 844],
    ['320', 320, 640],
  ];
  /** The window fits every size. Pictures are for a person to look at. */
  const look = async (name) => {
    for (const [label, width, height] of sizes) {
      await page.setViewportSize({ width, height });
      await page.waitForTimeout(shots ? 350 : 100);
      const fits = await dialog.evaluate((item) => {
        const box = item.getBoundingClientRect();
        // Everything of a folder stays inside its card, and the rest in the window.
        const out = [...item.querySelectorAll('*')].find(
          (child) =>
            child.getBoundingClientRect().width > 1 &&
            child.getBoundingClientRect().right >
              (child.parentElement.closest('li') ?? item).getBoundingClientRect().right + 1,
        );
        return { left: box.left, right: box.right, out: out?.outerHTML.slice(0, 120) ?? '' };
      });
      assert.ok(fits.left >= 0 && fits.right <= width + 1, `${name} fits at ${label}`);
      assert.equal(fits.out, '', `nothing of ${name} is cut at ${label}`);
      if (!shots) continue;
      mkdirSync(shots, { recursive: true });
      await page.screenshot({ path: path.join(shots, `${name}-${label}.png`) });
    }
    await page.setViewportSize({ width: 1440, height: 900 });
  };
  const projects = async () => {
    await page.goto(`${apiOrigin}/p/${project.id}/projects`, { waitUntil: 'domcontentloaded' });
    await page
      .getByRole('button', { name: 'Trazer do Herdr ou Orca…' })
      .waitFor({ timeout: 30000 });
  };
  const open = () => page.getByRole('button', { name: 'Trazer do Herdr ou Orca…' }).click();
  const box = (name) => dialog.getByRole('checkbox', { name });

  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto(`${apiOrigin}/p/${project.id}/projects`, { waitUntil: 'domcontentloaded' });
  await page.evaluate(() => localStorage.setItem('iapro:nexus:language:v1', 'pt-BR'));
  await projects();
  if (shots) {
    mkdirSync(shots, { recursive: true });
    await page.screenshot({ path: path.join(shots, 'button.png') });
  }

  await page.getByRole('button', { name: 'Adicionar projeto' }).click();
  await dialog.getByRole('button', { name: 'Trazer do Herdr ou Orca…' }).waitFor();
  await look('add');
  await page.keyboard.press('Escape');
  await dialog.waitFor({ state: 'detached' });

  // While conversations are being read, folders are already there.
  let release;
  const held = new Promise((resolve) => (release = resolve));
  await page.route('**/api/v1/tool-import/conversations**', async (route) => {
    await held;
    await route.continue();
  });
  await open();
  await dialog.getByText('Lendo conversas…').first().waitFor({ timeout: 20000 });
  await look('reading');
  release();
  await box(FIRST).waitFor({ timeout: 30000 });
  await page.unroute('**/api/v1/tool-import/conversations**');

  assert.equal(await box(FIRST).isChecked(), false, 'no conversation comes marked');
  assert.equal(await box(BUSY).isDisabled(), true, 'an open conversation cannot be brought');
  await dialog.getByText('Aberta em outro lugar: feche lá primeiro.').waitFor();
  assert.equal(await box('Apagada').isDisabled(), true, 'a missing folder cannot be brought');
  await box(FIRST).check();
  await box(SECOND).check();
  await dialog.getByLabel(`Conta para continuar ${SECOND}`).selectOption('trabalho');
  await dialog.getByLabel(`Conta para continuar ${FIRST}`).selectOption('casa');
  await look('preview');

  // The other tool keeps what was chosen in the first one.
  await dialog.getByText('Orca', { exact: true }).click();
  await dialog.getByText('Esta pasta fica em outra máquina.').waitFor();
  await dialog.getByRole('button', { name: 'Ver mais 2 conversas' }).click();
  await look('orca');
  await dialog.getByRole('checkbox', { name: 'Site' }).uncheck();
  assert.equal(readFileSync(calls, 'utf8').trim().split('\n').length, 1, 'nothing ran yet');

  await dialog.getByText('2 pastas · 2 conversas').waitFor();
  const bring = dialog.getByRole('button', { name: 'Trazer selecionados' });
  await bring.focus();
  await page.keyboard.press('Enter');
  await dialog.getByRole('heading', { name: 'Resultado' }).waitFor({ timeout: 60000 });
  assert.equal(await dialog.getByText('Conversa aberta em um terminal').count(), 2);
  // Every project is listed now, not only the one that is opened next.
  const listedProjects = page.locator('[data-tour="projects-list"]');
  for (const name of [loja, api]) {
    await listedProjects.getByText(name, { exact: true }).waitFor({ timeout: 5000 });
  }
  await look('result');

  const ran = () => readFileSync(calls, 'utf8').trim().split('\n').map(JSON.parse);
  const deadline = Date.now() + 30000;
  while (ran().length < 3) {
    assert.ok(Date.now() < deadline, `agents never started: ${JSON.stringify(ran())}`);
    await page.waitForTimeout(100);
  }
  const started = new Map(ran().map((entry) => [entry.id, entry]));
  assert.equal(started.get(first).account, 'casa');
  assert.equal(started.get(first).cwd, loja);
  assert.equal(started.get(second).account, 'trabalho');
  assert.equal(started.get(second).cwd, api);

  await dialog.getByRole('button', { name: 'Abrir Loja' }).click();
  await dialog.waitFor({ state: 'detached' });
  await page.waitForURL((url) => !url.pathname.includes(project.id), { timeout: 20000 });
  const opened = /\/p\/([^/]+)/.exec(new URL(page.url()).pathname)?.[1];
  await page.goto(`${apiOrigin}/p/${opened}/terminals`, { waitUntil: 'domcontentloaded' });
  // A terminal started without a window is listed by the name of its conversation.
  const listed = page.getByRole('button', { name: new RegExp(FIRST) });
  await listed.waitFor({ timeout: 30000 });
  if (shots) await page.screenshot({ path: path.join(shots, 'listed.png') });
  await listed.click();
  const screen = page.locator('.xterm-rows').first();
  await screen.getByText('Conversa retomada').waitFor({ timeout: 30000 });
  if (shots) {
    await page.waitForTimeout(800);
    await page.screenshot({ path: path.join(shots, 'terminals.png') });
  }
  await page.reload({ waitUntil: 'domcontentloaded' });
  await page.waitForTimeout(2000);

  // What was brought is known now, and its conversations are open.
  await projects();
  await open();
  await box(BUSY).waitFor({ timeout: 30000 });
  assert.equal(await dialog.getByText('Já está no Nexus').count(), 2);
  assert.equal(await box(FIRST).isDisabled(), true, 'it is open in Nexus now');
  assert.equal(await box(SECOND).isDisabled(), true);
  await look('again');
  await page.keyboard.press('Escape');

  await context.addInitScript(() =>
    localStorage.setItem(
      'iapro:nexus:theme:v1',
      JSON.stringify({ preset: 'nexus-dark', scheme: 'dark' }),
    ),
  );
  const surface = () =>
    page.evaluate(() => getComputedStyle(document.body).getPropertyValue('--nx-surface').trim());
  const clear = await surface();
  await projects();
  await page.waitForTimeout(500);
  assert.notEqual(await surface(), clear, 'the dark theme is on');
  await open();
  await box(BUSY).waitFor({ timeout: 30000 });
  await look('dark');
  await page.keyboard.press('Escape');

  // A version that cannot be read is said, and never brings half of it.
  await page.route('**/api/v1/tool-import', (route) =>
    route.fulfill({
      json: {
        conversations: true,
        tools: [
          { id: 'herdr', status: 'unsupported', folders: null },
          { id: 'orca', status: 'ready', folders: null },
        ],
      },
    }),
  );
  await projects();
  await open();
  await dialog.getByText('Não consegui ler esta versão do Herdr. Nada foi trazido.').waitFor();
  await look('unsupported');
  await dialog.getByText('Orca', { exact: true }).click();
  await dialog.getByText('O Orca não tem nenhuma pasta.').waitFor();
  await look('empty');

  assert.equal(ran().length, 3, 'nothing ran again and nothing was written to the agents');
  assert.equal(fingerprint(), before, 'Herdr and Orca did not change');
  assert.deepEqual(collectors.pageErrors, []);
  console.log(JSON.stringify({ status: 'PASS', brought: 2, refused: 1 }));
} finally {
  elsewhere.kill('SIGKILL');
  await browser?.close();
  await fx.terminateProcess(server);
  if (!process.env.NEXUS_E2E_KEEP && existsSync(scratch))
    rmSync(scratch, { recursive: true, force: true });
}
