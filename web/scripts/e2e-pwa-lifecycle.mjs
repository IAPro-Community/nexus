#!/usr/bin/env node
// Lifecycle of the installed app with a real service worker: install, offline,
// update, rollback, two tabs and a failed install. A static server stands for
// the computer so whole releases can be swapped under the same address.
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { createServer } from 'node:http';
import { appendFile, cp, mkdir, mkdtemp, readFile, rm, stat, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { chromium } from 'playwright';
import { playwrightExecutablePath } from './e2e-fixture.mjs';
import { stampServiceWorker } from './service-worker-build-id.mjs';

const webDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const template = path.join(webDir, 'public/sw.js');
const TYPES = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.png': 'image/png',
  '.webmanifest': 'application/manifest+json',
};

/** One release: a copy of the build whose CSS and JS announce their version. */
async function release(root, name, { js = 'base', css }) {
  const dir = path.join(root, name);
  await mkdir(dir, { recursive: true });
  await cp(path.join(webDir, 'dist'), dir, { recursive: true });
  if (css) await appendFile(path.join(dir, 'bundle.css'), `\n:root{--nx-e2e-version:${css}}`);
  await appendFile(path.join(dir, 'bundle.js'), `\n;globalThis.__nxVersion=${JSON.stringify(js)};`);
  // A lazy chunk named after the JS, like any hashed chunk: a CSS-only release
  // must not get a different set of scripts, or it would prove nothing.
  await writeFile(path.join(dir, `chunks/only-${js}.js`), `export default ${JSON.stringify(js)};`);
  await stampServiceWorker(dir, template);
  return dir;
}

function computer() {
  const state = { dir: '', mode: 'up', missing: '' };
  const server = createServer(async (request, response) => {
    const url = new URL(request.url, 'http://fixture');
    if (state.mode === 'down') return request.socket.destroy();
    if (state.mode === 'gateway') {
      response.writeHead(530, { 'Content-Type': 'text/html' });
      return response.end('<h1>tunnel error</h1>');
    }
    if (url.pathname.startsWith('/api/')) {
      const known = url.pathname === '/api/v1/session';
      response.writeHead(known ? 200 : 401, { 'Content-Type': 'application/json' });
      return response.end(JSON.stringify(known ? { authenticated: false } : {}));
    }
    let file = path.join(state.dir, path.normalize(url.pathname));
    const found = await stat(file).then(
      (entry) => entry.isFile(),
      () => false,
    );
    if (state.missing && url.pathname.includes(state.missing)) {
      response.writeHead(404);
      return response.end();
    }
    if (!found) {
      if (path.extname(url.pathname)) {
        response.writeHead(404);
        return response.end();
      }
      file = path.join(state.dir, 'index.html');
    }
    response.writeHead(200, {
      'Content-Type': TYPES[path.extname(file)] || 'application/octet-stream',
      'Cache-Control': url.pathname.startsWith('/chunks/')
        ? 'public, max-age=31536000, immutable'
        : 'no-cache, no-store, must-revalidate',
    });
    response.end(await readFile(file));
  });
  return { server, state };
}

const running = (page) =>
  page.evaluate(() => ({
    js: globalThis.__nxVersion || '',
    css: getComputedStyle(document.documentElement).getPropertyValue('--nx-e2e-version').trim(),
    text: document.getElementById('root')?.innerText.trim() || '',
  }));

async function open(page, origin, label) {
  await page.goto(`${origin}/`, { waitUntil: 'load' });
  await page
    .waitForFunction(() => document.querySelector('#root h2'), null, { timeout: 10000 })
    .catch(() => {
      throw new Error(`${label}: the app did not render`);
    });
  return running(page);
}

const controlled = (page) =>
  page.waitForFunction(() => navigator.serviceWorker.controller?.state === 'activated', null, {
    timeout: 15000,
  });

/** Asks for the new worker and waits until it either takes over or gives up. */
async function update(page) {
  return page.evaluate(async () => {
    const registration = await navigator.serviceWorker.ready;
    await registration.update().catch(() => undefined);
    const next = registration.installing || registration.waiting;
    if (next) {
      await new Promise((resolve) => {
        const done = () =>
          (next.state === 'activated' || next.state === 'redundant') && resolve(undefined);
        next.addEventListener('statechange', done);
        done();
      });
    }
    return next?.state ?? 'unchanged';
  });
}

const cached = (page, name) =>
  page.evaluate(async (pathname) => {
    // Inspect CacheStorage directly. A fetch can return an immutable file from
    // the browser HTTP cache even when the service worker lost its copy.
    for (const cacheName of await caches.keys()) {
      const response = await (await caches.open(cacheName)).match(pathname);
      if (response) return response.status;
    }
    return 0;
  }, `/chunks/only-${name}.js`);

