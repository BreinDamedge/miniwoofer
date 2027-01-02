// https://developers.google.com/codelabs/pwa-training/pwa03--going-offline#3 for offline caching code

// Choose a cache name
const cacheName = 'page-cache';
// List the files to precache
const precacheResources = [
  '/',
  '/icons/blueM-192.png',
  '/icons/blueM-512.png',
  '/index.html',
  '/TutorialInfo.html',
  '/landingPage.html',
  '/app.js',
  '/pwaInstallServiceWorker.js',
  '/wasm_exec.js',
  '/main.wasm',
  '/style.css',
  '/manifest.json'
];

// When the service worker is installing, open the cache and add the precache resources to it
self.addEventListener('install', (event) => {
  console.log('Service worker install event!');
  event.waitUntil(caches.open(cacheName).then((cache) => cache.addAll(precacheResources)));
});

self.addEventListener('activate', (event) => {
  console.log('Service worker activate event!');
});

// When there's an incoming fetch request, try and respond with a precached resource, otherwise fall back to the network
self.addEventListener('fetch', (event) => {
  console.log('Fetch intercepted for:', event.request.url);
  event.respondWith(
    caches.match(event.request).then((cachedResponse) => {
      if (cachedResponse) {
        return cachedResponse;
      }
      return fetch(event.request);
    }),
  );
});



self.addEventListener('install', () => {
  self.skipWaiting();
});

self.addEventListener('activate', (event) => {
  event.waitUntil(self.clients.claim());
});

self.addEventListener('fetch', (event) => {
  event.respondWith(fetch(event.request));
});
