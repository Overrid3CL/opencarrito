import type { Config, CreatedOrder, PaymentSession, Quote } from '@opencarrito/core'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/preact'
import { options } from 'preact'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createCheckoutRunner } from '../checkout-runner'
import { createEventBus } from '../events'
import { createClient } from '../http'
import { createSessionStore } from '../session'
import { createStore, type Store } from '../store'
import { App } from './App'
import { createTestHost } from './test-host'

options.debounceRendering = (callback) => callback()

const TEST_KEY = 'pk_test_abcdefghijklmnopqrstuvwx'
const token = 'd'.repeat(43)

const config: Config = {
  store: { name: 'Poleras Ñuñoa' },
  livemode: false,
  currency: 'CLP',
  shipping: {
    delivery: { enabled: true, cost: 3990 },
    pickup: { enabled: true, instructions: 'Retiro 10-18' },
  },
  gateways: [{ id: 'fake', label: 'Pago simulado' }],
}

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

function jsonResponse(status: number, body: unknown) {
  return { ok: status >= 200 && status < 300, status, text: async () => JSON.stringify(body) }
}

const items = [
  { id: 'polera-negra', name: 'Polera negra', unit_price: 12990, quantity: 2, options: [], total: 25980 },
]

const plain: Quote = {
  currency: 'CLP',
  subtotal: 25980,
  discount_total: 0,
  shipping_total: 3990,
  total: 29970,
  tax_included: 4786,
  items,
  coupon: null,
}

// El servidor de mentira: VERANO10 aplica 10 %, MINIMO pide compra mínima, el resto no existe.
function quoteFor(code: string | undefined): Quote {
  if (!code) return plain
  if (code === 'VERANO10') {
    return {
      ...plain,
      discount_total: 2598,
      total: 27372,
      tax_included: 4370,
      coupon: { code, applied: true },
    }
  }
  if (code === 'MINIMO') {
    return { ...plain, coupon: { code, applied: false, reason: 'min_subtotal', min_subtotal: 30000 } }
  }
  return { ...plain, coupon: { code, applied: false, reason: 'invalid' } }
}

const created: CreatedOrder = {
  ...quoteFor('VERANO10'),
  token,
  number: 7,
  status: 'pending_payment',
  livemode: false,
  shipping_method: 'delivery',
  created_at: '2026-01-01T00:00:00Z',
  expires_at: '2026-01-01T01:00:00Z',
}

const payment: PaymentSession = {
  payment_id: '11111111-1111-1111-1111-111111111111',
  redirect_url: 'https://pay.example/go',
}

