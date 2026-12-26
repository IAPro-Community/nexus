const CACHE_VERSION = 'nexus-shell-__NEXUS_BUILD_ID__';
// Every file of this release. The build writes the list; see
// scripts/service-worker-build-id.mjs.
const PRECACHE = [/* __NEXUS_PRECACHE__ */];
// Content-hashed names: the same URL is always the same bytes.
const HASHED = /^\/(?:nex-v2-)?chunks\//;

async function download(cache, path) {
  const kept = HASHED.test(path) ? await caches.match(path) : undefined;
  if (kept) return cache.put(path, kept);
  // Hashed chunks are immutable. Let the browser reuse an HTTP-cached copy
  // after a failed install instead of downloading it again on every retry.
  const response = await fetch(path, { cache: HASHED.test(path) ? 'default' : 'reload' });
  const type = response.headers.get('content-type') || '';
  // A captive or tunnel page answering 200 is not the file that was asked for.
  if (!response.ok || (path !== '/' && type.includes('text/html'))) {
    throw new Error(`precache ${path}: ${response.status}`);
  }
  return cache.put(path, response);
}

// All or nothing: a release that cannot be stored whole never takes over, and
// the one already installed keeps working.
async function precache() {
  // Recreated so that the newest release is also the last cache listed.
  await caches.delete(CACHE_VERSION);
  const cache = await caches.open(CACHE_VERSION);
  try {
    // Wait for every write to settle before deleting a failed cache. Promise.all
    // rejects early; an in-flight download could otherwise finish after delete.
    const results = await Promise.allSettled(PRECACHE.map((path) => download(cache, path)));
    const failure = results.find((result) => result.status === 'rejected');
    if (failure) throw failure.reason;
  } catch (error) {
    await caches.delete(CACHE_VERSION);
    throw error;
  }
}

self.addEventListener('install', (event) => {
  event.waitUntil(precache().then(() => self.skipWaiting()));
});

self.addEventListener('activate', (event) => {
  event.waitUntil(
    caches
      .keys()
      .then((keys) =>
        Promise.all(
          keys
            .filter((key) => key.startsWith('nexus-shell-') && key !== CACHE_VERSION)
            // The previous release stays: tabs still running it load chunks on demand.
            .slice(0, -1)
            .map((key) => caches.delete(key)),
        ),
      )
      .then(() => self.clients.claim()),
  );
});

async function asset(request, pathname) {
  // Unhashed names (bundle.js, bundle.css) only ever come from this release.
  const cached =
    (await caches.match(request, { cacheName: CACHE_VERSION })) ||
    (HASHED.test(pathname) ? await caches.match(request) : undefined);
  if (cached) return cached;
  try {
    const response = await fetch(request);
    if (response?.ok && !/^text\/html/i.test(response.headers.get('content-type') ?? '')) {
      const copy = response.clone();
      void caches.open(CACHE_VERSION).then((cache) => cache.put(request, copy));
    }
    return response;
  } catch {
    return new Response(null, { status: 503, statusText: 'Offline' });
  }
}

self.addEventListener('fetch', (event) => {
  const request = event.request;
  if (request.method !== 'GET') return;

  const url = new URL(request.url);
  if (url.origin !== self.location.origin) return;
  if (url.pathname.startsWith('/api/')) return;
  // Workspace URLs are dynamic SPA routes, not cacheable static assets.
  // Navigations still receive the shell below.
  if (url.pathname.startsWith('/p/') && request.mode !== 'navigate') return;

  if (request.mode === 'navigate') {
    // A path with an extension is a file of its own, as on the server.
    if (/\.[^/]*$/.test(url.pathname)) return;
    // The shell of this release, so page and bundles never disagree. It also
    // answers when the computer or the tunnel cannot.
    event.respondWith(
      caches.match('/', { cacheName: CACHE_VERSION }).then((shell) => shell || fetch(request)),
    );
    return;
  }

  event.respondWith(asset(request, url.pathname));
});

// The number on the app icon. Browsers without the Badging API keep none.
async function showWaiting(waiting) {
  if (!Number.isInteger(waiting) || waiting < 0) return;
  await self.navigator?.setAppBadge?.(waiting);
}

// Web Push arrives with an aes128gcm payload already decrypted by the browser.
// The notification is always same-origin; nothing from the payload is executed.
self.addEventListener('push', (event) => {
  let data = { title: 'Nexus', body: '', url: '/', tag: 'nexus' };
  if (event.data) {
    try {
      const parsed = event.data.json();
      if (parsed && typeof parsed === 'object') data = { ...data, ...parsed };
    } catch {
      data.body = event.data.text();
    }
  }
  // One slash only: "//host" is another site.
  const url = typeof data.url === 'string' && /^\/(?![/\\])/.test(data.url) ? data.url : '/';
  const tag = String(data.tag || 'nexus');
  const group = typeof data.group === 'string' ? data.group : '';
  const answer = answerable(data.answer);
  event.waitUntil(showWaiting(data.waiting).catch(() => undefined));
  event.waitUntil(
    self.registration
      .showNotification(String(data.title || 'Nexus'), {
        body: String(data.body || ''),
        icon: '/nexus-icon-192.png',
        badge: '/nexus-icon-128.png',
        tag,
        data: answer ? { url, group, answer } : { url, group },
        ...(answer && {
          actions: [
            { action: 'yes', title: answer.yes },
            { action: 'no', title: answer.no },
          ],
        }),
      })
      .then(() => self.registration.getNotifications())
      // A newer request of the same agent retires the previous one.
      .then((shown) => {
        for (const item of shown || []) {
          if (group && item.data?.group === group && item.tag !== tag) item.close();
        }
      })
      .catch(() => undefined),
  );
});

