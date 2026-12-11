import {
  CHECKOUT_CONTRACT,
  type CheckoutDeps,
  type CheckoutHandle,
  type CheckoutView,
} from './checkout-contract'
import type { LoadCheckout } from './checkout-loader'

export type CheckoutStatus = 'idle' | 'loading' | 'ready' | 'failed' | 'version'

/** Lo que el comprador pidió y está esperando que el checkout cargue. */
export type Pending = { type: 'start' } | { type: 'result'; token: string }

export type CheckoutHostState = {
  status: CheckoutStatus
  pending: Pending | null
  view: CheckoutView | null
}

export type CheckoutHost = {
  /** Elemento donde se monta el checkout; el panel lo coloca en su sitio. */
  element: HTMLElement
  getState(): CheckoutHostState
  subscribe(listener: () => void): () => void
  /** Pide el checkout en segundo plano. Nunca rechaza ni avisa si falla. */
  preload(): Promise<void>
  /** Pide el checkout y, cuando llegue, pasa a Datos o muestra el Resultado. Si ya está, actúa de inmediato. */
  request(pending: Pending): void
  /** Pasa a Datos con el checkout ya montado. */
  start(): void
  focusTitle(): void
  destroy(): void
}

/**
 * Controla el checkout cargado bajo demanda: lo descarga, compara el contrato, lo monta
 * y le traspasa lo que el comprador pidió mientras cargaba.
 */
export function createCheckoutHost(options: {
  load: LoadCheckout
  deps: Omit<CheckoutDeps, 'contract' | 'onChange'>
}): CheckoutHost {
  const element = document.createElement('div')
  element.style.display = 'contents'
  let state: CheckoutHostState = { status: 'idle', pending: null, view: null }
  let handle: CheckoutHandle | null = null
  let running: Promise<void> | null = null
  let destroyed = false
  const listeners = new Set<() => void>()

  function update(patch: Partial<CheckoutHostState>) {
    state = { ...state, ...patch }
    for (const listener of [...listeners]) listener()
  }

  function act() {
    const pending = state.pending
    if (!pending || !handle) return
    update({ pending: null })
    if (pending.type === 'result') handle.loadResult(pending.token)
    else if (options.deps.store.getState().cart.lines.length > 0) options.deps.store.startCheckout()
  }

  function run(): Promise<void> {
    if (state.status === 'ready' || state.status === 'version') return Promise.resolve()
    if (running) return running
    update({ status: 'loading' })
    const attempt = options.load().then(
      (module) => {
        if (destroyed) return
        if (module.contract !== CHECKOUT_CONTRACT) {
          update({ status: 'version' })
          return
        }
        handle = module.mount(element, {
          ...options.deps,
          contract: CHECKOUT_CONTRACT,
          onChange: (view) => update({ view }),
        })
        update({ status: 'ready' })
        act()
      },
      () => {
        if (!destroyed) update({ status: 'failed' })
      },
    )
    running = attempt.then(() => {
      running = null
    })
    return running
  }

  return {
    element,
    getState: () => state,
    subscribe(listener) {
      listeners.add(listener)
      return () => listeners.delete(listener)
    },
    preload: run,
    request(pending) {
      update({ pending })
      if (state.status === 'ready') act()
      else void run()
    },
    start() {
      handle?.start()
    },
    focusTitle() {
      handle?.focusTitle()
    },
    destroy() {
      destroyed = true
      listeners.clear()
      handle?.unmount()
      handle = null
    },
  }
}
