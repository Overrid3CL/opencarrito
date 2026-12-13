import type { Config, CreatedOrder, Order, PaymentSession, Quote } from '@opencarrito/core'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/preact'
import { options } from 'preact'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createCheckoutRunner } from '../checkout-runner'
import { createEventBus } from '../events'
import { createClient } from '../http'
import { createSessionStore } from '../session'
import { createStore, type Store } from '../store'
import { App } from './App'
import { chooseAddress, createTestHost, withComunas } from './test-host'

options.debounceRendering = (callback) => callback()

const TEST_KEY = 'pk_test_abcdefghijklmnopqrstuvwx'
const token = 'c'.repeat(43)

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

const configNoGateways: Config = { ...config, gateways: [] }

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


function quoteResponse(init?: RequestInit) {
  const body = init?.body ? JSON.parse(String(init.body)) : {}
  if (body?.shipping?.method === 'pickup') return jsonResponse(200, quotePickup)
  return jsonResponse(200, quote)
}

function jsonResponse(status: number, body: unknown) {
  return {
    ok: status >= 200 && status < 300,
    status,
    text: async () => JSON.stringify(body),
  }
}

const quote: Quote = {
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
      options: [],
      total: 25980,
    },
  ],
}

const quotePickup: Quote = {
  ...quote,
  shipping_total: 0,
  total: 25980,
  tax_included: 4147,
}

const created: CreatedOrder = {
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
      options: [],
      total: 25980,
    },
  ],
  shipping_method: 'delivery',
  created_at: '2026-01-01T00:00:00Z',
  expires_at: '2026-01-01T01:00:00Z',
}

const payment: PaymentSession = {
  payment_id: '11111111-1111-1111-1111-111111111111',
  redirect_url: 'https://pay.example/go',
}

