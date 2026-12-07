import './app.css'
import * as Sentry from '@sentry/react'
import { createInertiaApp } from '@inertiajs/react'
import { createRoot } from 'react-dom/client'
import { router } from '@inertiajs/react'
import { TooltipProvider } from '@/components/ui/tooltip'

/** Quita el query string de una URL para no filtrar términos de búsqueda / PII. */
function stripQueryString(url: string | undefined): string | undefined {
  if (!url) return url
  const idx = url.search(/[?#]/)
  return idx >= 0 ? url.slice(0, idx) : url
}

if (import.meta.env.VITE_SENTRY_DSN) {
  Sentry.init({
    dsn: import.meta.env.VITE_SENTRY_DSN,
    environment: import.meta.env.MODE,
    integrations: [Sentry.browserTracingIntegration()],
    tracesSampleRate: 0.1,
    // SEC-02: no enviar PII por defecto y redactar query strings de URLs.
    sendDefaultPii: false,
    beforeBreadcrumb(breadcrumb) {
      if (breadcrumb.data && typeof breadcrumb.data.url === 'string') {
        breadcrumb.data.url = stripQueryString(breadcrumb.data.url)
      }
      return breadcrumb
    },
    beforeSend(event) {
      if (event.request?.url) {
        event.request.url = stripQueryString(event.request.url)
      }
      if (event.request?.query_string) {
        delete event.request.query_string
      }
      return event
    },
  })
}

const pages = import.meta.glob('./pages/**/*.tsx')

let csrfToken = ''

function syncCsrfToken(pageProps: Record<string, unknown> | undefined) {
  const token = pageProps?.csrfToken
  if (typeof token === 'string' && token !== '') {
    csrfToken = token
  }
}

createInertiaApp({
  resolve: async (name) => {
    const pagePath = `./pages/${name}.tsx`
    const loader = pages[pagePath] as (() => Promise<{ default: React.ComponentType & { layout?: (page: React.ReactNode) => React.ReactNode } }>) | undefined
    if (!loader) {
      throw new Error(`Page not found: ${name} (${pagePath})`)
    }
    return loader()
  },
  setup({ el, App, props }) {
    syncCsrfToken(props.initialPage.props as Record<string, unknown>)
    createRoot(el).render(
      <TooltipProvider>
        <App {...props} />
      </TooltipProvider>
    )
  },
  progress: { color: '#71717a' },
})

router.on('before', (event) => {
  const token =
    csrfToken ||
    (document.querySelector('meta[name="csrf-token"]') as HTMLMetaElement | null)?.content
  if (token) {
    event.detail.visit.headers = {
      ...event.detail.visit.headers,
      'X-CSRF-Token': token,
    }
  }
})

router.on('success', (event) => {
  syncCsrfToken(event.detail.page.props as Record<string, unknown>)
})

if ('serviceWorker' in navigator) {
  window.addEventListener('load', () => {
    navigator.serviceWorker.register('/sw.js').catch(() => {})
  })
}