async function main() {
  if (process.env.SKIP_BUILD !== '1') {
    const build = spawnSync(process.execPath, ['scripts/build.mjs'], {
      cwd: webDir,
      stdio: 'inherit',
    });
    assert.equal(build.status, 0, 'web build');
  }
  const root = await mkdtemp(path.join(tmpdir(), 'nexus-pwa-'));
  const { server, state } = computer();
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
  const origin = `http://127.0.0.1:${server.address().port}`;
  const browser = await chromium.launch({
    executablePath: playwrightExecutablePath(),
    headless: true,
    args: ['--no-sandbox'],
  });
  const failures = [];
  const scenario = async (name, run) => {
    const context = await browser.newContext({ serviceWorkers: 'allow' });
    await context.addInitScript(() => localStorage.setItem('iapro:nexus:language:v1', 'pt-BR'));
    const page = await context.newPage();
    state.mode = 'up';
    state.missing = '';
    try {
      await run(page, context);
      console.log(`PASS ${name}`);
    } catch (error) {
      failures.push(name);
      console.log(`FAIL ${name}: ${String(error.message || error).split('\n')[0]}`);
    } finally {
      await context.close();
    }
  };

  try {
    const one = await release(root, 'n1', { js: 'n1', css: 'n1' });
    const cssOnly = await release(root, 'n1css', { js: 'n1', css: 'n2' });
    const two = await release(root, 'n2', { js: 'n2', css: 'n2' });

    await scenario('the second opening works with the computer unreachable', async (page) => {
      state.dir = one;
      await open(page, origin, 'first visit');
      await controlled(page);
      state.mode = 'down';
      const offline = await open(page, origin, 'offline');
      assert.deepEqual([offline.js, offline.css], ['n1', 'n1']);
    });

    await scenario('a tunnel error page is replaced by the app shell', async (page) => {
      state.dir = one;
      await open(page, origin, 'first visit');
      await controlled(page);
      state.mode = 'gateway';
      await open(page, origin, 'gateway error');
    });

    await scenario('an unreachable computer is not an expired session', async (page) => {
      state.dir = one;
      await open(page, origin, 'first visit');
      await controlled(page);
      state.mode = 'down';
      const offline = await open(page, origin, 'offline');
      assert.match(offline.text, /Sem conexão com o computador/);
      assert.doesNotMatch(offline.text, /Sessão Expirada/);
      state.mode = 'up';
      // No tap: the screen notices by itself.
      await page.getByRole('heading', { name: /Sessão Expirada/ }).waitFor({ timeout: 20000 });
    });

    await scenario('a release that only changes CSS reaches the phone', async (page) => {
      state.dir = one;
      await open(page, origin, 'first visit');
      await controlled(page);
      state.dir = cssOnly;
      await update(page);
      assert.equal((await open(page, origin, 'after update')).css, 'n2');
    });

    await scenario('update and rollback never mix releases', async (page) => {
      state.dir = one;
      await open(page, origin, 'first visit');
      await controlled(page);
      for (const [dir, version] of [
        [two, 'n2'],
        [one, 'n1'],
      ]) {
        state.dir = dir;
        const first = await open(page, origin, `first load of ${version}`);
        assert.equal(first.js, first.css, `mixed assets: js ${first.js}, css ${first.css}`);
        await update(page);
        const next = await open(page, origin, `${version} applied`);
        assert.deepEqual([next.js, next.css], [version, version]);
        state.mode = 'down';
        const offline = await open(page, origin, `${version} offline`);
        assert.deepEqual([offline.js, offline.css], [version, version]);
        state.mode = 'up';
      }
    });

    await scenario(
      'a second tab keeps its own lazy chunks after an update',
      async (page, context) => {
        state.dir = one;
        await open(page, origin, 'first tab');
        await controlled(page);
        const oldChunk = '/chunks/only-n1.js';
        assert.equal(
          await page.evaluate(async (pathname) => (await fetch(pathname)).status, oldChunk),
          200,
          'the old tab must load its lazy chunk through the service worker before the update',
        );
        await page.waitForFunction(
          async (pathname) => Boolean(await caches.match(pathname)),
          oldChunk,
          { timeout: 5000 },
        );
        const other = await context.newPage();
        await open(other, origin, 'second tab');
        state.dir = two;
        await update(other);
        await open(other, origin, 'second tab updated');
        assert.equal(await cached(page, 'n1'), 200, 'the old tab lost its chunk');
      },
    );

    await scenario('a release that fails to download leaves the old one working', async (page) => {
      state.dir = one;
      await open(page, origin, 'first visit');
      await controlled(page);
      state.dir = two;
      state.missing = 'only-n2';
      await update(page);
      state.mode = 'down';
      const offline = await open(page, origin, 'offline after failed install');
      assert.deepEqual([offline.js, offline.css], ['n1', 'n1']);
    });
  } finally {
    await browser.close();
    server.closeAllConnections();
    await new Promise((resolve) => server.close(resolve));
    await rm(root, { recursive: true, force: true });
  }
  assert.deepEqual(failures, [], `${failures.length} lifecycle scenario(s) failed`);
}

main().catch((error) => {
  console.error(error.message || error);
  process.exitCode = 1;
});
