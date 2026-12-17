import type { Config, CreatedOrder, PaymentSession } from '@opencarrito/core'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createCheckoutRunner } from './checkout-runner'
import { createEventBus } from './events'
import type { ApiResult, PublicApiClient } from './http'
import { createSessionStore } from './session'
import { createStore } from './store'

const TEST_KEY = 'pk_test_abcdefghijklmnopqrstuvwx'
const token = 'a'.repeat(43)

const config: Config = {
  store: { name: 'Poleras Ñuñoa' },
  livemode: false,
  currency: 'CLP',
  shipping: {
    delivery: { enabled: true, mode: 'flat', cost: 3990 },
    pickup: { enabled: true, instructions: 'Retiro' },
  },
  gateways: [{ id: 'fake', label: 'Pago simulado' }],
}

function memoryStorage(): Storage {
  const data = new Map<string, string>()
  return {
    get length() {
      return data.size
    },
    clear() {
      data.clear()
    },
    getItem(key) {
      return data.get(key) ?? null
    },
    key(index) {
      return [...data.keys()][index] ?? null
    },
    removeItem(key) {
      data.delete(key)
    },
    setItem(key, value) {
      data.set(key, value)
    },
  }
}

function ok<T>(data: T, status = 200): ApiResult<T> {
  return { ok: true, status, data }
}

async function waitForQuote(runner: ReturnType<typeof createCheckoutRunner>) {
  for (let i = 0; i < 20; i++) {
    if (runner.getState().quoteStatus === 'ready') return
    await Promise.resolve()
  }
  throw new Error(`quoteStatus=${runner.getState().quoteStatus}`)
}

