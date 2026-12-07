const CACHE = 'opencarrito-static-v1'

const isStaticAsset = (pathname) => /\/static\/build\/assets\//.test(pathname)
const isNavigation  = (req) => req.mode === 'navigate'

self.addEventListener('install', (e) => {
  // Pre-cache the offline fallback page — do NOT skipWaiting.
  e.waitUntil(
    caches.open(CACHE).then((cache) => cache.add('/offline.html'))
  )
})

self.addEventListener('activate', (e) => {
  e.waitUntil(
    caches.keys()
      .then((keys) => Promise.all(keys.filter((k) => k !== CACHE).map((k) => caches.delete(k))))
      .then(() => self.clients.claim())
  )
})

self.addEventListener('message', (e) => {
  if (e.data?.type === 'SKIP_WAITING') self.skipWaiting()
})

self.addEventListener('fetch', (e) => {
  if (e.request.method !== 'GET') return

  const url = new URL(e.request.url)

  // Vite build assets: cache-first (content-hashed, never stale).
  if (isStaticAsset(url.pathname)) {
    e.respondWith(
      caches.open(CACHE).then((cache) =>
        cache.match(e.request).then((cached) => {
          if (cached) return cached
          return fetch(e.request).then((res) => {
            cache.put(e.request, res.clone())
            return res
          })
        })
      )
    )
    return
  }

  // Navigation requests: network-first, fall back to offline page.
  if (isNavigation(e.request)) {
    e.respondWith(
      fetch(e.request).catch(() =>
        caches.open(CACHE).then((cache) => cache.match('/offline.html'))
      )
    )
    return
  }

  // Everything else: pass through to network.
})
