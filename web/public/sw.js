const CACHE_VERSION = 'nexus-shell-__NEXUS_BUILD_ID__';
const SHELL = [
  '/',
  '/manifest.webmanifest',
  '/nexus-icon-192.png',
  '/nexus-icon-512.png',
  '/nexus-icon.png',
];

self.addEventListener('install', (event) => {
  event.waitUntil(
    caches
      .open(CACHE_VERSION)
      .then((cache) => cache.addAll(SHELL))
      .then(() => self.skipWaiting())
      .catch(() => undefined),
  );
});

self.addEventListener('activate', (event) => {
  event.waitUntil(
    caches
      .keys()
      .then((keys) =>
        Promise.all(
          keys
            .filter((key) => key.startsWith('nexus-shell-') && key !== CACHE_VERSION)
            .map((key) => caches.delete(key)),
        ),
      )
      .then(() => self.clients.claim()),
  );
});

self.addEventListener('fetch', (event) => {
  const request = event.request;
  if (request.method !== 'GET') return;

  const url = new URL(request.url);
  if (url.origin !== self.location.origin) return;
  if (url.pathname.startsWith('/api/')) return;
  // Workspace URLs are dynamic SPA routes, not cacheable static assets.
  // Navigations still receive the shell fallback below.
  if (url.pathname.startsWith('/p/') && request.mode !== 'navigate') return;

  if (request.mode === 'navigate') {
    event.respondWith(
      fetch(request).catch(() =>
        caches.match('/').then((cached) => cached || caches.match(request)),
      ),
    );
    return;
  }

  event.respondWith(
    caches.match(request).then(
      (cached) =>
        cached ||
        fetch(request)
          .then((response) => {
            if (response && response.ok) {
              const copy = response.clone();
              void caches.open(CACHE_VERSION).then((cache) => cache.put(request, copy));
            }
            return response;
          })
          .catch(() => new Response(null, { status: 503, statusText: 'Offline' })),
    ),
  );
});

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
  event.waitUntil(
    self.registration
      .showNotification(String(data.title || 'Nexus'), {
        body: String(data.body || ''),
        icon: '/nexus-icon-192.png',
        badge: '/nexus-icon-128.png',
        tag,
        data: { url, group },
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

// Focus an existing Nexus tab when possible instead of opening another one.
self.addEventListener('notificationclick', (event) => {
  event.notification.close();
  const target = new URL(event.notification.data?.url || '/', self.location.origin).href;
  event.waitUntil(
    self.clients
      .matchAll({ type: 'window', includeUncontrolled: true })
      .then((clients) => {
        const open = () => self.clients.openWindow?.(target);
        const client = clients.find((entry) => entry.url === target) || clients[0];
        if (!client) return open();
        // The page navigates itself: a reload would lose what is being typed.
        if (client.url !== target) {
          client.postMessage({ type: 'nexus:open-route', url: new URL(target).pathname });
        }
        return client.focus().catch(open);
      })
      .catch(() => undefined),
  );
});
