import { EMPTY_INVOICE, type Cart } from '@opencarrito/core'
import {
  initialCheckoutState,
  reduce,
  type CheckoutState,
  type Effect,
  type MachineEvent,
} from './checkout-machine'
import { createComunasLoader, type ComunasLoader } from './comunas'
import type { EventBus } from './events'
import type { PublicApiClient } from './http'
import type { SessionStore } from './session'
import type { Store } from './store'

export type CheckoutRunner = {
  getState(): CheckoutState
  subscribe(listener: () => void): () => void
  dispatch(event: MachineEvent): void
  /** La lista de comunas, que se pide una sola vez por visita. */
  comunas: ComunasLoader
  destroy(): void
}

export function createCheckoutRunner(options: {
  store: Store
  session: SessionStore
  client: PublicApiClient
  events: EventBus
  returnUrl: () => string
  navigate?: (url: string) => void
  focusTitle?: () => void
}): CheckoutRunner {
  const session = options.session.read()
  let state = initialCheckoutState({
    cart: options.store.getState().cart,
    customer: session.customer,
    shipping: session.shipping,
    gatewayId: session.gatewayId ?? null,
    coupon: session.coupon,
    invoice: session.invoice,
    pendingOrder: session.order ?? null,
    seen: session.seen,
  })
  const comunas = createComunasLoader(() => options.client.getComunas())
  const listeners = new Set<() => void>()
  const timers = new Set<ReturnType<typeof setTimeout>>()
  let destroyed = false

  function notify() {
    for (const listener of [...listeners]) listener()
  }

  function setState(next: CheckoutState) {
    state = next
    notify()
  }

  function persistSession(next: CheckoutState) {
    options.session.write({
      customer: next.customer,
      shipping: next.shipping,
      gatewayId: next.gatewayId ?? undefined,
      coupon: next.coupon || undefined,
      invoice: next.invoice === EMPTY_INVOICE ? undefined : next.invoice,
      order: next.pendingOrder ?? undefined,
      seen: next.seen,
    })
  }

  function runEffects(effects: Effect[]) {
    for (const effect of effects) {
      if (destroyed) return
      switch (effect.type) {
        case 'fetchConfig':
          void options.client.getConfig().then((result) => {
            if (destroyed) return
            if (result.ok) dispatch({ type: 'CONFIG_LOADED', config: result.data })
            else dispatch({ type: 'CONFIG_FAILED', error: result.error })
          })
          break
        case 'createQuote':
          {
            const fingerprint = JSON.stringify(effect.body)
            void options.client.createQuote(effect.body).then((result) => {
              if (destroyed) return
              if (result.ok) dispatch({ type: 'QUOTE_LOADED', quote: result.data, fingerprint })
              else dispatch({ type: 'QUOTE_FAILED', error: result.error, fingerprint })
            })
          }
          break
        case 'createOrder':
          void options.client.createOrder(effect.body).then((result) => {
            if (destroyed) return
            if (result.ok) dispatch({ type: 'ORDER_CREATED', order: result.data })
            else dispatch({ type: 'ORDER_FAILED', error: result.error })
          })
          break
        case 'createPayment':
          void options.client
            .createPayment(effect.token, effect.gateway, effect.returnUrl || options.returnUrl())
            .then((result) => {
              if (destroyed) return
              if (result.ok) dispatch({ type: 'PAYMENT_CREATED', session: result.data })
              else dispatch({ type: 'PAYMENT_FAILED', error: result.error })
            })
          break
        case 'fetchOrder':
          void options.client.getOrder(effect.token).then((result) => {
            if (destroyed) return
            if (result.ok) dispatch({ type: 'ORDER_LOADED', order: result.data })
            else dispatch({ type: 'ORDER_LOAD_FAILED', error: result.error })
          })
          break
        case 'wait': {
          const timer = setTimeout(() => {
            timers.delete(timer)
            if (destroyed) return
            dispatch(effect.resume)
          }, effect.ms)
          timers.add(timer)
          break
        }
        case 'navigate':
          ;(options.navigate ?? ((url: string) => {
            window.location.assign(url)
          }))(effect.url)
          break
        case 'clearCart':
          options.store.clear()
          break
        case 'saveSession':
          persistSession(state)
          break
        case 'clearPendingOrder': {
          const cleared = { ...state, pendingOrder: null }
          setState(cleared)
          persistSession(cleared)
          break
        }
        case 'emit':
          options.events.emit(effect.name, effect.data)
          break
        case 'focusTitle':
          options.focusTitle?.()
          break
        case 'consoleError':
          console.error(...effect.args)
          break
        case 'closePanel':
          options.store.close()
          break
        case 'syncCart':
          syncCart(effect.cart)
          break
        default:
          break
      }
    }
  }

  function syncCart(cart: Cart) {
    const current = options.store.getState().cart
    const nextKeys = new Set(cart.lines.map((line) => line.key))
    for (const line of current.lines) {
      if (!nextKeys.has(line.key)) options.store.remove(line.key)
    }
    for (const line of cart.lines) {
      const existing = current.lines.find((item) => item.key === line.key)
      if (!existing) {
        const { quantity, key: _key, ...item } = line
        options.store.add(item, quantity)
      } else if (existing.quantity !== line.quantity) {
        options.store.setQuantity(line.key, line.quantity)
      }
    }
  }

  function dispatch(event: MachineEvent) {
    if (destroyed) return
    if (event.type === 'SET_CUSTOMER' || event.type === 'SET_SHIPPING' || event.type === 'SET_GATEWAY' || event.type === 'SET_COUPON') {
      const result = reduce(state, event)
      setState(result.state)
      runEffects(result.effects)
      return
    }
    if (event.type === 'CART_UPDATED') {
      const result = reduce(state, event)
      setState(result.state)
      runEffects(result.effects)
      return
    }
    const result = reduce(state, event)
    setState(result.state)
    if (result.state.panelOpen && !options.store.getState().open) options.store.open()
    if (!result.state.panelOpen && options.store.getState().open && result.state.step === 'cart') {
      // leave open/closed to closePanel effect or caller
    }
    runEffects(result.effects)
  }

  const unsubscribeStore = options.store.subscribe(() => {
    const cart = options.store.getState().cart
    if (cart === state.cart) return
    // Compare by content
    const same =
      cart.lines.length === state.cart.lines.length &&
      cart.lines.every((line, index) => {
        const other = state.cart.lines[index]
        return (
          other &&
          other.key === line.key &&
          other.quantity === line.quantity &&
          other.price === line.price &&
          other.name === line.name
        )
      })
    if (!same) dispatch({ type: 'CART_UPDATED', cart })
  })

  return {
    getState: () => state,
    subscribe(listener) {
      listeners.add(listener)
      return () => listeners.delete(listener)
    },
    dispatch,
    comunas,
    destroy() {
      destroyed = true
      unsubscribeStore()
      listeners.clear()
      for (const timer of timers) clearTimeout(timer)
      timers.clear()
    },
  }
}