describe('Checkout UI', () => {
  const stores: Store[] = []
  const runners: Array<{ destroy(): void }> = []
  const hosts: Array<{ destroy(): void }> = []
  let comunasCalls: () => number = () => 0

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
    vi.useRealTimers()
  })

  async function boot(fetchImpl?: typeof fetch) {
    if (fetchImpl) {
      const wrapped = withComunas(fetchImpl)
      comunasCalls = wrapped.calls
      vi.stubGlobal('fetch', wrapped.fetch)
    }
    const events = createEventBus()
    const store = createStore({
      publicKey: TEST_KEY,
      events,
      storage: memoryStorage(),
      onStartCheckout() {
        runner.dispatch({ type: 'START_CHECKOUT' })
      },
    })
    const session = createSessionStore({ publicKey: TEST_KEY, storage: memoryStorage() })
    const client = createClient('https://api.example.com', TEST_KEY)
    const navigate = vi.fn()
    const runner = createCheckoutRunner({
      store,
      session,
      client,
      events,
      returnUrl: () => 'https://shop.example/',
      navigate,
    })
    stores.push(store)
    runners.push(runner)
    const checkout = createTestHost({ store, session, events, runner })
    hosts.push(checkout)
    render(<App store={store} testMode={false} checkout={checkout} />)
    store.add({ id: 'polera-negra', name: 'Polera negra', price: 12990 }, 2, { open: true })
    // El checkout se carga bajo demanda: las pruebas esperan a que esté montado.
    await checkout.preload()
    return { store, runner, events, navigate, session }
  }

  async function fillDetailsAndContinue() {
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    await waitFor(() => screen.getByLabelText('Correo'))
    fireEvent.input(screen.getByLabelText('Correo'), { target: { value: 'ana@example.com' } })
    fireEvent.input(screen.getByLabelText('Nombre'), { target: { value: 'Ana Rojas' } })
    fireEvent.input(screen.getByLabelText('Dirección'), {
      target: { value: 'Av. Siempre Viva 742' },
    })
    await chooseAddress('RM', 'Ñuñoa')
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    await waitFor(() => screen.getByRole('button', { name: /Pagar/ }))
  }

  it('Dominio no autorizado', async () => {
    const error = vi.spyOn(console, 'error').mockImplementation(() => {})
    await boot(
      vi.fn(async () =>
        jsonResponse(403, {
          error: { code: 'origin_not_allowed', message: 'Origen no permitido' },
        }),
      ) as unknown as typeof fetch,
    )
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    await waitFor(() =>
      screen.getByRole('heading', { name: 'Esta tienda no está disponible en este momento' }),
    )
    expect(error).toHaveBeenCalledWith('[opencarrito] origin_not_allowed', 'Origen no permitido')
    error.mockRestore()
  })

  it('Despacho por zona: comuna sin despacho vuelve a Datos y cambiar de comuna cotiza de nuevo', async () => {
    const zonesConfig: Config = {
      ...config,
      shipping: {
        delivery: { enabled: true, mode: 'zones', cost: null },
        pickup: { enabled: true, instructions: 'Retiro 10-18' },
      },
    }
    const bodies: Array<{ shipping: { address?: { region: string; comuna: string } } }> = []
    await boot(
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        if (String(input).endsWith('/quotes') && init?.method === 'POST') {
          const body = JSON.parse(String(init.body))
          bodies.push(body)
          if (body.shipping.address?.comuna === 'Ñuñoa') {
            return jsonResponse(422, {
              error: { code: 'shipping_destination_unavailable', message: 'Sin despacho', reason: 'no_zone' },
            })
          }
          return jsonResponse(200, quote)
        }
        return jsonResponse(200, zonesConfig)
      }) as unknown as typeof fetch,
    )
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    await waitFor(() => screen.getByLabelText('Correo'))
    expect(screen.getByText('Despacho a domicilio (se calcula según tu comuna)')).toBeTruthy()
    fireEvent.input(screen.getByLabelText('Correo'), { target: { value: 'ana@example.com' } })
    fireEvent.input(screen.getByLabelText('Nombre'), { target: { value: 'Ana Rojas' } })
    fireEvent.input(screen.getByLabelText('Dirección'), { target: { value: 'Av. Siempre Viva 742' } })
    await chooseAddress('RM', 'Ñuñoa')
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    await waitFor(() => screen.getByText('No hacemos despacho a esta comuna'))
    expect(bodies).toHaveLength(1)
    expect(bodies[0]?.shipping.address).toEqual({ region: 'RM', comuna: 'Ñuñoa' })

    await chooseAddress('RM', 'Providencia')
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    await waitFor(() => screen.getByRole('button', { name: /Pagar/ }))
    expect(bodies).toHaveLength(2)
    expect(bodies[1]?.shipping.address).toEqual({ region: 'RM', comuna: 'Providencia' })
    expect(screen.getByText('$3.990')).toBeTruthy()
  })

  it('Despacho por zona: pedido demasiado pesado muestra su mensaje bajo la comuna', async () => {
    const zonesConfig: Config = {
      ...config,
      shipping: { ...config.shipping, delivery: { enabled: true, mode: 'zones', cost: null } },
    }
    await boot(
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        if (String(input).endsWith('/quotes') && init?.method === 'POST') {
          return jsonResponse(422, {
            error: { code: 'shipping_destination_unavailable', message: 'Pesado', reason: 'too_heavy' },
          })
        }
        return jsonResponse(200, zonesConfig)
      }) as unknown as typeof fetch,
    )
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    await waitFor(() => screen.getByLabelText('Correo'))
    fireEvent.input(screen.getByLabelText('Correo'), { target: { value: 'ana@example.com' } })
    fireEvent.input(screen.getByLabelText('Nombre'), { target: { value: 'Ana Rojas' } })
    fireEvent.input(screen.getByLabelText('Dirección'), { target: { value: 'Av. Siempre Viva 742' } })
    await chooseAddress('RM', 'Ñuñoa')
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    await waitFor(() =>
      screen.getByText('Tu pedido supera el peso máximo para despacho a esta comuna'),
    )
  })

  it('Sin medios de pago', async () => {
    await boot(
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        if (String(input).endsWith('/quotes') && init?.method === 'POST') return quoteResponse(init)
        return jsonResponse(200, configNoGateways)
      }) as unknown as typeof fetch,
    )
    await fillDetailsAndContinue()
    expect(screen.getByText('Esta tienda aún no tiene medios de pago habilitados')).toBeTruthy()
    expect((screen.getByRole('button', { name: /Pagar/ }) as HTMLButtonElement).disabled).toBe(true)
  })

  it('Cotización al llegar al Resumen', async () => {
    const bodies: unknown[] = []
    await boot(
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input)
        if (url.endsWith('/quotes') && init?.method === 'POST') {
          bodies.push(JSON.parse(String(init.body)))
          return quoteResponse(init)
        }
        return jsonResponse(200, config)
      }) as unknown as typeof fetch,
    )
    await fillDetailsAndContinue()
    expect(bodies).toEqual([{ items: [{ id: 'polera-negra', quantity: 2 }], shipping: { method: 'delivery', address: { region: 'RM', comuna: 'Ñuñoa' } } }])
    expect(screen.getByText('$25.980')).toBeTruthy()
    expect(screen.getByText('$3.990')).toBeTruthy()
    expect(screen.getByText('$29.970')).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Pagar $29.970' })).toBeTruthy()
  })

  it('Total con despacho', async () => {
    await boot(
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input)
        if (url.endsWith('/quotes') && init?.method === 'POST') return quoteResponse(init)
        return jsonResponse(200, config)
      }) as unknown as typeof fetch,
    )
    await fillDetailsAndContinue()
    expect(screen.getByText('$25.980')).toBeTruthy()
    expect(screen.getByText('$3.990')).toBeTruthy()
    expect(screen.getByText('$29.970')).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Pagar $29.970' })).toBeTruthy()
  })

  it('Mientras se calcula', async () => {
    let release!: () => void
    const gate = new Promise<void>((resolve) => {
      release = resolve
    })
    await boot(
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input)
        if (url.endsWith('/quotes') && init?.method === 'POST') {
          await gate
          return quoteResponse(init)
        }
        return jsonResponse(200, config)
      }) as unknown as typeof fetch,
    )
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    await waitFor(() => screen.getByLabelText('Correo'))
    fireEvent.input(screen.getByLabelText('Correo'), { target: { value: 'ana@example.com' } })
    fireEvent.input(screen.getByLabelText('Nombre'), { target: { value: 'Ana Rojas' } })
    fireEvent.input(screen.getByLabelText('Dirección'), { target: { value: 'Av. 1' } })
    await chooseAddress('RM', 'Ñuñoa')
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    await waitFor(() => {
      const button = screen.getByRole('button', { name: 'Calculando el total…' }) as HTMLButtonElement
      expect(button.disabled).toBe(true)
    })
    release()
    await waitFor(() => screen.getByRole('button', { name: 'Pagar $29.970' }))
  })

  it('La cotización falla por red', async () => {
    await boot(
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input)
        if (url.endsWith('/config')) return jsonResponse(200, config)
        if (url.endsWith('/quotes') && init?.method === 'POST') throw new TypeError('Failed to fetch')
        return jsonResponse(404, { error: { code: 'not_found' } })
      }) as unknown as typeof fetch,
    )
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    await waitFor(() => screen.getByLabelText('Correo'))
    fireEvent.input(screen.getByLabelText('Correo'), { target: { value: 'ana@example.com' } })
    fireEvent.input(screen.getByLabelText('Nombre'), { target: { value: 'Ana Rojas' } })
    fireEvent.input(screen.getByLabelText('Dirección'), { target: { value: 'Av. 1' } })
    await chooseAddress('RM', 'Ñuñoa')
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    await waitFor(() => screen.getByText('No pudimos calcular el total. Revisa tu conexión.'))
    expect(screen.getByRole('button', { name: 'Reintentar' })).toBeTruthy()
    // Sin cotización no hay precios ni totales: solo qué se compra y cuántos.
    expect(screen.getByText('Polera negra')).toBeTruthy()
    expect(screen.getByText('Cantidad: 2')).toBeTruthy()
    expect(screen.queryByText(/\$/)).toBeNull()
    expect(screen.queryByText('Subtotal')).toBeNull()
    expect(screen.queryByText('Envío')).toBeNull()
  })

  it('El carrito cambia en el Resumen: se cotiza de nuevo', async () => {
    const bodies: Array<{ items: Array<{ id: string }> }> = []
    const bigger: Quote = {
      ...quote,
      subtotal: 31970,
      total: 35960,
      items: [
        ...quote.items,
        { id: 'gorro', name: 'Gorro', unit_price: 5990, quantity: 1, options: [], total: 5990 },
      ],
    }
    const { store } = await boot(
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input)
        if (url.endsWith('/quotes') && init?.method === 'POST') {
          const body = JSON.parse(String(init.body))
          bodies.push(body)
          return jsonResponse(200, body.items.length === 2 ? bigger : quote)
        }
        return jsonResponse(200, config)
      }) as unknown as typeof fetch,
    )
    await fillDetailsAndContinue()
    expect(screen.getByRole('button', { name: 'Pagar $29.970' })).toBeTruthy()
    store.add({ id: 'gorro', name: 'Gorro', price: 5990 }, 1)
    await waitFor(() => screen.getByRole('button', { name: 'Pagar $35.960' }))
    expect(bodies).toHaveLength(2)
    expect(screen.getByText('Gorro')).toBeTruthy()
    expect(screen.queryByText('$29.970')).toBeNull()
  })

  it('El carrito se vacía en el Resumen: vuelve al carrito', async () => {
    const { store } = await boot(
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        if (String(input).endsWith('/quotes') && init?.method === 'POST') return quoteResponse(init)
        return jsonResponse(200, config)
      }) as unknown as typeof fetch,
    )
    await fillDetailsAndContinue()
    store.clear()
    await waitFor(() => screen.getByText('Tu carrito está vacío'))
  })

  it('Precio local distinto del catálogo', async () => {
    const { store } = await boot(
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input)
        if (url.endsWith('/quotes') && init?.method === 'POST') return quoteResponse(init)
        return jsonResponse(200, config)
      }) as unknown as typeof fetch,
    )
    store.remove('polera-negra')
    store.add({ id: 'polera-negra', name: 'Polera negra', price: 1 }, 2, { open: true })
    await fillDetailsAndContinue()
    expect(screen.getByText(/\$12\.990/)).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Pagar $29.970' })).toBeTruthy()
    expect(screen.queryByText('Los precios cambiaron')).toBeNull()
  })

  it('Total con retiro', async () => {
    await boot(
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input)
        if (url.endsWith('/quotes') && init?.method === 'POST') return quoteResponse(init)
        return jsonResponse(200, config)
      }) as unknown as typeof fetch,
    )
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    await waitFor(() => screen.getByText('Retiro en tienda (gratis)'))
    fireEvent.click(screen.getByLabelText('Retiro en tienda (gratis)'))
    fireEvent.input(screen.getByLabelText('Correo'), { target: { value: 'ana@example.com' } })
    fireEvent.input(screen.getByLabelText('Nombre'), { target: { value: 'Ana Rojas' } })
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    await waitFor(() => screen.getByRole('button', { name: 'Pagar $25.980' }))
    expect(screen.getByText('Gratis')).toBeTruthy()
  })

  it('Compra normal', async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      if (url.endsWith('/config')) return jsonResponse(200, config)
      if (url.endsWith('/quotes') && init?.method === 'POST') return quoteResponse(init)
      if (url.endsWith('/orders') && init?.method === 'POST') {
        const body = JSON.parse(String(init.body))
        expect(body.items).toEqual([{ id: 'polera-negra', quantity: 2 }])
        expect(body.expected_total).toBe(29970)
        expect(JSON.stringify(body.items)).not.toMatch(/price/)
        return jsonResponse(201, created)
      }
      if (url.includes('/payments')) return jsonResponse(201, payment)
      return jsonResponse(404, { error: { code: 'not_found' } })
    })
    const { events, navigate } = await boot(fetchMock as unknown as typeof fetch)
    const createdEvents: unknown[] = []
    events.on('order.created', (payload) => createdEvents.push(payload))
    await fillDetailsAndContinue()
    fireEvent.click(screen.getByRole('button', { name: 'Pagar $29.970' }))
    await waitFor(() => expect(navigate).toHaveBeenCalledWith('https://pay.example/go'))
    expect(createdEvents).toEqual([{ number: 12, total: 29970 }])
    expect(JSON.stringify(createdEvents[0])).not.toContain(token)
  })

  it('Doble clic', async () => {
    let orderCalls = 0
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      if (url.endsWith('/config')) return jsonResponse(200, config)
      if (url.endsWith('/quotes') && init?.method === 'POST') return quoteResponse(init)
      if (url.endsWith('/orders') && init?.method === 'POST') {
        orderCalls++
        await new Promise((resolve) => setTimeout(resolve, 50))
        return jsonResponse(201, created)
      }
      if (url.includes('/payments')) {
        await new Promise((resolve) => setTimeout(resolve, 50))
        return jsonResponse(201, payment)
      }
      return jsonResponse(404, { error: { code: 'not_found' } })
    })
    await boot(fetchMock as unknown as typeof fetch)
    await fillDetailsAndContinue()
    const button = screen.getByRole('button', { name: 'Pagar $29.970' })
    fireEvent.click(button)
    fireEvent.click(button)
    await waitFor(() => screen.getByText('Procesando…'))
    await waitFor(() => expect(orderCalls).toBe(1))
  })

  it('Precio manipulado o desactualizado', async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      if (url.endsWith('/config')) return jsonResponse(200, config)
      if (url.endsWith('/quotes') && init?.method === 'POST') return quoteResponse(init)
      if (url.endsWith('/orders') && init?.method === 'POST') {
        return jsonResponse(409, {
          error: {
            code: 'total_changed',
            message: 'Los precios cambiaron',
            preview: {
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
                  options: [],
                  total: 25980,
                },
              ],
            },
          },
        })
      }
      return jsonResponse(404, { error: { code: 'not_found' } })
    })
    const { store, navigate } = await boot(fetchMock as unknown as typeof fetch)
    store.setQuantity('polera-negra', 2)
    // force local price to 1
    store.remove('polera-negra')
    store.add({ id: 'polera-negra', name: 'Polera negra', price: 1 }, 2)
    await fillDetailsAndContinue()
    fireEvent.click(screen.getByRole('button', { name: /Pagar/ }))
    await waitFor(() => screen.getByRole('button', { name: 'Confirmar y pagar $29.970' }))
    expect(screen.getByText('Los precios cambiaron')).toBeTruthy()
    expect(screen.getByText(/\$12\.990/)).toBeTruthy()
    expect(navigate).not.toHaveBeenCalled()
  })

  it('Confirmación', async () => {
    let expectedTotals: number[] = []
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      if (url.endsWith('/config')) return jsonResponse(200, config)
      if (url.endsWith('/quotes') && init?.method === 'POST') return quoteResponse(init)
      if (url.endsWith('/orders') && init?.method === 'POST') {
        const body = JSON.parse(String(init.body))
        expectedTotals.push(body.expected_total)
        if (expectedTotals.length === 1) {
          return jsonResponse(409, {
            error: {
              code: 'total_changed',
              preview: {
                currency: 'CLP',
                subtotal: 25980,
                discount_total: 0,
                shipping_total: 3990,
                total: 29970,
                tax_included: 4786,
                items: created.items,
              },
            },
          })
        }
        return jsonResponse(201, created)
      }
      if (url.includes('/payments')) return jsonResponse(201, payment)
      return jsonResponse(404, { error: { code: 'not_found' } })
    })
    await boot(fetchMock as unknown as typeof fetch)
    await fillDetailsAndContinue()
    fireEvent.click(screen.getByRole('button', { name: /Pagar/ }))
    await waitFor(() => screen.getByRole('button', { name: 'Confirmar y pagar $29.970' }))
    fireEvent.click(screen.getByRole('button', { name: 'Confirmar y pagar $29.970' }))
    await waitFor(() => expect(expectedTotals).toContain(29970))
    expect(expectedTotals[expectedTotals.length - 1]).toBe(29970)
  })

  it('Producto retirado y cantidad excedida', async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      if (url.endsWith('/config')) return jsonResponse(200, config)
      if (url.endsWith('/quotes') && init?.method === 'POST') return quoteResponse(init)
      if (url.endsWith('/orders') && init?.method === 'POST') {
        return jsonResponse(422, {
          error: {
            code: 'cart_invalid',
            items: [
              { id: 'gone', code: 'not_found', index: 1 },
              { id: 'polera-negra', code: 'max_quantity_exceeded', max_quantity: 5, index: 0 },
            ],
          },
        })
      }
      return jsonResponse(404, { error: { code: 'not_found' } })
    })
    const { store } = await boot(fetchMock as unknown as typeof fetch)
    store.add({ id: 'gone', name: 'Agotado', price: 1000 }, 1)
    store.setQuantity('polera-negra', 9)
    await fillDetailsAndContinue()
    fireEvent.click(screen.getByRole('button', { name: /Pagar/ }))
    await waitFor(() => screen.getByText('Ya no está disponible'))
    expect(screen.getByText('Máximo 5 unidades')).toBeTruthy()
    // El pedido no se creó: no hay cotización y el Resumen no calcula nada con datos locales.
    expect(screen.queryByText('Subtotal')).toBeNull()
    expect(screen.queryByText('Envío')).toBeNull()
    expect(screen.queryByText(/\$/)).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Actualizar carrito' }))
    await waitFor(() => screen.getByRole('button', { name: 'Continuar' }))
    expect(store.getState().cart.lines.find((line) => line.id === 'gone')).toBeUndefined()
    expect(store.getState().cart.lines.find((line) => line.id === 'polera-negra')?.quantity).toBe(5)
  })

  it('Correo rechazado', async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      if (url.endsWith('/config')) return jsonResponse(200, config)
      if (url.endsWith('/quotes') && init?.method === 'POST') return quoteResponse(init)
      if (url.endsWith('/orders') && init?.method === 'POST') {
        return jsonResponse(422, {
          error: {
            code: 'validation_failed',
            fields: { 'customer.email': 'El correo no es válido.' },
          },
        })
      }
      return jsonResponse(404, { error: { code: 'not_found' } })
    })
    await boot(fetchMock as unknown as typeof fetch)
    await fillDetailsAndContinue()
    fireEvent.click(screen.getByRole('button', { name: /Pagar/ }))
    await waitFor(() => screen.getByText('El correo no es válido.'))
    expect(screen.getByLabelText('Correo')).toBeTruthy()
  })

  it('Correo incompleto como ana@ muestra el error propio', async () => {
    await boot(
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input)
        if (url.endsWith('/quotes') && init?.method === 'POST') return quoteResponse(init)
        return jsonResponse(200, config)
      }) as unknown as typeof fetch,
    )
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    await waitFor(() => screen.getByLabelText('Correo'))
    fireEvent.input(screen.getByLabelText('Correo'), { target: { value: 'ana@' } })
    fireEvent.input(screen.getByLabelText('Nombre'), { target: { value: 'Ana Rojas' } })
    fireEvent.input(screen.getByLabelText('Dirección'), {
      target: { value: 'Av. Siempre Viva 742' },
    })
    await chooseAddress('RM', 'Ñuñoa')
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    await waitFor(() => screen.getByText('El correo no es válido'))
    expect(screen.getByLabelText('Correo')).toBeTruthy()
  })

  it('Pedido vencido', async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      if (url.endsWith('/config')) return jsonResponse(200, config)
      if (url.endsWith('/quotes') && init?.method === 'POST') return quoteResponse(init)
      if (url.endsWith('/orders') && init?.method === 'POST') return jsonResponse(201, created)
      if (url.includes('/payments')) {
        return jsonResponse(409, { error: { code: 'order_not_payable', message: 'No pagable' } })
      }
      return jsonResponse(404, { error: { code: 'not_found' } })
    })
    const { runner } = await boot(fetchMock as unknown as typeof fetch)
    await fillDetailsAndContinue()
    fireEvent.click(screen.getByRole('button', { name: /Pagar/ }))
    await waitFor(() => expect(runner.getState().pendingOrder).toBeNull())
  })

  it('La pasarela no responde', async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      if (url.endsWith('/config')) return jsonResponse(200, config)
      if (url.endsWith('/quotes') && init?.method === 'POST') return quoteResponse(init)
      if (url.endsWith('/orders') && init?.method === 'POST') return jsonResponse(201, created)
      if (url.includes('/payments')) {
        return jsonResponse(502, { error: { code: 'gateway_error' } })
      }
      return jsonResponse(404, { error: { code: 'not_found' } })
    })
    await boot(fetchMock as unknown as typeof fetch)
    await fillDetailsAndContinue()
    fireEvent.click(screen.getByRole('button', { name: /Pagar/ }))
    await waitFor(() => screen.getByText('El medio de pago no respondió'))
    expect(screen.getByRole('button', { name: 'Intentar de nuevo' })).toBeTruthy()
  })

  it('Sin conexión', async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      if (url.endsWith('/config')) return jsonResponse(200, config)
      if (url.endsWith('/quotes') && init?.method === 'POST') return quoteResponse(init)
      throw new TypeError('Failed to fetch')
    })
    const { store, runner } = await boot(fetchMock as unknown as typeof fetch)
    await fillDetailsAndContinue()
    fireEvent.click(screen.getByRole('button', { name: /Pagar/ }))
    await waitFor(() =>
      screen.getByText('No pudimos conectar. Revisa tu conexión e intenta de nuevo.'),
    )
    expect(store.getState().cart.lines).toHaveLength(1)
    expect(runner.getState().customer.email).toBe('ana@example.com')
    expect(screen.getByRole('button', { name: 'Intentar de nuevo' })).toBeTruthy()
  })

  it('Error inesperado', async () => {
    const error = vi.spyOn(console, 'error').mockImplementation(() => {})
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      if (url.endsWith('/config')) return jsonResponse(200, config)
      if (url.endsWith('/quotes') && init?.method === 'POST') return quoteResponse(init)
      if (url.endsWith('/orders') && init?.method === 'POST') return jsonResponse(500, { oops: true })
      return jsonResponse(404, { error: { code: 'not_found' } })
    })
    await boot(fetchMock as unknown as typeof fetch)
    await fillDetailsAndContinue()
    fireEvent.click(screen.getByRole('button', { name: /Pagar/ }))
    await waitFor(() =>
      screen.getByText('Algo salió mal. Intenta de nuevo en unos minutos.'),
    )
    expect(error.mock.calls.some((call) => String(call[0]).includes('[opencarrito]'))).toBe(true)
    error.mockRestore()
  })

  it('Pago aprobado', async () => {
    const order: Order = { ...created, status: 'paid', token: undefined as never }
    delete (order as { token?: string }).token
    const fetchMock = vi.fn(async () => jsonResponse(200, order))
    const { events, store, runner } = await boot(fetchMock as unknown as typeof fetch)
    const paid: unknown[] = []
    events.on('order.paid', (payload) => paid.push(payload))
    runner.dispatch({ type: 'LOAD_RESULT', token })
    await waitFor(() => screen.getByText('¡Gracias por tu compra!'))
    expect(screen.getByText('Pedido N.º 12')).toBeTruthy()
    expect(store.getState().cart.lines).toEqual([])
    expect(paid).toEqual([{ number: 12, total: 29970 }])
    expect(JSON.stringify(paid[0])).not.toContain(token)
  })

  it('Pago rechazado o anulado', async () => {
    const order: Order = {
      ...created,
      status: 'pending_payment',
      last_payment_status: 'failed',
    }
    delete (order as { token?: string }).token
    const fetchMock = vi.fn(async () => jsonResponse(200, order))
    const { events, runner } = await boot(fetchMock as unknown as typeof fetch)
    const failed: unknown[] = []
    events.on('order.failed', (payload) => failed.push(payload))
    runner.dispatch({ type: 'LOAD_RESULT', token })
    await waitFor(() => screen.getByText('El pago no se completó'))
    expect(screen.getByRole('button', { name: 'Intentar de nuevo' })).toBeTruthy()
    expect(failed).toEqual([{ number: 12, reason: 'failed' }])
  })

  it('Pago aún sin confirmar', async () => {
    vi.useFakeTimers()
    let calls = 0
    const fetchMock = vi.fn(async () => {
      calls++
      if (calls < 3) {
        return jsonResponse(200, {
          ...created,
          status: 'pending_payment',
          last_payment_status: 'pending',
        })
      }
      return jsonResponse(200, { ...created, status: 'paid' })
    })
    const { runner } = await boot(fetchMock as unknown as typeof fetch)
    runner.dispatch({ type: 'LOAD_RESULT', token })
    await waitFor(() => screen.getByText('Estamos confirmando tu pago…'))
    await vi.advanceTimersByTimeAsync(3000)
    await waitFor(() => screen.getByText('Estamos confirmando tu pago…'))
    await vi.advanceTimersByTimeAsync(3000)
    await waitFor(() => screen.getByText('¡Gracias por tu compra!'))
  })

  it('Pedido vencido en resultado', async () => {
    const fetchMock = vi.fn(async () =>
      jsonResponse(200, { ...created, status: 'expired' }),
    )
    const { runner } = await boot(fetchMock as unknown as typeof fetch)
    runner.dispatch({ type: 'LOAD_RESULT', token })
    await waitFor(() => screen.getByText('Este pedido venció'))
    expect(screen.getByRole('button', { name: 'Volver al carrito' })).toBeTruthy()
  })

  it('Volver desde el Resumen', async () => {
    await boot(
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input)
        if (url.endsWith('/quotes') && init?.method === 'POST') return quoteResponse(init)
        return jsonResponse(200, config)
      }) as unknown as typeof fetch,
    )
    await fillDetailsAndContinue()
    fireEvent.click(screen.getByRole('button', { name: 'Volver' }))
    await waitFor(() => screen.getByLabelText('Correo'))
    expect((screen.getByLabelText('Correo') as HTMLInputElement).value).toBe('ana@example.com')
  })

  it('Anuncio del paso', async () => {
    await boot(
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input)
        if (url.endsWith('/quotes') && init?.method === 'POST') return quoteResponse(init)
        return jsonResponse(200, config)
      }) as unknown as typeof fetch,
    )
    await fillDetailsAndContinue()
    const titles = screen.getAllByRole('heading', { name: 'Resumen', level: 2 })
    const focusable = titles.find((node) => node.getAttribute('tabindex') === '-1')
    expect(focusable).toBeTruthy()
    expect(document.activeElement).toBe(focusable)
  })

  it('Intentar de nuevo tras pago rechazado sin config muestra el Resumen', async () => {
    const orderFailed = {
      ...created,
      status: 'pending_payment' as const,
      last_payment_status: 'failed' as const,
    }
    delete (orderFailed as { token?: string }).token
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      if (url.includes('/orders/') && !url.includes('/payments')) return jsonResponse(200, orderFailed)
      if (url.endsWith('/config')) return jsonResponse(200, config)
      if (url.endsWith('/quotes') && init?.method === 'POST') return quoteResponse(init)
      return jsonResponse(404, { error: { code: 'not_found' } })
    })
    const { runner } = await boot(fetchMock as unknown as typeof fetch)
    expect(runner.getState().config).toBeNull()
    runner.dispatch({ type: 'LOAD_RESULT', token })
    await waitFor(() => screen.getByText('El pago no se completó'))
    fireEvent.click(screen.getByRole('button', { name: 'Intentar de nuevo' }))
    await waitFor(() => screen.getByRole('button', { name: /Pagar/ }))
    expect(screen.getByText('Polera negra')).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Pagar $29.970' })).toBeTruthy()
  })

  it('Reintento sin duplicar el pedido', async () => {
    let orderCalls = 0
    let paymentCalls = 0
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      if (url.endsWith('/config')) return jsonResponse(200, config)
      if (url.endsWith('/quotes') && init?.method === 'POST') return quoteResponse(init)
      if (url.endsWith('/orders') && init?.method === 'POST') {
        orderCalls++
        return jsonResponse(201, created)
      }
      if (url.includes('/payments')) {
        paymentCalls++
        if (paymentCalls === 1) return jsonResponse(502, { error: { code: 'gateway_error' } })
        return jsonResponse(201, payment)
      }
      return jsonResponse(404, { error: { code: 'not_found' } })
    })
    await boot(fetchMock as unknown as typeof fetch)
    await fillDetailsAndContinue()
    fireEvent.click(screen.getByRole('button', { name: /Pagar/ }))
    await waitFor(() => screen.getByText('El medio de pago no respondió'))
    fireEvent.click(screen.getByRole('button', { name: 'Intentar de nuevo' }))
    await waitFor(() => expect(paymentCalls).toBe(2))
    expect(orderCalls).toBe(1)
  })
  // Escenario «Una sola carga» de «Selector de comuna en el checkout».
  it('Una sola carga de la lista de comunas aunque se vaya y vuelva entre pasos', async () => {
    await boot(
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        if (String(input).endsWith('/quotes') && init?.method === 'POST') return quoteResponse(init)
        return jsonResponse(200, config)
      }) as unknown as typeof fetch,
    )
    for (let i = 0; i < 3; i += 1) {
      fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
      await waitFor(() => screen.getByLabelText('Comuna'))
      await chooseAddress('RM', 'Providencia')
      fireEvent.click(screen.getByRole('button', { name: 'Volver' }))
      await waitFor(() => screen.getByRole('button', { name: 'Continuar' }))
    }
    expect(comunasCalls()).toBe(1)
  })

  // Escenario «Retiro en tienda» de «Selector de comuna en el checkout».
  it('Retiro en tienda: no se pide la lista de comunas', async () => {
    const pickupOnly: Config = {
      ...config,
      shipping: { delivery: { enabled: false, mode: 'flat', cost: 0 }, pickup: { enabled: true, instructions: 'Retiro 10-18' } },
    }
    await boot(
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        if (String(input).endsWith('/quotes') && init?.method === 'POST') return quoteResponse(init)
        return jsonResponse(200, pickupOnly)
      }) as unknown as typeof fetch,
    )
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    await waitFor(() => screen.getByLabelText('Correo'))
    expect(screen.queryByLabelText('Comuna')).toBeNull()
    expect(comunasCalls()).toBe(0)
  })
})
