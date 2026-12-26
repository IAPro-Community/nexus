import assert from 'node:assert/strict';
import { mkdir, mkdtemp, readFile, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import path from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';
import { runInNewContext } from 'node:vm';
import { serviceWorkerBuildId, stampServiceWorker } from './service-worker-build-id.mjs';

test('service worker build ID is stable for a build and changes with emitted JavaScript', () => {
  const assets = [
    { name: 'bundle.js', content: 'main bundle' },
    { name: 'chunks/BrowserSurface.js', content: 'surface bundle' },
  ];

  assert.equal(serviceWorkerBuildId(assets), serviceWorkerBuildId([...assets].reverse()));
  assert.notEqual(
    serviceWorkerBuildId(assets),
    serviceWorkerBuildId([assets[0], { name: 'chunks/BrowserSurface.js', content: 'new build' }]),
  );
});

const template = new URL('../public/sw.js', import.meta.url);

test('the stamped worker lists every file and follows a CSS-only change', async () => {
  const dist = await mkdtemp(path.join(tmpdir(), 'nexus-sw-'));
  try {
    await mkdir(path.join(dist, 'chunks'));
    await mkdir(path.join(dist, 'nex', 'rig-v1'), { recursive: true });
    await Promise.all(
      Object.entries({
        'index.html': 'page',
        'bundle.js': 'main',
        'bundle.css': 'styles',
        'chunks/a-HASH.js': 'lazy',
        'nex/rig-v1/nex-rig-player.mjs': 'player v1',
        'nex/rig-v1/body_base.png': 'sprite v1',
        'nexus-icon-maskable-512.png': 'maskable-icon',
        'logo.png': 'not part of the shell',
      }).map(([name, content]) => writeFile(path.join(dist, name), content)),
    );
    const templatePath = fileURLToPath(template);
    const first = await stampServiceWorker(dist, templatePath);
    assert.equal(await stampServiceWorker(dist, templatePath), first, 'same build, same ID');
    const worker = await readFile(path.join(dist, 'sw.js'), 'utf8');
    for (const url of [
      '"/"',
      '"/bundle.js"',
      '"/bundle.css"',
      '"/chunks/a-HASH.js"',
      '"/nexus-icon-maskable-512.png"',
    ]) {
      assert.ok(worker.includes(url), url);
    }
    const manifest = JSON.parse(
      await readFile(new URL('../public/manifest.webmanifest', import.meta.url), 'utf8'),
    );
    const anyIcon = manifest.icons.find((icon) => icon.purpose === 'any');
    const maskableIcon = manifest.icons.find((icon) => icon.purpose === 'maskable');
    assert.ok(maskableIcon, 'manifest must declare a maskable icon');
    assert.notEqual(
      maskableIcon.src,
      anyIcon?.src,
      'maskable icon must be dedicated and distinct from purpose=any',
    );
    assert.ok(!worker.includes('"/logo.png"'));
    assert.ok(!worker.includes('"/nex/rig-v1/nex-rig-player.mjs"'));
    assert.ok(!worker.includes('"/nex/rig-v1/body_base.png"'));
    assert.ok(!worker.includes('__NEXUS_'));

    await writeFile(path.join(dist, 'bundle.css'), 'new styles');
    const afterCSS = await stampServiceWorker(dist, templatePath);
    assert.notEqual(afterCSS, first);
    await writeFile(path.join(dist, 'nex', 'rig-v1', 'nex-rig-player.mjs'), 'player v2');
    const afterRuntimeAsset = await stampServiceWorker(dist, templatePath);
    assert.notEqual(afterRuntimeAsset, afterCSS, 'runtime JavaScript must invalidate the cache');
    await writeFile(path.join(dist, 'nex', 'rig-v1', 'body_base.png'), 'sprite v2');
    assert.notEqual(
      await stampServiceWorker(dist, templatePath),
      afterRuntimeAsset,
      'runtime images must invalidate the cache',
    );
  } finally {
    await rm(dist, { recursive: true, force: true });
  }
});

test('a release that cannot be stored whole leaves no partial cache', async () => {
  const source = (await readFile(template, 'utf8')).replace(
    '/* __NEXUS_PRECACHE__ */',
    '"/", "/bundle.js"',
  );
  const listeners = new Map();
  const deleted = [];
  let installation;
  let skipped = false;
  runInNewContext(source, {
    self: {
      location: new URL('http://localhost/'),
      addEventListener: (type, listener) => listeners.set(type, listener),
      skipWaiting: async () => (skipped = true),
    },
    caches: {
      open: async () => ({ put: async () => undefined }),
      match: async () => undefined,
      delete: async (key) => deleted.push(key),
    },
    fetch: async (url) =>
      new Response('x', {
        status: url === '/' ? 200 : 502,
        headers: { 'content-type': 'text/html' },
      }),
    Promise,
    URL,
    Response,
  });
  listeners.get('install')({ waitUntil: (promise) => (installation = promise) });

  await assert.rejects(installation, /precache \/bundle\.js: 502/);
  assert.equal(skipped, false);
  assert.equal(deleted.length, 2, 'before filling and after failing');
});

test('hashed chunks can reuse the HTTP cache while unhashed shell files refresh', async () => {
  const source = (await readFile(template, 'utf8')).replace(
    '/* __NEXUS_PRECACHE__ */',
    '"/chunks/Surface-abcd.js", "/bundle.js"',
  );
  const listeners = new Map();
  const requests = [];
  let installation;
  runInNewContext(source, {
    self: {
      location: new URL('http://localhost/'),
      addEventListener: (type, listener) => listeners.set(type, listener),
      skipWaiting: async () => undefined,
    },
    caches: {
      open: async () => ({ put: async () => undefined }),
      match: async () => undefined,
      delete: async () => undefined,
    },
    fetch: async (url, options) => {
      requests.push([url, options.cache]);
      return new Response('asset', { status: 200, headers: { 'content-type': 'text/javascript' } });
    },
    Promise,
    URL,
    Response,
  });
  listeners.get('install')({ waitUntil: (promise) => (installation = promise) });
  await installation;
  assert.deepEqual(
    requests.sort((left, right) => left[0].localeCompare(right[0])),
    [
      ['/bundle.js', 'reload'],
      ['/chunks/Surface-abcd.js', 'default'],
    ],
  );
});

test('a failed install waits for in-flight precache writes before deleting its cache', async () => {
  const source = (await readFile(template, 'utf8')).replace(
    '/* __NEXUS_PRECACHE__ */',
    '"/slow", "/broken"',
  );
  const listeners = new Map();
  const deleted = [];
  const writes = [];
  let finishSlow;
  let installation;
  let settled = false;
  runInNewContext(source, {
    self: {
      location: new URL('http://localhost/'),
      addEventListener: (type, listener) => listeners.set(type, listener),
      skipWaiting: async () => undefined,
    },
    caches: {
      open: async () => ({ put: async (path) => writes.push(path) }),
      match: async () => undefined,
      delete: async (key) => deleted.push(key),
    },
    fetch: async (url) =>
      url === '/slow'
        ? new Promise((resolve) => {
            finishSlow = resolve;
          })
        : new Response('error', { status: 502 }),
    Promise,
    URL,
    Response,
  });
  listeners.get('install')({ waitUntil: (promise) => (installation = promise) });
  void installation.then(
    () => (settled = true),
    () => (settled = true),
  );

  await new Promise((resolve) => setTimeout(resolve, 0));
  assert.equal(settled, false, 'install waits while another asset is still downloading');
  assert.equal(deleted.length, 1, 'failed cache is not deleted while writes are in flight');
  finishSlow(new Response('ok', { status: 200 }));
  await assert.rejects(installation, /precache \/broken: 502/);
  assert.deepEqual(writes, ['/slow']);
  assert.equal(deleted.length, 2, 'the whole cache is deleted after all writes settle');
});

test('activation keeps only the previous release besides the current one', async () => {
  const source = await readFile(new URL('../public/sw.js', import.meta.url), 'utf8');
  const script = source.replace('__NEXUS_BUILD_ID__', 'build-current');
  const listeners = new Map();
  const deleted = [];
  let activation;

  const context = {
    self: {
      location: new URL('http://localhost/'),
      addEventListener: (type, listener) => listeners.set(type, listener),
      clients: { claim: async () => undefined },
    },
    caches: {
      keys: async () => [
        'nexus-shell-build-older',
        'nexus-shell-build-previous',
        'unrelated',
        'nexus-shell-build-current',
      ],
      delete: async (key) => deleted.push(key),
    },
    Promise,
    URL,
    Response,
  };
  runInNewContext(script, context);
  listeners.get('activate')({ waitUntil: (promise) => (activation = promise) });
  await activation;

  assert.deepEqual(deleted, ['nexus-shell-build-older']);
});

test('runtime asset fetches never cache an HTML fallback as a static asset', async () => {
  const source = (await readFile(template, 'utf8')).replace('__NEXUS_BUILD_ID__', 'build-current');
  const listeners = new Map();
  const writes = [];
  let responsePromise;
  runInNewContext(source, {
    self: {
      location: new URL('http://localhost/'),
      addEventListener: (type, listener) => listeners.set(type, listener),
    },
    caches: {
      match: async () => undefined,
      open: async () => ({ put: async (request) => writes.push(request) }),
    },
    fetch: async () =>
      new Response('<html>gateway page</html>', {
        status: 200,
        headers: { 'content-type': 'text/html; charset=utf-8' },
      }),
    Promise,
    URL,
    Response,
  });
  listeners.get('fetch')({
    request: {
      method: 'GET',
      url: 'http://localhost/missing.js',
      mode: 'no-cors',
    },
    respondWith: (promise) => (responsePromise = promise),
  });

  const response = await responsePromise;
  await new Promise((resolve) => setImmediate(resolve));
  assert.equal(response.status, 200);
  assert.deepEqual(writes, []);
});
