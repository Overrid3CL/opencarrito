import type { Config, Order } from '@opencarrito/core'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { CHECKOUT_CONTRACT, type CheckoutModule } from './checkout-contract'
import { mountCheckout } from './checkout-mount'

const reload = vi.fn()
vi.mock('./ui/reload', () => ({ reloadPage: () => reload() }))

const TEST_KEY = 'pk_test_abcdefghijklmnopqrstuvwx'
const HANDLE = Symbol.for('opencarrito.handle')
const CHECKOUT_URL = `${window.location.origin}/static/widget/opencarrito-checkout.js`
const token = 'e'.repeat(43)

const config: Config = {
  store: { name: 'Poleras Ñuñoa' },
  livemode: false,
  currency: 'CLP',
  shipping: {
    delivery: { enabled: true, mode: 'flat', cost: 3990 },
    pickup: { enabled: true, instructions: 'Retiro 10-18' },
  },
  gateways: [{ id: 'fake', label: 'Pago simulado' }],
}

const paidOrder: Omit<Order, 'token'> = {
  number: 12,
  status: 'paid',
  livemode: false,
  currency: 'CLP',
  subtotal: 12990,
  discount_total: 0,
  shipping_total: 0,
  total: 12990,
  tax_included: 2074,
  items: [
    { id: 'polera-negra', name: 'Polera negra', unit_price: 12990, quantity: 1, options: [], total: 12990 },
  ],
  shipping_method: 'pickup',
  created_at: '2026-01-01T00:00:00Z',
  expires_at: '2026-01-01T01:00:00Z',
} as Omit<Order, 'token'>

function json(status: number, body: unknown) {
  return { ok: status >= 200 && status < 300, status, text: async () => JSON.stringify(body) }
}

/** Pedidos de `<script src>` hechos por la entrada; jsdom no los descarga, la prueba decide cómo terminan. */
let requests: HTMLScriptElement[] = []

function realModule(contract = CHECKOUT_CONTRACT): CheckoutModule {
  return { contract, mount: (container, deps) => mountCheckout(container, deps) }
}

function finish(index = 0, module: CheckoutModule = realModule()) {
  window.__opencarritoCheckout = module
  requests[index]?.onload?.(new Event('load'))
}

function fail(index = 0) {
  requests[index]?.onerror?.(new Event('error'))
}

function shadow(): ShadowRoot {
  const root = document.getElementById('opencarrito-root')?.shadowRoot
  if (!root) throw new Error('El widget no está montado')
  return root
}

function text(): string {
  return shadow().textContent ?? ''
}

function button(name: string): HTMLButtonElement {
  const found = [...shadow().querySelectorAll('button')].find((element) => element.textContent?.trim() === name || element.getAttribute('aria-label') === name)
  if (!found) throw new Error(`No hay botón «${name}»`)
  return found
}

async function boot() {
  window.OpencarritoSettings = { publicKey: TEST_KEY }
  await import('./main')
  return window.Opencarrito as Extract<typeof window.Opencarrito, { cart: unknown }>
}

function addPolera(open = true) {
  const api = window.Opencarrito
  if (!api || !('cart' in api)) throw new Error('Sin API')
  api.cart.add({ id: 'polera-negra', name: 'Polera negra', price: 12990 })
  if (open) api.cart.open()
}

