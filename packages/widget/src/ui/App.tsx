import { useEffect, useLayoutEffect, useRef, useState } from 'preact/hooks'
import type { CheckoutHost } from '../checkout-host'
import type { Store } from '../store'
import { es } from '../texts-entry'
import { CartView } from './CartView'
import { Steps } from './Steps'
import { VersionNotice } from './VersionNotice'
import { bindDialogFocus } from './focus'
import { IconClose } from './icons'

type Props = {
  store: Store
  testMode: boolean
  checkout?: CheckoutHost
}

export function App({ store, testMode, checkout }: Props) {
  const [state, setState] = useState(store.getState())
  const [host, setHost] = useState(checkout?.getState() ?? null)
  const dialogRef = useRef<HTMLDivElement>(null)
  const slotRef = useRef<HTMLDivElement>(null)
  const hasLines = state.cart.lines.length > 0

  useEffect(() => {
    // Lo que cambió entre el primer pintado y esta suscripción también cuenta.
    setState(store.getState())
    return store.subscribe(() => setState(store.getState()))
  }, [store])
  useEffect(() => {
    if (!checkout) return
    setHost(checkout.getState())
    return checkout.subscribe(() => setHost(checkout.getState()))
  }, [checkout])

  // El checkout se descarga en segundo plano en cuanto el panel se abre con algo en el carrito.
  useEffect(() => {
    if (state.open && hasLines) void checkout?.preload()
  }, [state.open, hasLines, checkout])

  useEffect(() => {
    if (!state.open) return
    const dialog = dialogRef.current
    if (!dialog) return
    const returnTo = document.activeElement
    return bindDialogFocus(dialog, returnTo, () => store.close())
  }, [state.open, store])

  // El checkout vive en su propio elemento: se coloca en el panel cada vez que este se abre.
  // Se comprueba en cada pintado: si Preact reutiliza o recrea el hueco, el checkout vuelve a su sitio.
  useLayoutEffect(() => {
    const slot = slotRef.current
    if (state.open && checkout && slot && checkout.element.parentNode !== slot) slot.appendChild(checkout.element)
  })

  const view = host?.view ?? null
  useEffect(() => {
    if (!view || !state.open) return
    checkout?.focusTitle()
  }, [view?.step, state.open])

  if (!state.open) return null

  const pending = host?.pending ?? null
  const status = host?.status ?? 'idle'
  const stale = pending !== null && status === 'version'
  const waitingResult = pending?.type === 'result' && !stale
  const waitingStart = pending?.type === 'start' && !stale
  const failed = pending !== null && status === 'failed'
  const showCart = !stale && !waitingResult && (!view || view.cart)
  const progress = !checkout || stale || waitingResult ? null : view ? view.progress : 'cart'
  const title = waitingResult ? es.resultTitle : (view?.title ?? es.cartTitle)

  return (
    <div class="oc-overlay">
      <div
        class="oc-panel"
        role="dialog"
        aria-modal="true"
        aria-label={title}
        tabIndex={-1}
        ref={dialogRef}
      >
        <header class="oc-header">
          <h2>{title}</h2>
          <button type="button" class="oc-close" data-oc-close onClick={() => store.close()}>
            <IconClose />
            {es.close}
          </button>
        </header>
        {testMode ? <p class="oc-test">{es.testMode}</p> : null}
        {progress ? <Steps current={progress} /> : null}

        {stale ? <VersionNotice message={es.versionChanged} reload={es.reload} /> : null}

        {waitingResult && pending ? (
          failed ? (
            <>
              <p class="oc-notice" role="alert">
                {es.checkoutFailed}
              </p>
              <div class="oc-lines" />
              <footer class="oc-footer">
                <button type="button" class="oc-continue" onClick={() => checkout?.request(pending)}>
                  {es.retry}
                </button>
              </footer>
            </>
          ) : (
            <div class="oc-lines">
              <p class="oc-empty" role="status">
                {es.loading}
              </p>
            </div>
          )
        ) : null}

        {showCart ? (
          <CartView
            lines={state.cart.lines}
            notice={waitingStart && failed ? es.checkoutFailed : (view?.notice ?? state.notice)}
            action={waitingStart ? (failed ? 'retry' : 'loading') : 'continue'}
            onIncrease={(line) => store.setQuantity(line.key, line.quantity + 1)}
            onDecrease={(line) => store.setQuantity(line.key, line.quantity - 1)}
            onRemove={(line) => store.remove(line.key)}
            onSelect={(line, option, value) => store.select(line.key, option, value)}
            onContinue={() => {
              if (state.cart.lines.length === 0) return
              if (checkout) checkout.request({ type: 'start' })
              else store.startCheckout()
            }}
          />
        ) : null}

        <div key="checkout" ref={slotRef} style={{ display: 'contents' }} />
      </div>
    </div>
  )
}
