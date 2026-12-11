import type { CheckoutModule } from './checkout-contract'

declare const __BUILD_ID__: string

const FILE = 'opencarrito-checkout.js'

/** Dirección del checkout: el mismo directorio que la entrada, o `/static/widget/` del servidor de la API. */
export function checkoutUrl(scriptSource: string | null, apiUrl: string, build?: string): string {
  const base = scriptSource
    ? new URL(FILE, scriptSource).href
    : `${apiUrl.replace(/\/$/, '')}/static/widget/${FILE}`
  const id = build ?? (typeof __BUILD_ID__ === 'string' ? __BUILD_ID__ : '')
  return id ? `${base}?v=${encodeURIComponent(id)}` : base
}

export type LoadCheckout = () => Promise<CheckoutModule>

/**
 * Carga el checkout con una etiqueta `<script>`. Una carga en curso se comparte,
 * una carga lograda no se repite y una fallida se puede reintentar con un script nuevo.
 */
export function createCheckoutLoader(url: string): LoadCheckout {
  let current: Promise<CheckoutModule> | null = null
  return () => {
    if (current) return current
    const promise = new Promise<CheckoutModule>((resolve, reject) => {
      const script = document.createElement('script')
      script.async = true
      script.src = url
      script.onload = () => {
        const loaded = window.__opencarritoCheckout
        if (loaded) resolve(loaded)
        else reject(new Error('El checkout no se registró'))
      }
      script.onerror = () => {
        script.remove()
        reject(new Error('No se pudo descargar el checkout'))
      }
      document.head.appendChild(script)
    })
    current = promise
    promise.catch(() => {
      if (current === promise) current = null
    })
    return promise
  }
}
