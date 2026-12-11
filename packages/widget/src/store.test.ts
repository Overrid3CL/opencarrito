import { addItem, serialize, storageKey, type Item } from '@opencarrito/core'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createEventBus } from './events'
import { createStore, type Store } from './store'

const TEST_KEY = 'pk_test_abcdefghijklmnopqrstuvwx'
const LIVE_KEY = 'pk_live_abcdefghijklmnopqrstuvwx'
const polera: Item = { id: 'polera-negra', name: 'Polera negra', price: 12990 }

function memoryStorage(seed?: Record<string, string>): Storage {
  const data = new Map(Object.entries(seed ?? {}))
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

describe('createStore', () => {
  const stores: Store[] = []

  afterEach(() => {
    for (const store of stores) store.destroy()
    stores.length = 0
  })

  function openStore(publicKey: string, storage?: Storage | null) {
    const events = createEventBus()
    const store = createStore({ publicKey, events, storage: storage ?? memoryStorage() })
    stores.push(store)
    return { store, events }
  }

  const poleron: Item = {
    id: 'poleron-gris',
    name: 'Polerón gris',
    price: 24990,
    options: [{ name: 'Talla', values: [{ name: 'M', price_delta: 0 }, { name: 'XL', price_delta: 2000 }] }],
  }

  it('Recarga conserva lo elegido', () => {
    const storage = memoryStorage()
    const first = openStore(TEST_KEY, storage)
    first.store.add(poleron, 1)
    first.store.select('poleron-gris#[null]', 'Talla', 'XL')
    first.store.destroy()
    const second = openStore(TEST_KEY, storage)
    expect(second.store.getState().cart.lines[0]?.selected).toEqual({ Talla: 'XL' })
    expect(second.store.getState().cart.lines[0]?.key).toBe('poleron-gris#["XL"]')
  })

  it('Elegir emite item.updated y cart.changed con la clave nueva', () => {
    const { store, events } = openStore(TEST_KEY)
    const updated = vi.fn()
    const changed = vi.fn()
    events.on('item.updated', updated)
    events.on('cart.changed', changed)
    store.add(poleron, 2)
    changed.mockClear()
    store.select('poleron-gris#[null]', 'Talla', 'XL')
    expect(updated).toHaveBeenCalledTimes(1)
    expect(updated.mock.calls[0]?.[0]).toMatchObject({
      item: { id: 'poleron-gris', key: 'poleron-gris#["XL"]', selected: { Talla: 'XL' } },
      quantity: 2,
    })
    expect(changed).toHaveBeenCalledTimes(1)
  })

  it('Elegir lo mismo no emite nada', () => {
    const { store, events } = openStore(TEST_KEY)
    store.add({ ...poleron, selected: { Talla: 'XL' } }, 1)
    const changed = vi.fn()
    events.on('cart.changed', changed)
    store.select('poleron-gris#["XL"]', 'Talla', 'XL')
    expect(changed).not.toHaveBeenCalled()
  })

  it('Recarga', () => {
    const storage = memoryStorage()
    const first = openStore(TEST_KEY, storage)
    first.store.add(polera, 1)
    first.store.destroy()
    const second = openStore(TEST_KEY, storage)
    expect(second.store.getState().cart.lines).toEqual([{ ...polera, key: 'polera-negra', selected: {}, quantity: 1 }])
  })

  it('Otra pestaña', () => {
    const storage = memoryStorage()
    const { store, events } = openStore(TEST_KEY, storage)
    const added = vi.fn()
    const changed = vi.fn()
    events.on('item.added', added)
    events.on('cart.changed', changed)
    const saved = serialize(addItem({ lines: [] }, polera, 1).cart)
    storage.setItem(storageKey(TEST_KEY), saved)
    window.dispatchEvent(new StorageEvent('storage', { key: storageKey(TEST_KEY), newValue: saved }))
    expect(store.getState().cart.lines).toEqual([{ ...polera, key: 'polera-negra', selected: {}, quantity: 1 }])
    expect(changed).toHaveBeenCalledTimes(1)
    expect(added).not.toHaveBeenCalled()
  })

  it('Contenido corrupto', () => {
    const storage = memoryStorage({ [storageKey(TEST_KEY)]: '{no es json' })
    const { store } = openStore(TEST_KEY, storage)
    expect(store.getState().cart.lines).toEqual([])
  })

  it('Carritos separados por clave', () => {
    const storage = memoryStorage()
    const testStore = openStore(TEST_KEY, storage)
    testStore.store.add(polera, 1)
    const liveStore = openStore(LIVE_KEY, storage)
    expect(liveStore.store.getState().cart.lines).toEqual([])
    expect(testStore.store.getState().cart.lines).toHaveLength(1)
    expect(storage.getItem(storageKey(LIVE_KEY))).toBeNull()
  })

  it('Sin localStorage', () => {
    let reads = 0
    let writes = 0
    const storage: Storage = {
      get length() {
        return 0
      },
      clear() {},
      key() {
        return null
      },
      removeItem() {
        throw new Error('denied')
      },
      getItem() {
        reads += 1
        throw new Error('denied')
      },
      setItem() {
        writes += 1
        throw new Error('denied')
      },
    }
    const { store } = openStore(TEST_KEY, storage)
    expect(() => {
      store.add(polera, 1)
      store.remove(polera.id)
    }).not.toThrow()
    expect(store.getState().cart.lines).toEqual([])
    store.add(polera, 2)
    expect(store.getState().cart.lines).toEqual([{ ...polera, key: 'polera-negra', selected: {}, quantity: 2 }])
    expect(reads).toBe(1)
    expect(writes).toBe(0)

    let sets = 0
    const writeOnce: Storage = {
      get length() {
        return 0
      },
      clear() {},
      key() {
        return null
      },
      removeItem() {},
      getItem() {
        return null
      },
      setItem() {
        sets += 1
        throw new Error('denied')
      },
    }
    const second = openStore(TEST_KEY, writeOnce)
    second.store.add(polera, 1)
    second.store.add(polera, 1)
    expect(sets).toBe(1)
    expect(second.store.getState().cart.lines[0]?.quantity).toBe(2)
  })

  it('Producto agregado', () => {
    const { store, events } = openStore(TEST_KEY)
    const received: unknown[] = []
    events.on('item.added', (payload) => received.push(payload))
    store.add(polera, 2)
    expect(received).toEqual([{ item: polera, quantity: 2 }])
  })

  it('Cualquier cambio', () => {
    const expected = {
      items: [{ ...polera, key: 'polera-negra', selected: {}, quantity: 2 }],
      count: 2,
      subtotal: 25980,
    }

    const button = openStore(TEST_KEY)
    const buttonChanged = vi.fn()
    button.events.on('cart.changed', buttonChanged)
    button.store.add(polera, 2, { open: true })
    expect(buttonChanged).toHaveBeenCalledWith(expected)

    const api = openStore(TEST_KEY)
    const apiChanged = vi.fn()
    api.events.on('cart.changed', apiChanged)
    api.store.add(polera, 2)
    expect(apiChanged).toHaveBeenCalledWith(expected)

    const storage = memoryStorage()
    const other = openStore(TEST_KEY, storage)
    const otherChanged = vi.fn()
    other.events.on('cart.changed', otherChanged)
    const saved = serialize(addItem({ lines: [] }, polera, 2).cart)
    window.dispatchEvent(new StorageEvent('storage', { key: storageKey(TEST_KEY), newValue: saved }))
    expect(otherChanged).toHaveBeenCalledWith(expected)
  })

  it('Tope por producto', () => {
    const { store } = openStore(TEST_KEY)
    store.add({ ...polera, maxQuantity: 5 }, 4, { open: true })
    store.add({ ...polera, maxQuantity: 5 }, 3, { open: true })
    expect(store.getState().cart.lines[0]?.quantity).toBe(5)
    expect(store.getState().notice).toBe('Máximo 5 unidades')
  })

  it('Carrito lleno', () => {
    const { store } = openStore(TEST_KEY)
    for (let index = 0; index < 100; index++) {
      store.add({ id: `p${index}`, name: `Producto ${index}`, price: 1000 }, 1)
    }
    const before = store.getState().cart.lines.map((line) => line.id)
    store.add({ id: 'extra', name: 'Extra', price: 1000 }, 1, { open: true })
    expect(store.getState().cart.lines.map((line) => line.id)).toEqual(before)
    expect(store.getState().notice).toBe('No caben más productos en el carrito')
  })
})
