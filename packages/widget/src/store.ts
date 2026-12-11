import {
  addItem,
  count,
  deserialize,
  lineKey,
  removeItem,
  serialize,
  selectOption,
  setQuantity as setLineQuantity,
  storageKey,
  subtotal,
  type Cart,
  type Item,
} from '@opencarrito/core'
import type { EventBus } from './events'
import { es } from './texts-entry'

export type StoreState = {
  cart: Cart
  open: boolean
  notice?: string
}

export type Store = {
  getState(): StoreState
  subscribe(listener: () => void): () => void
  add(item: Item, quantity: number, options?: { open?: boolean }): void
  setQuantity(key: string, quantity: number): void
  select(key: string, option: string, value: string): void
  remove(key: string): void
  clear(): void
  open(): void
  close(): void
  startCheckout(): void
  destroy(): void
}

type Persistence = {
  read(): Cart
  write(cart: Cart): void
  disabled: boolean
}

function createPersistence(storage: Storage | null, key: string): Persistence {
  let backend = storage
  const persistence: Persistence = {
    disabled: backend === null,
    read() {
      if (persistence.disabled || !backend) return { lines: [] }
      try {
        return deserialize(backend.getItem(key))
      } catch {
        persistence.disabled = true
        backend = null
        return { lines: [] }
      }
    },
    write(cart) {
      if (persistence.disabled || !backend) return
      try {
        backend.setItem(key, serialize(cart))
      } catch {
        persistence.disabled = true
        backend = null
      }
    },
  }
  return persistence
}

function browserStorage(): Storage | null {
  try {
    return localStorage
  } catch {
    return null
  }
}

function snapshot(cart: Cart) {
  return {
    items: cart.lines.map((line) => ({ ...line })),
    count: count(cart),
    subtotal: subtotal(cart),
  }
}

function changed(before: Cart, after: Cart): boolean {
  return serialize(before) !== serialize(after)
}

export function createStore(options: {
  publicKey: string
  events: EventBus
  storage?: Storage | null
  onStartCheckout?: () => void
}): Store {
  const key = storageKey(options.publicKey)
  const persistence = createPersistence(
    options.storage === undefined ? browserStorage() : options.storage,
    key,
  )
  let state: StoreState = { cart: persistence.read(), open: false }
  const listeners = new Set<() => void>()

  function notify() {
    for (const listener of [...listeners]) listener()
  }

  const onStorage = (event: StorageEvent) => {
    if (event.key !== key || persistence.disabled) return
    const cart = deserialize(event.newValue)
    state = { ...state, cart, notice: undefined }
    options.events.emit('cart.changed', snapshot(cart))
    notify()
  }
  window.addEventListener('storage', onStorage)

  return {
    getState: () => state,
    subscribe(listener) {
      listeners.add(listener)
      return () => listeners.delete(listener)
    },
    add(item, quantity, addOptions) {
      const result = addItem(state.cart, item, quantity)
      const didChange = changed(state.cart, result.cart)
      const open = addOptions?.open ? true : state.open
      const opened = open && !state.open
      const notice = result.full ? es.cartFull : result.capped ? es.maxUnits(result.capped.max) : undefined
      if (didChange) persistence.write(result.cart)
      state = { cart: result.cart, open, notice }
      if (didChange) {
        options.events.emit('item.added', { item: { ...item }, quantity })
        options.events.emit('cart.changed', snapshot(result.cart))
      }
      if (opened) options.events.emit('cart.opened', {})
      notify()
    },
    setQuantity(key, quantity) {
      const result = setLineQuantity(state.cart, key, quantity)
      const didChange = changed(state.cart, result.cart)
      const before = state.cart.lines.find((line) => line.key === key)
      const after = result.cart.lines.find((line) => line.key === key)
      const notice = result.capped ? es.maxUnits(result.capped.max) : undefined
      if (didChange) persistence.write(result.cart)
      state = { cart: result.cart, open: state.open, notice }
      if (didChange && before && !after) options.events.emit('item.removed', { id: before.id })
      else if (didChange && after) {
        const { quantity: nextQuantity, ...item } = after
        options.events.emit('item.updated', { item, quantity: nextQuantity })
      }
      if (didChange) options.events.emit('cart.changed', snapshot(result.cart))
      notify()
    },
    select(key, option, value) {
      const before = state.cart.lines.find((line) => line.key === key)
      const result = selectOption(state.cart, key, option, value)
      const didChange = changed(state.cart, result.cart)
      const notice = result.capped ? es.maxUnits(result.capped.max) : undefined
      if (didChange) persistence.write(result.cart)
      state = { cart: result.cart, open: state.open, notice }
      if (didChange) {
        const next = before ? lineKey(before.id, before.options, { ...before.selected, [option]: value }) : key
        const after = result.cart.lines.find((line) => line.key === next)
        if (after) {
          const { quantity, ...item } = after
          options.events.emit('item.updated', { item, quantity })
        }
        options.events.emit('cart.changed', snapshot(result.cart))
      }
      notify()
    },
    remove(key) {
      const line = state.cart.lines.find((candidate) => candidate.key === key)
      const cart = removeItem(state.cart, key)
      if (line) persistence.write(cart)
      state = { cart, open: state.open, notice: undefined }
      if (line) {
        options.events.emit('item.removed', { id: line.id })
        options.events.emit('cart.changed', snapshot(cart))
      }
      notify()
    },
    clear() {
      const didChange = state.cart.lines.length > 0
      const cart: Cart = { lines: [] }
      persistence.write(cart)
      state = { cart, open: state.open, notice: undefined }
      if (didChange) options.events.emit('cart.changed', snapshot(cart))
      notify()
    },
    open() {
      if (state.open) return
      state = { ...state, open: true }
      options.events.emit('cart.opened', {})
      notify()
    },
    close() {
      if (!state.open) return
      state = { ...state, open: false }
      options.events.emit('cart.closed', {})
      notify()
    },
    startCheckout() {
      options.events.emit('checkout.started', snapshot(state.cart))
      options.onStartCheckout?.()
    },
    destroy() {
      window.removeEventListener('storage', onStorage)
      listeners.clear()
    },
  }
}
