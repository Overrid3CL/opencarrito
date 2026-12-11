import { count, subtotal, validateItem, type Item, type Line } from '@opencarrito/core'
import type { EventBus } from './events'
import type { Store } from './store'

export type OpencarritoAPI = {
  version: string
  ready: boolean
  cart: {
    items(): Line[]
    count(): number
    subtotal(): number
    add(item: Item, quantity?: number): void
    setQuantity(key: string, quantity: number): void
    remove(key: string): void
    clear(): void
    open(): void
    close(): void
  }
  events: {
    on(name: string, fn: (payload: unknown) => void): () => void
  }
}

declare global {
  interface Window {
    Opencarrito?: OpencarritoAPI | { version: string; ready: false }
  }
}

export function createAPI(options: { version: string; store: Store; events: EventBus }): OpencarritoAPI {
  const { store, events } = options
  return {
    version: options.version,
    ready: true,
    cart: {
      items() {
        return store.getState().cart.lines.map((line) => ({ ...line }))
      },
      count() {
        return count(store.getState().cart)
      },
      subtotal() {
        return subtotal(store.getState().cart)
      },
      add(item, quantity) {
        const parsed = validateItem(item, quantity)
        if (!parsed.ok) {
          const names = [...new Set(parsed.problems.map((problem) => problem.field))]
          throw new Error(`Producto inválido: ${names.join(', ')}`)
        }
        store.add(parsed.item, parsed.quantity)
      },
      setQuantity(key, quantity) {
        store.setQuantity(key, quantity)
      },
      remove(key) {
        store.remove(key)
      },
      clear() {
        store.clear()
      },
      open() {
        store.open()
      },
      close() {
        store.close()
      },
    },
    events: {
      on(name, fn) {
        return events.on(name, fn)
      },
    },
  }
}
