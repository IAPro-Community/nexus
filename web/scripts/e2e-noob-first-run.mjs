#!/usr/bin/env node
// A first run as a new person sees it: empty computer, choose a folder, install
// the AI, sign in and land in a terminal with it. Nothing reaches the network or
// the real user: the home folder is temporary, PATH holds no AI tool and the
// vendor installer and login are stand-ins.
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { mkdirSync, mkdtempSync, rmSync, symlinkSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import AxeBuilder from '@axe-core/playwright';
import {
  launchFixtureBrowser,
  meaningfulFixtureRequestFailures,
  startFixtureServer,
  terminateProcess,
} from './e2e-fixture.mjs';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../..');
const runId = process.argv[2] || new Date().toISOString().replace(/[:.]/g, '-');
assert.match(runId, /^[a-z0-9][a-z0-9_-]*$/i);
const output = path.join(root, '.tempmediaStorage', 'iapro-design', runId);
const viewports = [
  [320, 568],
  [390, 844],
  [768, 1024],
  [1024, 768],
  [1280, 800],
  [1440, 900],
];

// The official installer is fetched with curl. This one only writes a tool that
// answers like Claude Code: version, sign-in and a prompt that stays open.
const FAKE_CURL = `#!/bin/sh
case "$*" in
  *claude.ai/install.sh*) ;;
  *) echo "no network in this test: $*" >&2; exit 7 ;;
esac
cat <<'INSTALLER'
mkdir -p "$HOME/.local/bin"
cat > "$HOME/.local/bin/claude" <<'TOOL'
#!/bin/sh
case "$*" in
  *--version*) echo "1.0.0 (Claude Code)" ;;
  *login*)
    mkdir -p "$HOME/.claude"
    echo '{"claudeAiOauth":{"accessToken":"fixture","refreshToken":"fixture","expiresAt":4102444800000}}' > "$HOME/.claude/.credentials.json"
    echo "Login concluido (teste)" ;;
  *) echo "Claude de teste pronto TERM=[$TERM]"; exec cat ;;
esac
TOOL
chmod +x "$HOME/.local/bin/claude"
echo "Instalado (teste)"
INSTALLER
`;

function isolateComputer() {
  // The test server is compiled with Go, which must survive the empty PATH and
  // home without downloading everything again.
  const go = JSON.parse(
    execFileSync('go', ['env', '-json', 'GOROOT', 'GOPATH', 'GOCACHE', 'GOMODCACHE'], {
      encoding: 'utf8',
    }),
  );
  const sandbox = mkdtempSync(path.join(tmpdir(), 'nexus-first-run-'));
  const home = path.join(sandbox, 'home');
  const tools = path.join(sandbox, 'bin');
  mkdirSync(home, { recursive: true });
  mkdirSync(tools, { recursive: true });
  writeFileSync(path.join(tools, 'curl'), FAKE_CURL, { mode: 0o755 });
  // Only node: the folder that holds it may also hold real AI tools.
  symlinkSync(process.execPath, path.join(tools, 'node'));
  symlinkSync(path.join(go.GOROOT, 'bin', 'go'), path.join(tools, 'go'));
  for (const name of Object.keys(process.env)) {
    if (/^(CLAUDE|ANTHROPIC|CODEX|OPENAI|OPENCODE|GEMINI|AI_|XDG_(CONFIG|DATA|STATE)_)/.test(name))
      delete process.env[name];
  }
  // Nexus started by the system service has no TERM; terminals still need one.
  delete process.env.TERM;
  Object.assign(process.env, {
    HOME: home,
    NEXUS_REAL_HOME: home,
    AI_REAL_HOME: home,
    SHELL: '/bin/bash',
    GOPATH: go.GOPATH,
    GOCACHE: go.GOCACHE,
    GOMODCACHE: go.GOMODCACHE,
    PATH: [tools, '/usr/bin', '/bin'].join(path.delimiter),
  });
  return sandbox;
}

assert.equal(process.platform, 'linux', 'the stand-in installer is a POSIX shell script');
// Playwright keeps its browsers under the real home.
process.env.PLAYWRIGHT_BROWSERS_PATH ||= path.join(process.env.HOME, '.cache', 'ms-playwright');
rmSync(output, { recursive: true, force: true });
mkdirSync(output, { recursive: true });
const sandbox = isolateComputer();
const { server, bootstrapUrl, isolatedDataDir, isolatedProjectPath } = await startFixtureServer();
let browser;
try {
  const session = await launchFixtureBrowser(bootstrapUrl, {
    blockServiceWorkers: true,
    clearStorage: false,
    showWelcome: true,
  });
  browser = session.browser;
  const { page, collectors } = session;
  await page.emulateMedia({ reducedMotion: 'reduce' });
  const captures = [];
  const dialog = page.getByRole('dialog');

  // Each step of the guide, at every size: nothing cut off, nothing serious.
  const checkStep = async (step) => {
    for (const [width, height] of viewports) {
      await page.setViewportSize({ width, height });
      await page.evaluate(async () => {
        await document.fonts.ready;
        await new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve)));
      });
      const file = `${step}-${width}x${height}.png`;
      await page.screenshot({ path: path.join(output, file), animations: 'disabled' });
      const layout = await page.evaluate(() => {
        const box = document.querySelector('[role="dialog"]')?.getBoundingClientRect();
        return {
          documentWidth: document.documentElement.scrollWidth,
          dialog: box && [box.x, box.width],
        };
      });
      assert.ok(layout.documentWidth <= width, `${step}: horizontal overflow at ${width}px`);
      assert.ok(
        layout.dialog && layout.dialog[0] >= 0 && layout.dialog[0] + layout.dialog[1] <= width + 1,
        `${step}: the guide is cut at ${width}px: ${JSON.stringify(layout.dialog)}`,
      );
      const serious = (
        await new AxeBuilder({ page }).include('[role="dialog"]').analyze()
      ).violations
        .filter((violation) => ['critical', 'serious'].includes(violation.impact))
        .map(({ id, nodes }) => ({ id, targets: nodes.map((node) => node.target) }));
      assert.equal(serious.length, 0, `${step} at ${width}px: ${JSON.stringify(serious)}`);
      captures.push(file);
    }
    await page.setViewportSize({ width: 1280, height: 800 });
    console.log('step ok:', step);
  };
  // The keyboard alone presses every button of the guide.
  const press = async (name) => {
    // With several AIs listed, the first is Claude.
    const button = dialog.getByRole('button', { name, exact: true }).first();
    await button.waitFor({ state: 'visible' });
    await button.focus();
    await page.keyboard.press('Enter');
  };

  await page.setViewportSize({ width: 1280, height: 800 });
  await page.goto(bootstrapUrl, { waitUntil: 'domcontentloaded' });
  await dialog.getByRole('heading', { name: 'Escolha a pasta' }).waitFor();
  await checkStep('1-folder');

  await press('Procurar pasta');
  const picker = page.getByRole('dialog').filter({ hasText: 'Pasta atual' });
  const address = picker.getByPlaceholder('Digite um caminho e pressione Enter…');
  // Typing before the first folder arrives would be overwritten by it.
  await picker.locator('code').first().waitFor();
  await address.fill(isolatedProjectPath);
  await address.press('Enter');
  // The footer names the folder being chosen once it has been read.
  await picker.locator('code', { hasText: isolatedProjectPath }).waitFor();
  await picker.getByRole('button', { name: 'Selecionar Esta Pasta' }).click();

  await dialog.getByRole('heading', { name: 'Escolha a IA' }).waitFor({ timeout: 30000 });
  await dialog.getByText('Não instalada').first().waitFor();
  await checkStep('2-ai-missing');
  await press('Instalar');
  await dialog.getByText('https://claude.ai/install.sh').first().waitFor();
  await checkStep('2-ai-confirm');
  await press('Instalar agora');

  // The installer runs in a visible terminal and the guide returns by itself.
  await dialog.getByText('Falta entrar').waitFor({ timeout: 60000 });
  await checkStep('2-ai-installed');
  await press('Entrar');
  await dialog.getByRole('heading', { name: 'Tudo pronto' }).waitFor({ timeout: 60000 });
  await checkStep('3-ready');
  await press('Abrir Claude Code no terminal');

  await dialog.waitFor({ state: 'hidden' });
  await page.getByText('Claude de teste pronto').first().waitFor({ timeout: 60000 });
  await page.getByText('TERM=[xterm-256color]').first().waitFor({ timeout: 10000 });
  await page.screenshot({ path: path.join(output, '4-terminal-1280x800.png') });
  console.log('step ok: terminal with the AI open');

  const runtime = {
    pageErrors: collectors.pageErrors.length,
    // The native Wails shell injects this optional bridge; web fixtures do not.
    consoleErrors: collectors.consoleErrors.filter(
      (message) => !message.includes('/wails/custom.js'),
    ),
    requestFailures: meaningfulFixtureRequestFailures(collectors.requestFailures),
  };
  assert.equal(runtime.pageErrors, 0, collectors.pageErrors.map(String).join('\n'));
  assert.equal(runtime.consoleErrors.length, 0, JSON.stringify(runtime.consoleErrors));
  assert.equal(runtime.requestFailures.length, 0, JSON.stringify(runtime.requestFailures));
  const sourceSha = execFileSync('git', ['rev-parse', 'HEAD'], { cwd: root, encoding: 'utf8' });
  writeFileSync(
    path.join(output, 'report.json'),
    JSON.stringify({ sourceSha: sourceSha.trim(), runtime, captures }, null, 2) + '\n',
  );
  console.log(output, JSON.stringify(runtime));
} catch (error) {
  const page = browser?.contexts()[0]?.pages()[0];
  await page?.screenshot({ path: path.join(output, 'failure.png') }).catch(() => {});
  throw error;
} finally {
  await browser?.close().catch(() => {});
  await terminateProcess(server);
  rmSync(isolatedDataDir, { recursive: true, force: true });
  rmSync(sandbox, { recursive: true, force: true });
}