describe('Cupón en el Resumen', () => {
  const stores: Store[] = []
  const runners: Array<{ destroy(): void }> = []
  const hosts: Array<{ destroy(): void }> = []

  afterEach(() => {
    cleanup()
    for (const host of hosts) host.destroy()
    for (const runner of runners) runner.destroy()
    for (const store of stores) store.destroy()
    runners.length = 0
    hosts.length = 0
    stores.length = 0
    document.body.innerHTML = ''
    vi.unstubAllGlobals()
  })

  type Calls = { quotes: Array<Record<string, unknown>>; orders: Array<Record<string, unknown>> }

  function server(orderReply?: () => ReturnType<typeof jsonResponse>) {
    const calls: Calls = { quotes: [], orders: [] }
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      const body = init?.body ? JSON.parse(String(init.body)) : {}
      if (url.endsWith('/config')) return jsonResponse(200, config)
      if (url.endsWith('/quotes')) {
        calls.quotes.push(body)
        return jsonResponse(200, quoteFor(body.coupon))
      }
      if (url.endsWith('/orders') && init?.method === 'POST') {
        calls.orders.push(body)
        return orderReply ? orderReply() : jsonResponse(201, created)
      }
      if (url.includes('/payments')) return jsonResponse(201, payment)
      return jsonResponse(404, { error: { code: 'not_found' } })
    })
    return { calls, fetchMock }
  }

  async function boot(fetchMock: unknown, session = createSessionStore({ publicKey: TEST_KEY, storage: memoryStorage() })) {
    vi.stubGlobal('fetch', fetchMock as typeof fetch)
    const events = createEventBus()
    const store = createStore({
      publicKey: TEST_KEY,
      events,
      storage: memoryStorage(),
      onStartCheckout() {
        runner.dispatch({ type: 'START_CHECKOUT' })
      },
    })
    const runner = createCheckoutRunner({
      store,
      session,
      client: createClient('https://api.example.com', TEST_KEY),
      events,
      returnUrl: () => 'https://shop.example/',
      navigate: vi.fn(),
    })
    stores.push(store)
    runners.push(runner)
    const checkout = createTestHost({ store, session, events, runner })
    hosts.push(checkout)
    render(<App store={store} testMode={false} checkout={checkout} />)
    store.add({ id: 'polera-negra', name: 'Polera negra', price: 12990 }, 2, { open: true })
    await checkout.preload()
    return { runner, session }
  }

  async function toReview() {
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    await waitFor(() => screen.getByLabelText('Correo'))
    fireEvent.input(screen.getByLabelText('Correo'), { target: { value: 'ana@example.com' } })
    fireEvent.input(screen.getByLabelText('Nombre'), { target: { value: 'Ana Rojas' } })
    fireEvent.input(screen.getByLabelText('Dirección'), { target: { value: 'Av. Siempre Viva 742' } })
    fireEvent.input(screen.getByLabelText('Comuna'), { target: { value: 'Ñuñoa' } })
    fireEvent.change(screen.getByLabelText('Región'), { target: { value: 'RM' } })
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    await waitFor(() => screen.getByRole('button', { name: 'Pagar $29.970' }))
  }

  async function applyCode(code: string) {
    if (!screen.queryByLabelText('Código de cupón')) {
      fireEvent.click(screen.getByRole('button', { name: '¿Tienes un cupón?' }))
    }
    fireEvent.input(screen.getByLabelText('Código de cupón'), { target: { value: code } })
    fireEvent.click(screen.getByRole('button', { name: 'Aplicar' }))
  }

  it('Aplicar', async () => {
    const { calls, fetchMock } = server()
    await boot(fetchMock)
    await toReview()
    expect(screen.queryByLabelText('Código de cupón')).toBeNull()
    await applyCode('verano10')
    await waitFor(() => screen.getByRole('button', { name: 'Pagar $27.372' }))
    expect(screen.getByText('Descuento (VERANO10)')).toBeTruthy()
    expect(screen.getByText(/−\$2\.598/)).toBeTruthy()
    expect(screen.getByText('$27.372')).toBeTruthy()
    expect(calls.quotes.at(-1)?.coupon).toBe('VERANO10')
  })

  it('Código inválido', async () => {
    const { fetchMock } = server()
    await boot(fetchMock)
    await toReview()
    await applyCode('NOEXISTE')
    await waitFor(() => screen.getByText('El cupón no es válido o ya no está disponible'))
    expect(screen.getByRole('button', { name: 'Pagar $29.970' })).toBeTruthy()
    expect(screen.queryByText(/Descuento/)).toBeNull()
  })

  it('Compra mínima', async () => {
    const { fetchMock } = server()
    await boot(fetchMock)
    await toReview()
    await applyCode('MINIMO')
    await waitFor(() => screen.getByText('Este cupón requiere una compra mínima de $30.000'))
    expect(screen.getByRole('button', { name: 'Pagar $29.970' })).toBeTruthy()
  })

  it('Quitar', async () => {
    const { calls, fetchMock } = server()
    await boot(fetchMock)
    await toReview()
    await applyCode('VERANO10')
    await waitFor(() => screen.getByRole('button', { name: 'Pagar $27.372' }))
    fireEvent.click(screen.getByRole('button', { name: 'Quitar' }))
    await waitFor(() => screen.getByRole('button', { name: 'Pagar $29.970' }))
    expect(screen.queryByText(/Descuento/)).toBeNull()
    expect(calls.quotes.at(-1)).not.toHaveProperty('coupon')
  })

  it('Pagar con cupón', async () => {
    const { calls, fetchMock } = server()
    await boot(fetchMock)
    await toReview()
    await applyCode('verano10')
    await waitFor(() => screen.getByRole('button', { name: 'Pagar $27.372' }))
    fireEvent.click(screen.getByRole('button', { name: 'Pagar $27.372' }))
    await waitFor(() => expect(calls.orders).toHaveLength(1))
    expect(calls.orders[0]?.coupon).toBe('VERANO10')
    expect(calls.orders[0]?.expected_total).toBe(27372)
  })

  it('El cupón se agotó entre medio', async () => {
    const { calls, fetchMock } = server(() =>
      jsonResponse(422, {
        error: { code: 'coupon_invalid', message: 'El cupón no es válido', reason: 'invalid' },
      }),
    )
    await boot(fetchMock)
    await toReview()
    await applyCode('VERANO10')
    await waitFor(() => screen.getByRole('button', { name: 'Pagar $27.372' }))
    fireEvent.click(screen.getByRole('button', { name: 'Pagar $27.372' }))
    await waitFor(() => screen.getByText('El cupón no es válido o ya no está disponible'))
    await waitFor(() => screen.getByRole('button', { name: 'Pagar $29.970' }))
    expect(screen.queryByText('Descuento (VERANO10)')).toBeNull()
    expect(calls.quotes.at(-1)).not.toHaveProperty('coupon')
  })
})
