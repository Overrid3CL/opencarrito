import { afterEach, describe, expect, it, vi } from 'vitest'
import { createEventBus } from '../events'
import { createStore, type Store } from '../store'
import { mountWidget } from './mount'

const TEST_KEY = 'pk_test_abcdefghijklmnopqrstuvwx'

describe('mountWidget', () => {
  const stores: Store[] = []
  const unmounts: Array<() => void> = []

  afterEach(() => {
    for (const unmount of unmounts) unmount()
    unmounts.length = 0
    for (const store of stores) store.destroy()
    stores.length = 0
    document.getElementById('opencarrito-root')?.remove()
  })

  it('Después de destroy() un cambio en el store no vuelve a renderizar', () => {
    const store = createStore({
      publicKey: TEST_KEY,
      events: createEventBus(),
      storage: memoryStorage(),
    })
    stores.push(store)
    store.add({ id: 'polera', name: 'Polera', price: 1000 }, 1, { open: true })

    const unmount = mountWidget(store, { testMode: false })
    unmounts.push(unmount)

    const root = document.getElementById('opencarrito-root')
    const shadow = root?.shadowRoot
    const container = shadow?.querySelector('.oc-root')
    expect(container?.querySelector('.oc-overlay')).toBeTruthy()
    expect(shadow?.textContent).toContain('Polera')

    unmount()
    expect(container?.childNodes.length ?? 0).toBe(0)

    const observed = vi.fn()
    const observer = new MutationObserver(observed)
    if (container) observer.observe(container, { childList: true, subtree: true, characterData: true })

    store.add({ id: 'otra', name: 'Otra', price: 2000 }, 1)
    store.close()
    store.open()

    expect(observed).not.toHaveBeenCalled()
    expect(container?.childNodes.length ?? 0).toBe(0)
    expect(shadow?.textContent ?? '').not.toContain('Otra')
    observer.disconnect()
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