// When the push relay rotates a subscription in the background, re-subscribe
// with the same VAPID key and ask any open tab to sync it with the server.
self.addEventListener('pushsubscriptionchange', (event) => {
  const key = event.oldSubscription?.options?.applicationServerKey;
  event.waitUntil(
    (async () => {
      if (key && self.registration?.pushManager?.subscribe) {
        try {
          await self.registration.pushManager.subscribe({
            userVisibleOnly: true,
            applicationServerKey: key,
          });
        } catch {
          // The open page will reconcile state or prompt if permission changed.
        }
      }
      const clients = await self.clients.matchAll({ type: 'window', includeUncontrolled: true });
      for (const client of clients) {
        client.postMessage({ type: 'nexus:push-subscription-changed' });
      }
    })().catch(() => undefined),
  );
});

// Yes and No of a question the computer accepts an answer for.
function answerable(answer) {
  if (!answer || typeof answer !== 'object' || !answer.guard) return undefined;
  const texts = [answer.runtime_id, answer.yes, answer.no, answer.changed, answer.unsent];
  return texts.every((text) => typeof text === 'string' && text) ? answer : undefined;
}

const ANSWER_WAIT_MS = 15_000;
const answering = new Set();

// The notice stays until the computer took the answer, so one that disappears
// was delivered. Nothing is sent twice: the computer accepts one answer.
async function sendAnswer(notification, choice) {
  const { tag, title, data } = notification;
  if (answering.has(tag)) return;
  answering.add(tag);
  let failure = data.answer.unsent;
  try {
    const signal = AbortSignal.timeout(ANSWER_WAIT_MS);
    const options = { credentials: 'same-origin', cache: 'no-store', signal };
    const [session, subscription] = await Promise.all([
      fetch('/api/v1/session', options).then((response) => response.json()),
      self.registration.pushManager.getSubscription(),
    ]);
    const response = await fetch('/api/v1/push/answer', {
      ...options,
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': session.csrf_token || '' },
      body: JSON.stringify({
        endpoint: subscription?.endpoint || '',
        runtime_id: data.answer.runtime_id,
        guard: data.answer.guard,
        answer: choice,
      }),
    });
    if (response.status === 202) {
      notification.close();
      const { waiting } = await response.json().catch(() => ({}));
      await showWaiting(waiting).catch(() => undefined);
      return;
    }
    if (response.status === 409) failure = data.answer.changed;
  } catch {
    // Offline, too slow or signed out: the text asks to check in Nexus.
  } finally {
    answering.delete(tag);
  }
  await self.registration.showNotification(title, {
    body: failure,
    icon: '/nexus-icon-192.png',
    badge: '/nexus-icon-128.png',
    tag,
    data: { url: data.url, group: data.group },
  });
}

// Focus an existing Nexus tab when possible instead of opening another one.
self.addEventListener('notificationclick', (event) => {
  if ((event.action === 'yes' || event.action === 'no') && event.notification.data?.answer) {
    event.waitUntil(sendAnswer(event.notification, event.action).catch(() => undefined));
    return;
  }
  event.notification.close();
  let parsedTarget;
  try {
    parsedTarget = new URL(event.notification.data?.url || '/', self.location.origin);
    if (parsedTarget.origin !== self.location.origin) {
      parsedTarget = new URL('/', self.location.origin);
    }
  } catch {
    parsedTarget = new URL('/', self.location.origin);
  }
  const target = parsedTarget.href;
  const targetRoute = `${parsedTarget.pathname}${parsedTarget.search}${parsedTarget.hash}`;
  event.waitUntil(
    self.clients
      .matchAll({ type: 'window', includeUncontrolled: true })
      .then((clients) => {
        const open = () => self.clients.openWindow?.(target);
        const client =
          clients.find((entry) => entry.url === target) ||
          clients.find((entry) => entry.focused) ||
          clients.find((entry) => entry.visibilityState === 'visible') ||
          clients[0];
        if (!client) return open();
        // The page navigates itself: a reload would lose what is being typed.
        if (client.url !== target) {
          client.postMessage({ type: 'nexus:open-route', url: targetRoute });
        }
        return client.focus().catch(open);
      })
      .catch(() => undefined),
  );
});
