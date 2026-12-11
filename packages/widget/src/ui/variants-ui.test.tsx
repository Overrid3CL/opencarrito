import type { Config, Item, Quote } from '@opencarrito/core'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/preact'
import { options } from 'preact'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createAPI } from '../api'
import { createCheckoutRunner } from '../checkout-runner'
import { activateDOM } from '../dom'
import { createEventBus } from '../events'
import { createClient } from '../http'
import { createSessionStore } from '../session'
import { createStore, type Store } from '../store'
import { App } from './App'
import { createTestHost } from './test-host'

options.debounceRendering = (callback) => callback()

const TEST_KEY = 'pk_test_abcdefghijklmnopqrstuvwx'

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

const poleron: Item = {
  id: 'poleron-gris',
  name: 'Polerón gris',
  price: 24990,
  maxQuantity: 5,
  options: [
    { name: 'Talla', values: [
      { name: 'S', price_delta: 0 },
      { name: 'M', price_delta: 0 },
      { name: 'XL', price_delta: 2000 },
    ] },
    { name: 'Estampado', values: [
      { name: 'Sin estampado', price_delta: 0 },
      { name: 'Con estampado', price_delta: -1000 },
    ] },
  ],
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
    getItem: (key) => data.get(key) ?? null,
    key: (index) => [...data.keys()][index] ?? null,
    removeItem(key) {
      data.delete(key)
    },
    setItem(key, value) {
      data.set(key, value)
    },
  }
}

function jsonResponse(status: number, body: unknown) {
  return { ok: status >= 200 && status < 300, status, text: async () => JSON.stringify(body) }
}

