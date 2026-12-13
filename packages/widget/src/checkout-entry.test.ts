import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { CHECKOUT_CONTRACT } from './checkout-contract'
import { createEventBus } from './events'
import { createSessionStore } from './session'
import { createStore } from './store'

const TEST_KEY = 'pk_test_abcdefghijklmnopqrstuvwx'

function memoryStorage(): Storage {
  const data = new Map<string, string>()
  return {
    get length() {
      return data.size
    },
    clear: () => data.clear(),
    getItem: (key) => data.get(key) ?? null,
    key: (index) => [...data.keys()][index] ?? null,
    removeItem: (key) => void data.delete(key),
    setItem: (key, value) => void data.set(key, value),
  }
}

describe('opencarrito-checkout.js', () => {
  beforeEach(() => {
    delete window.__opencarritoCheckout
    vi.resetModules()
  })

  afterEach(() => {
    document.body.innerHTML = ''
    vi.unstubAllGlobals()
  })

  it('Se registra al ejecutarse con el número de contrato', async () => {
    expect(window.__opencarritoCheckout).toBeUndefined()
    await import('./checkout-entry')
    expect(window.__opencarritoCheckout?.contract).toBe(CHECKOUT_CONTRACT)
    expect(typeof window.__opencarritoCheckout?.mount).toBe('function')
    // No toca nada más de la página.
    expect(window.Opencarrito).toBeUndefined()
    expect(document.getElementById('opencarrito-root')).toBeNull()
  })

  it('Monta con el contrato, avisa lo que la entrada debe dibujar y pasa a Datos', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => ({
        ok: true,
        status: 200,
        text: async () =>
          JSON.stringify({
            store: { name: 'Tienda' },
            livemode: false,
            currency: 'CLP',
            shipping: { delivery: { enabled: false, mode: 'flat', cost: 0 }, pickup: { enabled: true, instructions: '' } },
            gateways: [{ id: 'fake', label: 'Pago simulado' }],
          }),
      })),
    )
    await import('./checkout-entry')
    const events = createEventBus()
    const store = createStore({ publicKey: TEST_KEY, events, storage: memoryStorage() })
    store.add({ id: 'polera', name: 'Polera', price: 1000 }, 1)
    const views: Array<{ step: string; cart: boolean; title: string | null; progress: string | null }> = []
    const container = document.createElement('div')
    document.body.appendChild(container)
    const handle = window.__opencarritoCheckout?.mount(container, {
      contract: CHECKOUT_CONTRACT,
      apiUrl: 'https://api.example.com',
      publicKey: TEST_KEY,
      store,
      session: createSessionStore({ publicKey: TEST_KEY, storage: memoryStorage() }),
      events,
      returnUrl: () => 'https://shop.example/',
      onChange: (view) => views.push(view),
    })
    expect(handle).toBeTruthy()
    // En el Carrito el checkout no dibuja nada.
    expect(container.childNodes).toHaveLength(0)
    handle?.start()
    await vi.waitFor(() => expect(container.querySelector('h2.oc-step-title')?.textContent).toBe('Datos'))
    expect(views.at(-1)).toMatchObject({ step: 'details', cart: false, title: 'Datos', progress: 'details' })
    handle?.unmount()
    expect(container.childNodes).toHaveLength(0)
    store.destroy()
  })
})
