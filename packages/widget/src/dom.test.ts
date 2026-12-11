import type { Item } from '@opencarrito/core'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { activateDOM } from './dom'
import { createEventBus } from './events'
import { createStore, type Store } from './store'

const TEST_KEY = 'pk_test_abcdefghijklmnopqrstuvwx'
const polera: Item = { id: 'polera-negra', name: 'Polera negra', price: 12990 }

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

function button(attributes: Record<string, string>, tag = 'button') {
  const element = document.createElement(tag)
  element.className = 'opencarrito-add-item'
  if (tag === 'a') element.setAttribute('href', '/producto')
  for (const [name, value] of Object.entries(attributes)) element.setAttribute(name, value)
  document.body.append(element)
  return element
}

describe('activateDOM', () => {
  const cleanups: Array<() => void> = []
  const stores: Store[] = []

  afterEach(() => {
    for (const cleanup of cleanups) cleanup()
    for (const store of stores) store.destroy()
    cleanups.length = 0
    stores.length = 0
    document.body.innerHTML = ''
  })

  function boot() {
    const store = createStore({ publicKey: TEST_KEY, events: createEventBus(), storage: memoryStorage() })
    stores.push(store)
    const dom = activateDOM(store)
    cleanups.push(dom.destroy)
    return store
  }

  it('Agregar un producto', () => {
    const store = boot()
    const element = button({
      'data-item-id': 'polera-negra',
      'data-item-name': 'Polera negra',
      'data-item-price': '12990',
    })
    element.click()
    expect(store.getState().cart.lines).toEqual([{ ...polera, key: 'polera-negra', selected: {}, quantity: 1 }])
    expect(store.getState().open).toBe(true)
  })

  it('Botón agregado después de cargar la página', () => {
    const store = boot()
    const element = button({
      'data-item-id': 'polera-negra',
      'data-item-name': 'Polera negra',
      'data-item-price': '12990',
    })
    element.click()
    expect(store.getState().cart.lines).toEqual([{ ...polera, key: 'polera-negra', selected: {}, quantity: 1 }])
  })

  it('Clic en un elemento dentro del botón', () => {
    const store = boot()
    const element = button({
      'data-item-id': 'polera-negra',
      'data-item-name': 'Polera negra',
      'data-item-price': '12990',
    })
    const span = document.createElement('span')
    span.textContent = 'Comprar'
    element.append(span)
    span.click()
    expect(store.getState().cart.lines).toHaveLength(1)
    expect(store.getState().cart.lines[0]?.quantity).toBe(1)
  })

  it('Cantidad inicial', () => {
    const store = boot()
    const element = button({
      'data-item-id': 'polera-negra',
      'data-item-name': 'Polera negra',
      'data-item-price': '12990',
      'data-item-quantity': '3',
    })
    element.click()
    expect(store.getState().cart.lines[0]?.quantity).toBe(3)
  })

  it('Precio con formato de persona', () => {
    const store = boot()
    const error = vi.spyOn(console, 'error').mockImplementation(() => {})
    for (const price of ['12.990', '$12990']) {
      document.body.innerHTML = ''
      const element = button({
        'data-item-id': 'polera-negra',
        'data-item-name': 'Polera negra',
        'data-item-price': price,
      })
      element.click()
    }
    expect(store.getState().cart.lines).toEqual([])
    expect(error.mock.calls.some((call) => String(call[0]).includes('data-item-price'))).toBe(true)
    error.mockRestore()
  })

  it('Falta el identificador', () => {
    const store = boot()
    const error = vi.spyOn(console, 'error').mockImplementation(() => {})
    const element = button({
      'data-item-name': 'Polera negra',
      'data-item-price': '12990',
    })
    element.click()
    expect(store.getState().cart.lines).toEqual([])
    expect(String(error.mock.calls[0]?.[0])).toContain('data-item-id')
    error.mockRestore()
  })

  it('Varios problemas', () => {
    const store = boot()
    const error = vi.spyOn(console, 'error').mockImplementation(() => {})
    const element = button({
      'data-item-id': 'polera-negra',
      'data-item-price': '12990',
      'data-item-quantity': '0',
    })
    element.click()
    expect(store.getState().cart.lines).toEqual([])
    const message = String(error.mock.calls[0]?.[0])
    expect(message).toContain('data-item-name')
    expect(message).toContain('data-item-quantity')
    error.mockRestore()
  })

  it('resuelve url e image relativas y no sigue el enlace ni el formulario', () => {
    const store = boot()
    const link = button(
      {
        'data-item-id': 'polera-negra',
        'data-item-name': 'Polera negra',
        'data-item-price': '12990',
        'data-item-url': 'productos/polera',
        'data-item-image': 'img/polera.jpg',
      },
      'a',
    )
    const event = new MouseEvent('click', { bubbles: true, cancelable: true })
    link.dispatchEvent(event)
    expect(event.defaultPrevented).toBe(true)
    const line = store.getState().cart.lines[0]
    expect(line?.url).toBe(new URL('productos/polera', window.location.href).href)
    expect(line?.image).toBe(new URL('img/polera.jpg', window.location.href).href)

    store.remove('polera-negra')
    const form = document.createElement('form')
    const submit = button({
      'data-item-id': 'gorra',
      'data-item-name': 'Gorra',
      'data-item-price': '4990',
    })
    form.append(submit)
    document.body.append(form)
    const submitEvent = new MouseEvent('click', { bubbles: true, cancelable: true })
    submit.dispatchEvent(submitEvent)
    expect(submitEvent.defaultPrevented).toBe(true)
  })

  it('Contador', async () => {
    const store = boot()
    const first = document.createElement('span')
    first.className = 'opencarrito-items-count'
    const second = document.createElement('span')
    second.className = 'opencarrito-items-count'
    document.body.append(first, second)
    store.add({ id: 'a', name: 'A', price: 12990 }, 2)
    store.add({ id: 'b', name: 'B', price: 11990 }, 1)
    expect(first.textContent).toBe('3')
    expect(second.textContent).toBe('3')

    const late = document.createElement('span')
    late.className = 'opencarrito-items-count'
    document.body.append(late)
    await new Promise((resolve) => setTimeout(resolve, 30))
    expect(late.textContent).toBe('3')
  })

  it('Total', () => {
    const store = boot()
    const first = document.createElement('span')
    first.className = 'opencarrito-total-price'
    const second = document.createElement('span')
    second.className = 'opencarrito-total-price'
    document.body.append(first, second)
    store.add({ id: 'a', name: 'A', price: 12990 }, 2)
    store.add({ id: 'b', name: 'B', price: 11990 }, 1)
    expect(first.textContent).toBe('$37.970')
    expect(second.textContent).toBe('$37.970')
  })

  it('Abrir el carrito', () => {
    const store = boot()
    const element = document.createElement('button')
    element.className = 'opencarrito-checkout'
    element.textContent = 'Ver carrito'
    document.body.append(element)
    element.click()
    expect(store.getState().open).toBe(true)
  })
})