describe('Opciones de producto', () => {
  const stores: Store[] = []
  const runners: Array<{ destroy(): void }> = []
  const hosts: Array<{ destroy(): void }> = []
  const doms: Array<{ destroy(): void }> = []

  afterEach(() => {
    cleanup()
    for (const dom of doms) dom.destroy()
    for (const host of hosts) host.destroy()
    for (const runner of runners) runner.destroy()
    for (const store of stores) store.destroy()
    doms.length = stores.length = runners.length = hosts.length = 0
    document.body.innerHTML = ''
    vi.unstubAllGlobals()
  })

  function boot(fetchImpl?: typeof fetch) {
    if (fetchImpl) vi.stubGlobal('fetch', fetchImpl)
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
    return { store, runner, events }
  }

  function select(name: string): HTMLSelectElement {
    return screen.getByLabelText(name) as HTMLSelectElement
  }

  it('Botón con opciones: línea con selectores sin nada elegido', () => {
    const { store } = boot()
    store.add(poleron, 1, { open: true })
    expect(select('Talla').value).toBe('')
    expect(select('Estampado').value).toBe('')
    expect(screen.getAllByText('Elige Talla').length).toBe(1)
    expect(screen.getAllByText('Elige Estampado').length).toBe(1)
  })

  it('Opción ya elegida en la página', () => {
    const { store } = boot()
    store.add({ ...poleron, selected: { Talla: 'XL' } }, 1, { open: true })
    expect(select('Talla').value).toBe('XL')
    expect(select('Estampado').value).toBe('')
    expect(screen.getAllByText('$26.990').length).toBeGreaterThan(0)
    expect(screen.getByText('$26.990', { selector: '.oc-line-price' })).toBeTruthy()
  })

  it('Modificador visible en cada valor', () => {
    const { store } = boot()
    store.add(poleron, 1, { open: true })
    const labels = [...select('Talla').options].map((option) => option.textContent)
    expect(labels).toEqual(['Elige Talla', 'S', 'M', 'XL (+$2.000)'])
    const other = [...select('Estampado').options].map((option) => option.textContent)
    expect(other).toEqual(['Elige Estampado', 'Sin estampado', 'Con estampado (−$1.000)'])
  })

  it('Elegir cambia el precio de la línea y el subtotal', () => {
    const { store } = boot()
    store.add({ ...poleron, selected: { Estampado: 'Sin estampado' } }, 2, { open: true })
    fireEvent.change(select('Talla'), { target: { value: 'XL' } })
    expect(select('Talla').value).toBe('XL')
    expect(screen.getByText('$26.990', { selector: '.oc-line-price' })).toBeTruthy()
    expect(screen.getByText('$53.980', { selector: '[data-oc-line-total]' })).toBeTruthy()
    expect(screen.getByText('$53.980', { selector: '[data-oc-subtotal]' })).toBeTruthy()
  })

  it('Continuar sin elegir: se queda, avisa y enfoca el selector', async () => {
    const fetchMock = vi.fn(async () => jsonResponse(200, config))
    const { store } = boot(fetchMock as unknown as typeof fetch)
    store.add({ ...poleron, selected: { Estampado: 'Con estampado' } }, 1, { open: true })
    expect(screen.queryByText('Elige las opciones de cada producto')).toBeNull()
    // El panel enfoca «Cerrar» al abrirse; se espera a que lo haga antes de pulsar.
    await waitFor(() => expect(document.activeElement?.hasAttribute('data-oc-close')).toBe(true))
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    expect(screen.getByText('Elige las opciones de cada producto')).toBeTruthy()
    await waitFor(() => expect(document.activeElement).toBe(select('Talla')))
    expect(fetchMock).not.toHaveBeenCalled()
    expect(screen.getByRole('heading', { name: 'Carrito de compras', level: 2 })).toBeTruthy()
  })

  it('El aviso desaparece al elegir y Continuar avanza', async () => {
    const { store } = boot(vi.fn(async () => jsonResponse(200, config)) as unknown as typeof fetch)
    store.add({ ...poleron, selected: { Estampado: 'Con estampado' } }, 1, { open: true })
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    fireEvent.change(select('Talla'), { target: { value: 'M' } })
    expect(screen.queryByText('Elige las opciones de cada producto')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    await waitFor(() => screen.getByLabelText('Correo'))
  })

  it('Cambiar a una combinación que ya está funde las líneas', () => {
    const { store } = boot()
    store.add({ ...poleron, selected: { Talla: 'M', Estampado: 'Sin estampado' } }, 1, { open: true })
    store.add({ ...poleron, selected: { Talla: 'XL', Estampado: 'Sin estampado' } }, 2)
    expect(store.getState().cart.lines).toHaveLength(2)
    fireEvent.change(screen.getAllByLabelText('Talla')[0] as HTMLSelectElement, { target: { value: 'XL' } })
    const lines = store.getState().cart.lines
    expect(lines).toHaveLength(1)
    expect(lines[0]?.quantity).toBe(3)
  })

  it('Máximo por producto entre todas sus líneas', () => {
    const { store } = boot()
    store.add({ ...poleron, selected: { Talla: 'M', Estampado: 'Sin estampado' } }, 3, { open: true })
    store.add({ ...poleron, selected: { Talla: 'XL', Estampado: 'Sin estampado' } }, 4)
    const lines = store.getState().cart.lines
    expect(lines.map((line) => line.quantity)).toEqual([3, 2])
    expect(screen.getByText('Máximo 5 unidades')).toBeTruthy()
  })

  it('Los botones de cantidad y quitar actúan sobre una sola combinación', () => {
    const { store } = boot()
    store.add({ ...poleron, selected: { Talla: 'M', Estampado: 'Sin estampado' } }, 1, { open: true })
    store.add({ ...poleron, selected: { Talla: 'S', Estampado: 'Sin estampado' } }, 1)
    fireEvent.click(screen.getAllByRole('button', { name: 'Aumentar cantidad de Polerón gris' })[1] as HTMLElement)
    expect(store.getState().cart.lines.map((line) => line.quantity)).toEqual([1, 2])
    fireEvent.click(screen.getAllByRole('button', { name: 'Quitar Polerón gris' })[0] as HTMLElement)
    const lines = store.getState().cart.lines
    expect(lines).toHaveLength(1)
    expect(lines[0]?.selected.Talla).toBe('S')
  })

  describe('Resumen', () => {
    const quote: Quote = {
      currency: 'CLP',
      subtotal: 59980,
      discount_total: 0,
      shipping_total: 3990,
      total: 63970,
      tax_included: 10214,
      items: [
        {
          id: 'poleron-gris',
          name: 'Polerón gris',
          unit_price: 29990,
          quantity: 2,
          options: [
            { name: 'Talla', value: 'XL', price_delta: 2000 },
            { name: 'Estampado', value: 'Con estampado', price_delta: 3000 },
          ],
          total: 59980,
        },
      ],
    }

    async function toReview(handler: (url: string, init?: RequestInit) => unknown) {
      const harness = boot(
        vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => handler(String(input), init)) as unknown as typeof fetch,
      )
      harness.store.add(
        { ...poleron, selected: { Talla: 'XL', Estampado: 'Con estampado' } },
        2,
        { open: true },
      )
      fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
      await waitFor(() => screen.getByLabelText('Correo'))
      fireEvent.input(screen.getByLabelText('Correo'), { target: { value: 'ana@example.com' } })
      fireEvent.input(screen.getByLabelText('Nombre'), { target: { value: 'Ana Rojas' } })
      fireEvent.input(screen.getByLabelText('Dirección'), { target: { value: 'Av. 1' } })
      fireEvent.input(screen.getByLabelText('Comuna'), { target: { value: 'Ñuñoa' } })
      fireEvent.change(screen.getByLabelText('Región'), { target: { value: 'RM' } })
      fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
      return harness
    }

    it('La cotización lleva lo elegido y el Resumen lo muestra', async () => {
      const bodies: unknown[] = []
      await toReview((url, init) => {
        if (url.endsWith('/quotes')) {
          bodies.push(JSON.parse(String(init?.body)))
          return jsonResponse(200, quote)
        }
        return jsonResponse(200, config)
      })
      await waitFor(() => screen.getByRole('button', { name: 'Pagar $63.970' }))
      expect(bodies).toEqual([
        {
          items: [
            {
              id: 'poleron-gris',
              quantity: 2,
              options: { Talla: 'XL', Estampado: 'Con estampado' },
            },
          ],
          shipping: { method: 'delivery' },
        },
      ])
      expect(screen.getByText('Talla: XL · Estampado: Con estampado')).toBeTruthy()
      expect(screen.getByText('$29.990 × 2')).toBeTruthy()
    })

    it('Sin cotización lista lo elegido y la cantidad, sin precios', async () => {
      await toReview((url) => {
        if (url.endsWith('/quotes')) throw new TypeError('Failed to fetch')
        return jsonResponse(200, config)
      })
      await waitFor(() => screen.getByText('No pudimos calcular el total. Revisa tu conexión.'))
      expect(screen.getByText('Talla: XL · Estampado: Con estampado')).toBeTruthy()
      expect(screen.getByText('Cantidad: 2')).toBeTruthy()
      expect(screen.queryByText(/\$/)).toBeNull()
    })

    it('options_invalid: mensaje en la línea y Actualizar carrito', async () => {
      const { store } = await toReview((url) => {
        if (url.endsWith('/quotes')) {
          return jsonResponse(422, {
            error: {
              code: 'cart_invalid',
              items: [{ id: 'poleron-gris', code: 'options_invalid', index: 0 }],
            },
          })
        }
        return jsonResponse(200, config)
      })
      await waitFor(() => screen.getByText('Esta combinación ya no está disponible'))
      expect(screen.queryByText(/\$/)).toBeNull()
      fireEvent.click(screen.getByRole('button', { name: 'Actualizar carrito' }))
      await waitFor(() => screen.getByRole('button', { name: 'Continuar' }))
      expect(store.getState().cart.lines).toEqual([])
    })

    it('Cambiar la talla desde el sitio en el Resumen vuelve a cotizar', async () => {
      const bodies: Array<{ items: Array<{ options?: Record<string, string> }> }> = []
      const { store } = await toReview((url, init) => {
        if (url.endsWith('/quotes')) {
          bodies.push(JSON.parse(String(init?.body)))
          return jsonResponse(200, quote)
        }
        return jsonResponse(200, config)
      })
      await waitFor(() => screen.getByRole('button', { name: 'Pagar $63.970' }))
      const key = store.getState().cart.lines[0]?.key ?? ''
      store.select(key, 'Talla', 'M')
      await waitFor(() => expect(bodies).toHaveLength(2))
      expect(bodies[1]?.items[0]?.options).toEqual({ Talla: 'M', Estampado: 'Con estampado' })
    })
  })

  describe('API de JavaScript y botones', () => {
    function api() {
      const events = createEventBus()
      const store = createStore({ publicKey: TEST_KEY, events, storage: memoryStorage() })
      stores.push(store)
      return { store, api: createAPI({ version: 'test', store, events }) }
    }

    it('Agregar con opciones', () => {
      const { api: opencarrito } = api()
      opencarrito.cart.add({
        id: 'poleron-gris',
        name: 'Polerón gris',
        price: 24990,
        options: [{ name: 'Talla', values: [{ name: 'M', price_delta: 0 }, { name: 'XL', price_delta: 2000 }] }],
        selected: { Talla: 'XL' },
      })
      const [line] = opencarrito.cart.items()
      expect(line?.selected).toEqual({ Talla: 'XL' })
      expect(opencarrito.cart.subtotal()).toBe(26990)
      expect(line?.key).toBe('poleron-gris#["XL"]')
    })

    it('Opciones inválidas por código lanzan un error que nombra el campo', () => {
      const { api: opencarrito } = api()
      expect(() =>
        opencarrito.cart.add({
          id: 'a',
          name: 'A',
          price: 1000,
          options: [{ name: 'Talla', values: [{ name: 'M', price_delta: 0 }] }],
          selected: { Talla: 'XXL' },
        }),
      ).toThrow(/selected/)
    })

    it('Quitar una combinación deja la otra', () => {
      const { api: opencarrito } = api()
      const base = { id: 'poleron-gris', name: 'Polerón gris', price: 24990, options: poleron.options }
      opencarrito.cart.add({ ...base, selected: { Talla: 'M' } })
      opencarrito.cart.add({ ...base, selected: { Talla: 'XL' } })
      const lines = opencarrito.cart.items()
      expect(lines).toHaveLength(2)
      opencarrito.cart.remove(lines[0]?.key ?? '')
      expect(opencarrito.cart.items().map((line) => line.selected.Talla)).toEqual(['XL'])
    })

    it('Producto sin opciones: la clave es el id', () => {
      const { api: opencarrito } = api()
      opencarrito.cart.add({ id: 'polera-negra', name: 'Polera negra', price: 12990 })
      opencarrito.cart.setQuantity('polera-negra', 3)
      expect(opencarrito.cart.items()[0]?.quantity).toBe(3)
      expect(opencarrito.cart.items()[0]?.key).toBe('polera-negra')
    })

    describe('Atributos del botón', () => {
      function button(attrs: Record<string, string>) {
        const element = document.createElement('button')
        element.className = 'opencarrito-add-item'
        element.setAttribute('data-item-id', 'poleron-gris')
        element.setAttribute('data-item-name', 'Polerón gris')
        element.setAttribute('data-item-price', '24990')
        for (const [name, value] of Object.entries(attrs)) element.setAttribute(name, value)
        document.body.appendChild(element)
        return element
      }
      const declared = JSON.stringify([
        { name: 'Talla', values: ['S', 'M', { name: 'XL', price_delta: 2000 }] },
      ])

      function activate() {
        const harness = api()
        doms.push(activateDOM(harness.store))
        return harness.store
      }

      it('Botón con opciones y selección', () => {
        const store = activate()
        button({ 'data-item-options': declared, 'data-item-selected': '{"Talla":"XL"}' }).click()
        const [line] = store.getState().cart.lines
        expect(line?.selected).toEqual({ Talla: 'XL' })
        expect(line?.options?.[0]?.values.map((value) => value.name)).toEqual(['S', 'M', 'XL'])
      })

      it('Botón con opciones sin elegir', () => {
        const store = activate()
        button({ 'data-item-options': declared }).click()
        expect(store.getState().cart.lines[0]?.selected).toEqual({})
      })

      it('JSON ilegible, selección inexistente y valor repetido dejan el botón inválido', () => {
        const error = vi.spyOn(console, 'error').mockImplementation(() => {})
        const store = activate()
        button({ 'data-item-options': 'Talla: S, M' }).click()
        expect(error).toHaveBeenLastCalledWith(expect.stringContaining('data-item-options'))
        button({ 'data-item-options': declared, 'data-item-selected': '{"Talla":"XXL"}' }).click()
        expect(error).toHaveBeenLastCalledWith(expect.stringContaining('data-item-selected'))
        button({ 'data-item-options': '[{"name":"Talla","values":["S","S"]}]' }).click()
        expect(error).toHaveBeenLastCalledWith(expect.stringContaining('data-item-options'))
        expect(store.getState().cart.lines).toEqual([])
        error.mockRestore()
      })
    })
  })
})