describe('checkout-runner', () => {
  const runners: Array<{ destroy(): void }> = []

  afterEach(() => {
    for (const runner of runners) runner.destroy()
    runners.length = 0
    vi.useRealTimers()
  })

  it('ejecuta fetchConfig y avanza a details', async () => {
    const client: PublicApiClient = {
      getConfig: vi.fn(async () => ok(config)),
      createQuote: vi.fn(),
      createOrder: vi.fn(),
      getOrder: vi.fn(),
      createPayment: vi.fn(),
    }
    const events = createEventBus()
    const store = createStore({ publicKey: TEST_KEY, events, storage: memoryStorage() })
    store.add({ id: 'polera-negra', name: 'Polera negra', price: 12990 }, 2)
    const session = createSessionStore({ publicKey: TEST_KEY, storage: memoryStorage() })
    const runner = createCheckoutRunner({
      store,
      session,
      client,
      events,
      returnUrl: () => 'https://shop.example/',
    })
    runners.push(runner, store)

    runner.dispatch({ type: 'START_CHECKOUT' })
    expect(runner.getState().step).toBe('loading-config')
    await Promise.resolve()
    await Promise.resolve()
    expect(client.getConfig).toHaveBeenCalled()
    expect(runner.getState().step).toBe('details')
  })

  // Escenario «No quedan en el navegador»: los datos de factura solo van a la sesión del checkout.
  it('Los datos de factura se guardan en sessionStorage y no en localStorage', async () => {
    const client: PublicApiClient = {
      getConfig: vi.fn(async () => ok({ ...config, invoice: { enabled: true } })),
      createQuote: vi.fn(async () => new Promise<never>(() => {})),
      createOrder: vi.fn(),
      getOrder: vi.fn(),
      createPayment: vi.fn(),
    }
    const events = createEventBus()
    const local = memoryStorage()
    const sessionStorage = memoryStorage()
    const store = createStore({ publicKey: TEST_KEY, events, storage: local })
    store.add({ id: 'polera-negra', name: 'Polera negra', price: 12990 }, 1)
    const session = createSessionStore({ publicKey: TEST_KEY, storage: sessionStorage })
    const runner = createCheckoutRunner({
      store,
      session,
      client,
      events,
      returnUrl: () => 'https://shop.example/',
    })
    runners.push(runner, store)
    runner.dispatch({ type: 'START_CHECKOUT' })
    await Promise.resolve()
    await Promise.resolve()
    const invoice = {
      requested: true,
      businessName: 'Comercial Andes SpA',
      rut: '76.543.210-3',
      activity: 'Comercio',
      line1: 'Av. 1',
      region: 'RM',
      comuna: 'Providencia',
    }
    runner.dispatch({ type: 'SET_INVOICE', invoice })
    runner.dispatch({ type: 'SET_SHIPPING', shipping: { method: 'pickup' } })
    runner.dispatch({
      type: 'SET_CUSTOMER',
      customer: { email: 'ana@example.com', name: 'Ana Rojas', phone: '', rut: '' },
    })
    runner.dispatch({ type: 'DETAILS_CONTINUE' })
    expect(runner.getState().step).toBe('review')
    expect(session.read().invoice).toEqual(invoice)
    expect([...Array(local.length).keys()].map((i) => local.getItem(local.key(i) as string)).join('')).not.toContain(
      'Comercial Andes',
    )
  })

  it('Compra normal: createOrder + createPayment + navigate + emit', async () => {
    const order: CreatedOrder = {
      token,
      number: 12,
      status: 'pending_payment',
      livemode: false,
      currency: 'CLP',
      subtotal: 25980,
      discount_total: 0,
      shipping_total: 3990,
      total: 29970,
      tax_included: 4786,
      items: [
        {
          id: 'polera-negra',
          name: 'Polera negra',
          unit_price: 12990,
          quantity: 2,
          total: 25980,
        },
      ],
      shipping_method: 'delivery',
      created_at: '2026-01-01T00:00:00Z',
      expires_at: '2026-01-01T01:00:00Z',
    }
    const sessionPayment: PaymentSession = {
      payment_id: '11111111-1111-1111-1111-111111111111',
      redirect_url: 'https://pay.example/go',
    }
    const client: PublicApiClient = {
      getConfig: vi.fn(async () => ok(config)),
      createQuote: vi.fn(async () => ok({ currency: 'CLP', subtotal: 25980, discount_total: 0, shipping_total: 3990, total: 29970, tax_included: 4786, items: order.items }, 200)),
      createOrder: vi.fn(async () => ok(order, 201)),
      getOrder: vi.fn(),
      createPayment: vi.fn(async () => ok(sessionPayment, 201)),
    }
    const events = createEventBus()
    const created: unknown[] = []
    events.on('order.created', (payload) => created.push(payload))
    const store = createStore({ publicKey: TEST_KEY, events, storage: memoryStorage() })
    store.add({ id: 'polera-negra', name: 'Polera negra', price: 12990 }, 2)
    const session = createSessionStore({ publicKey: TEST_KEY, storage: memoryStorage() })
    const navigate = vi.fn()
    const runner = createCheckoutRunner({
      store,
      session,
      client,
      events,
      returnUrl: () => 'https://shop.example/',
      navigate,
    })
    runners.push(runner, store)

    runner.dispatch({ type: 'START_CHECKOUT' })
    await Promise.resolve()
    await Promise.resolve()
    runner.dispatch({
      type: 'SET_CUSTOMER',
      customer: { email: 'ana@example.com', name: 'Ana', phone: '', rut: '' },
    })
    runner.dispatch({
      type: 'SET_SHIPPING',
      shipping: {
        method: 'delivery',
        line1: 'Av. 1',
        line2: '',
        comuna: 'Ñuñoa',
        region: 'RM',
      },
    })
    runner.dispatch({ type: 'DETAILS_CONTINUE' })
    await Promise.resolve()
    await Promise.resolve()
    await waitForQuote(runner)
    runner.dispatch({ type: 'PAY', returnUrl: 'https://shop.example/' })
    await Promise.resolve()
    await Promise.resolve()
    await Promise.resolve()
    await Promise.resolve()

    expect(client.createQuote).toHaveBeenCalled()
    expect(client.createOrder).toHaveBeenCalled()
    expect(client.createPayment).toHaveBeenCalledWith(token, 'fake', 'https://shop.example/')
    expect(created).toEqual([{ number: 12, total: 29970 }])
    expect(navigate).toHaveBeenCalledWith('https://pay.example/go')
    expect(runner.getState().step).toBe('redirecting')
  })

  it('espera y reanuda efectos wait', async () => {
    vi.useFakeTimers()
    const client: PublicApiClient = {
      getConfig: vi.fn(),
      createQuote: vi.fn(),
      createOrder: vi.fn(),
      getOrder: vi.fn(async () =>
        ok({
          number: 1,
          status: 'pending_payment',
          livemode: false,
          currency: 'CLP',
          subtotal: 1000,
          discount_total: 0,
          shipping_total: 0,
          total: 1000,
          tax_included: 0,
          items: [],
          shipping_method: 'pickup',
          last_payment_status: 'pending',
          created_at: '2026-01-01T00:00:00Z',
          expires_at: '2026-01-01T01:00:00Z',
        }),
      ),
      createPayment: vi.fn(),
    }
    const events = createEventBus()
    const store = createStore({ publicKey: TEST_KEY, events, storage: memoryStorage() })
    const session = createSessionStore({ publicKey: TEST_KEY, storage: memoryStorage() })
    const runner = createCheckoutRunner({
      store,
      session,
      client,
      events,
      returnUrl: () => 'https://shop.example/',
    })
    runners.push(runner, store)

    runner.dispatch({ type: 'LOAD_RESULT', token })
    await Promise.resolve()
    expect(runner.getState().step).toBe('result-pending')
    expect(client.getOrder).toHaveBeenCalledTimes(1)
    await vi.advanceTimersByTimeAsync(3000)
    await Promise.resolve()
    expect(client.getOrder).toHaveBeenCalledTimes(2)
  })
})