describe('El checkout se carga bajo demanda', () => {
  beforeEach(() => {
    document.body.innerHTML = ''
    document.head.innerHTML = ''
    localStorage.clear()
    sessionStorage.clear()
    window.history.replaceState({}, '', '/')
    delete window.Opencarrito
    delete window.OpencarritoSettings
    delete window.__opencarritoCheckout
    requests = []
    reload.mockClear()
    vi.restoreAllMocks()
    vi.spyOn(console, 'error').mockImplementation(() => {})
    const append = document.head.appendChild.bind(document.head)
    vi.spyOn(document.head, 'appendChild').mockImplementation(<T extends Node>(node: T): T => {
      if (node instanceof HTMLScriptElement) requests.push(node)
      return append(node)
    })
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL) => {
        const url = String(input)
        if (url.endsWith('/api/public/v1/config')) return json(200, config)
        if (url.includes('/api/public/v1/orders/')) return json(200, paidOrder)
        return json(404, { error: { code: 'not_found' } })
      }),
    )
    vi.resetModules()
  })

  afterEach(() => {
    const marked = document as Document & { [HANDLE]?: { destroy(): void } }
    marked[HANDLE]?.destroy()
    delete marked[HANDLE]
    vi.unstubAllGlobals()
  })

  it('Una visita que no compra', async () => {
    await boot()
    addPolera(false)
    expect(requests).toHaveLength(0)
  })

  it('Abrir el carrito con un producto', async () => {
    await boot()
    addPolera()
    await vi.waitFor(() => expect(requests).toHaveLength(1))
    expect(requests[0]?.src.startsWith(CHECKOUT_URL)).toBe(true)
  })

  it('Abrir el carrito vacío no pide el checkout', async () => {
    const api = await boot()
    api.cart.open()
    await new Promise((resolve) => setTimeout(resolve, 50))
    expect(requests).toHaveLength(0)
  })

  it('Abrir y cerrar varias veces', async () => {
    const api = await boot()
    addPolera()
    for (let index = 0; index < 3; index++) {
      api.cart.close()
      api.cart.open()
      await new Promise((resolve) => setTimeout(resolve, 20))
    }
    expect(requests).toHaveLength(1)
    finish()
    api.cart.close()
    api.cart.open()
    await new Promise((resolve) => setTimeout(resolve, 20))
    expect(requests).toHaveLength(1)
  })

  it('Ya estaba cargado', async () => {
    await boot()
    addPolera()
    await vi.waitFor(() => expect(requests).toHaveLength(1))
    finish()
    await new Promise((resolve) => setTimeout(resolve, 20))
    button('Continuar').click()
    await vi.waitFor(() => expect(shadow().querySelector('h2.oc-step-title')?.textContent).toBe('Datos'))
    expect(shadow().querySelector('[role="dialog"]')?.getAttribute('aria-label')).toBe('Datos')
    expect(requests).toHaveLength(1)
  })

  it('Todavía carga', async () => {
    await boot()
    addPolera()
    await vi.waitFor(() => expect(requests).toHaveLength(1))
    button('Continuar').click()
    await vi.waitFor(() => expect(button('Cargando…').disabled).toBe(true))
    expect(requests).toHaveLength(1)
    finish()
    await vi.waitFor(() => expect(shadow().querySelector('h2.oc-step-title')?.textContent).toBe('Datos'))
  })

  it('No se pudo cargar', async () => {
    await boot()
    addPolera()
    await vi.waitFor(() => expect(requests).toHaveLength(1))
    fail()
    await new Promise((resolve) => setTimeout(resolve, 20))
    // Un fallo en segundo plano no se avisa.
    expect(text()).not.toContain('No pudimos cargar el pago')
    button('Continuar').click()
    await vi.waitFor(() => expect(requests).toHaveLength(2))
    fail(1)
    await vi.waitFor(() => expect(text()).toContain('No pudimos cargar el pago. Revisa tu conexión.'))
    expect(button('Reintentar').disabled).toBe(false)
    // El paso Carrito sigue funcionando.
    button('Aumentar cantidad de Polera negra').click()
    await vi.waitFor(() => expect(shadow().querySelector('.oc-qty')?.textContent).toBe('2'))
    expect(text()).toContain('No pudimos cargar el pago')
  })

  it('Reintentar', async () => {
    await boot()
    addPolera()
    await vi.waitFor(() => expect(requests).toHaveLength(1))
    button('Continuar').click()
    fail()
    await vi.waitFor(() => expect(button('Reintentar')).toBeTruthy())
    button('Reintentar').click()
    await vi.waitFor(() => expect(requests).toHaveLength(2))
    finish(1)
    await vi.waitFor(() => expect(shadow().querySelector('h2.oc-step-title')?.textContent).toBe('Datos'))
    expect(text()).not.toContain('No pudimos cargar el pago')
  })

  it('Vuelta con pago aprobado', async () => {
    window.history.replaceState({}, '', `/?opencarrito_order=${token}`)
    await boot()
    // Sin que el comprador haga nada, el panel está abierto y se pidió el checkout.
    expect(requests).toHaveLength(1)
    await vi.waitFor(() => expect(text()).toContain('Cargando…'))
    expect(shadow().querySelector('[role="dialog"]')).toBeTruthy()
    finish()
    await vi.waitFor(() => expect(text()).toContain('¡Gracias por tu compra!'))
    expect(text()).not.toContain('Cargando…')
    expect(shadow().querySelector('[role="dialog"]')?.getAttribute('aria-label')).toBe('Resultado')
  })

  it('Vuelta sin red', async () => {
    window.history.replaceState({}, '', `/?opencarrito_order=${token}`)
    await boot()
    fail()
    await vi.waitFor(() => expect(text()).toContain('No pudimos cargar el pago. Revisa tu conexión.'))
    button('Reintentar').click()
    await vi.waitFor(() => expect(requests).toHaveLength(2))
    finish(1)
    await vi.waitFor(() => expect(text()).toContain('¡Gracias por tu compra!'))
  })

  it('Misma versión', async () => {
    await boot()
    addPolera()
    await vi.waitFor(() => expect(requests).toHaveLength(1))
    button('Continuar').click()
    finish(0, realModule(CHECKOUT_CONTRACT))
    await vi.waitFor(() => expect(shadow().querySelector('h2.oc-step-title')?.textContent).toBe('Datos'))
    expect(text()).not.toContain('versión nueva')
  })

  it('Versión distinta', async () => {
    await boot()
    addPolera()
    await vi.waitFor(() => expect(requests).toHaveLength(1))
    button('Continuar').click()
    const mount = vi.fn()
    finish(0, { contract: CHECKOUT_CONTRACT + 1, mount })
    await vi.waitFor(() =>
      expect(text()).toContain('Hay una versión nueva del carrito. Recarga la página para continuar.'),
    )
    expect(mount).not.toHaveBeenCalled()
    button('Recargar').click()
    expect(reload).toHaveBeenCalledTimes(1)
    // El carrito vive en localStorage: sobrevive a la recarga.
    vi.resetModules()
    const marked = document as Document & { [HANDLE]?: { destroy(): void } }
    marked[HANDLE]?.destroy()
    delete window.Opencarrito
    document.body.innerHTML = ''
    await boot()
    const api = window.Opencarrito
    expect(api && 'cart' in api && api.cart.count()).toBe(1)
  })

  it('Contrato distinto visto por el checkout', () => {
    const host = document.createElement('div')
    const handle = mountCheckout(host, { contract: CHECKOUT_CONTRACT + 1 } as never)
    expect(host.textContent).toContain('Hay una versión nueva del carrito. Recarga la página para continuar.')
    host.querySelector('button')?.click()
    expect(reload).toHaveBeenCalledTimes(1)
    handle.unmount()
    expect(host.childNodes).toHaveLength(0)
  })

  it('destroy() desmonta también el checkout', async () => {
    await boot()
    addPolera()
    await vi.waitFor(() => expect(requests).toHaveLength(1))
    finish()
    button('Continuar').click()
    await vi.waitFor(() => expect(shadow().querySelector('h2.oc-step-title')).toBeTruthy())
    const checkoutRoot = shadow().querySelector('.oc-view')?.parentElement as HTMLElement
    const observed = vi.fn()
    const observer = new MutationObserver(observed)
    observer.observe(checkoutRoot, { childList: true, subtree: true })
    const marked = document as Document & { [HANDLE]?: { destroy(): void } }
    marked[HANDLE]?.destroy()
    delete marked[HANDLE]
    await new Promise((resolve) => setTimeout(resolve, 20))
    expect(checkoutRoot.childNodes).toHaveLength(0)
    expect(document.getElementById('opencarrito-root')).toBeNull()
    observer.disconnect()
  })
})
