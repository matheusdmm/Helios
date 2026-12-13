const CACHE = 'helios-shell-v15';
const SHELL = [
  '/', '/app.js', '/desktop.js', '/i18n.js', '/offline-store.js', '/styles.css', '/helios.css',
  '/barlow-condensed.woff2', '/THIRD_PARTY_NOTICES.txt',
  '/classic.css', '/preferences.css',
  '/favicon.svg', '/manifest.webmanifest', '/manifest.en.webmanifest', '/icon-192.png', '/icon-512.png', '/openweather-logo.png',
];

self.addEventListener('install', event => {
  event.waitUntil(caches.open(CACHE).then(cache => cache.addAll(SHELL)).then(() => self.skipWaiting()));
});

self.addEventListener('activate', event => {
  event.waitUntil(Promise.all([
    caches.keys().then(keys => Promise.all(keys.filter(key => key !== CACHE).map(key => caches.delete(key)))),
    self.clients.claim(),
  ]));
});

self.addEventListener('fetch', event => {
  const request = event.request;
  if (request.method !== 'GET') return;
  const url = new URL(request.url);
  if (url.origin !== self.location.origin || url.pathname.startsWith('/api/')) return;
  event.respondWith(
    fetch(request).then(response => {
      if (response.ok) {
        const copy = response.clone();
        void caches.open(CACHE).then(cache => cache.put(request, copy));
      }
      return response;
    }).catch(async () => (await caches.match(request)) || (request.mode === 'navigate' ? caches.match('/') : Response.error())),
  );
});
