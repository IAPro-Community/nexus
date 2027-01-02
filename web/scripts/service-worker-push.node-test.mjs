import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import path from 'node:path';
import test from 'node:test';
import vm from 'node:vm';
import { fileURLToPath } from 'node:url';

const swPath = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../public/sw.js');
const swSource = readFileSync(swPath, 'utf8');

function loadServiceWorker({ clientsList = [], subscribeImpl = async () => ({}) } = {}) {
  const listeners = new Map();
  const posted = [];
  const opened = [];
  const focused = [];
  const subscribeCalls = [];
  const wrappedClients = clientsList.map((entry) => ({
    ...entry,
    postMessage(message) {
      posted.push({ url: entry.url, message });
    },
    async focus() {
      focused.push(entry.url);
    },
  }));
  const sandbox = {
    URL,
    Response,
    Promise,
    Set,
    Map,
    caches: {
      async match() {
        return undefined;
      },
      async open() {
        return { async put() {} };
      },
      async keys() {
        return [];
      },
      async delete() {
        return true;
      },
    },
    self: {
      location: { origin: 'https://nexus.example.test' },
      addEventListener(type, handler) {
        listeners.set(type, handler);
      },
      skipWaiting: async () => undefined,
      clients: {
        claim: async () => undefined,
        async matchAll() {
          return wrappedClients;
        },
        async openWindow(url) {
          opened.push(url);
        },
      },
      registration: {
        pushManager: {
          async subscribe(options) {
            subscribeCalls.push(options);
            return subscribeImpl(options);
          },
        },
        async showNotification() {},
        async getNotifications() {
          return [];
        },
      },
    },
  };
  vm.runInNewContext(swSource, sandbox, { filename: 'sw.js' });
  return { listeners, posted, opened, focused, subscribeCalls };
}

test('pushsubscriptionchange re-subscribes with the same VAPID key and notifies open windows', async () => {
  const sw = loadServiceWorker({
    clientsList: [
      { url: 'https://nexus.example.test/agents', focused: false, visibilityState: 'hidden' },
      { url: 'https://nexus.example.test/settings', focused: true, visibilityState: 'visible' },
    ],
  });
  const handler = sw.listeners.get('pushsubscriptionchange');
  assert.equal(typeof handler, 'function');
  const key = new Uint8Array([1, 2, 3, 4]).buffer;
  let waited;
  handler({
    oldSubscription: { options: { applicationServerKey: key } },
    waitUntil(promise) {
      waited = promise;
    },
  });
  await waited;
  assert.equal(sw.subscribeCalls.length, 1);
  assert.equal(sw.subscribeCalls[0].userVisibleOnly, true);
  assert.equal(sw.subscribeCalls[0].applicationServerKey, key);
  assert.deepEqual(structuredClone(sw.posted), [
    {
      url: 'https://nexus.example.test/agents',
      message: { type: 'nexus:push-subscription-changed' },
    },
    {
      url: 'https://nexus.example.test/settings',
      message: { type: 'nexus:push-subscription-changed' },
    },
  ]);
});

test('pushsubscriptionchange without applicationServerKey still notifies clients', async () => {
  const sw = loadServiceWorker({
    clientsList: [
      { url: 'https://nexus.example.test/agents', focused: true, visibilityState: 'visible' },
    ],
  });
  const handler = sw.listeners.get('pushsubscriptionchange');
  let waited;
  handler({
    oldSubscription: { options: {} },
    waitUntil(promise) {
      waited = promise;
    },
  });
  await waited;
  assert.equal(sw.subscribeCalls.length, 0);
  assert.deepEqual(structuredClone(sw.posted), [
    {
      url: 'https://nexus.example.test/agents',
      message: { type: 'nexus:push-subscription-changed' },
    },
  ]);
});

test('notificationclick prefers exact URL, then focused, then visible, then first, then openWindow', async () => {
  const runClick = async (clientsList, targetPath = '/p/demo/terminals/rt-1') => {
    const sw = loadServiceWorker({ clientsList });
    const handler = sw.listeners.get('notificationclick');
    let waited;
    handler({
      notification: { data: { url: targetPath }, close() {} },
      waitUntil(promise) {
        waited = promise;
      },
    });
    await waited;
    return sw;
  };

  // Exact URL wins over focused window.
  const exact = await runClick([
    { url: 'https://nexus.example.test/agents', focused: true, visibilityState: 'visible' },
    {
      url: 'https://nexus.example.test/p/demo/terminals/rt-1',
      focused: false,
      visibilityState: 'hidden',
    },
  ]);
  assert.deepEqual(exact.focused, ['https://nexus.example.test/p/demo/terminals/rt-1']);
  assert.equal(exact.posted.length, 0);

  // Focused wins over visible and first.
  const focused = await runClick([
    { url: 'https://nexus.example.test/first', focused: false, visibilityState: 'visible' },
    { url: 'https://nexus.example.test/focused', focused: true, visibilityState: 'visible' },
  ]);
  assert.deepEqual(focused.focused, ['https://nexus.example.test/focused']);
  assert.equal(focused.posted[0].message.url, '/p/demo/terminals/rt-1');

  // Visible wins over hidden first.
  const visible = await runClick([
    { url: 'https://nexus.example.test/hidden', focused: false, visibilityState: 'hidden' },
    { url: 'https://nexus.example.test/visible', focused: false, visibilityState: 'visible' },
  ]);
  assert.deepEqual(visible.focused, ['https://nexus.example.test/visible']);

  // Hidden/background client fallback when no exact/focused/visible window exists.
  const hidden = await runClick([
    { url: 'https://nexus.example.test/background', focused: false, visibilityState: 'hidden' },
  ]);
  assert.deepEqual(hidden.focused, ['https://nexus.example.test/background']);
  assert.equal(hidden.posted[0].message.url, '/p/demo/terminals/rt-1');

  // Cross-origin notification URL falls back to same-origin root.
  const crossOrigin = await runClick([], 'https://evil.example/phish');
  assert.deepEqual(crossOrigin.opened, ['https://nexus.example.test/']);

  // Falls back to openWindow when no windows exist.
  const empty = await runClick([]);
  assert.deepEqual(empty.opened, ['https://nexus.example.test/p/demo/terminals/rt-1']);
});
