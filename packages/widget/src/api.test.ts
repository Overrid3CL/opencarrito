import type { Item } from '@opencarrito/core'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createAPI } from './api'
import { createEventBus } from './events'
import { createStore, type Store } from './store'

const TEST_KEY = 'pk_test_abcdefghijklmnopqrstuvwx'
const polera: Item = { id: 'polera-negra', name: 'Polera negra', price: 12990 }

describe('Opencarrito.cart', () => {
  const stores: Store[] = []

  afterEach(() => {
    for (const store of stores) store.destroy()
    stores.length = 0
  })

  function boot() {
    const events = createEventBus()
    const store = createStore({ publicKey: TEST_KEY, events, storage: memoryStorage() })
    stores.push(store)
    const api = createAPI({ version: '0.0.0', store, events })
    return { api, store, events }
  }

  it('La copia no altera el carrito', () => {
    const { api } = boot()
    api.cart.add(polera, 2)
    const items = api.cart.items()
    items.pop()
    if (items[0]) items[0].quantity = 0
    expect(api.cart.items()).toEqual([{ ...polera, key: 'polera-negra', selected: {}, quantity: 2 }])
  })

  it('Valores', () => {
    const { api } = boot()
    api.cart.add(polera, 2)
    expect(api.cart.count()).toBe(2)
    expect(api.cart.subtotal()).toBe(25980)
  })

  it('Agregar por código', () => {
    const { api, store } = boot()
    api.cart.add(polera, 2)
    expect(api.cart.count()).toBe(2)
    expect(store.getState().open).toBe(false)
  })

  it('Producto inválido', () => {
    const { api } = boot()
    api.cart.add(polera, 1)
    let caught: unknown
    try {
      api.cart.add({ id: 'x', name: '', price: 12.5 }, 1)
    } catch (error) {
      caught = error
    }
    expect(caught).toBeInstanceOf(Error)
    const message = caught instanceof Error ? caught.message : ''
    expect(message).toContain('name')
    expect(message).toContain('price')
    expect(api.cart.items()).toEqual([{ ...polera, key: 'polera-negra', selected: {}, quantity: 1 }])
  })

  it('Vaciar', () => {
    const { api } = boot()
    api.cart.add(polera, 2)
    api.cart.clear()
    expect(api.cart.items()).toEqual([])
    expect(api.cart.count()).toBe(0)
  })

  it('Abrir por código', () => {
    const { api, store } = boot()
    api.cart.open()
    expect(store.getState().open).toBe(true)
    api.cart.close()
    expect(store.getState().open).toBe(false)
  })

  it('Una función del sitio falla', () => {
    const { api, events } = boot()
    const error = vi.spyOn(console, 'error').mockImplementation(() => {})
    const second = vi.fn()
    events.on('item.added', () => {
      throw new Error('falló el sitio')
    })
    events.on('item.added', second)
    api.cart.add(polera, 1)
    expect(second).toHaveBeenCalledTimes(1)
    expect(api.cart.count()).toBe(1)
    error.mockRestore()
  })
})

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
