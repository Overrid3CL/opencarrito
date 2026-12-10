import { useEffect, useRef, useState } from 'preact/hooks'
import type { CheckoutRunner } from '../checkout-runner'
import type { Store } from '../store'
import { es } from '../texts'
import { CartView } from './CartView'
import { bindDialogFocus } from './focus'
import { IconClose } from './icons'

type Props = {
  store: Store
  testMode: boolean
  runner?: CheckoutRunner
}

export function App({ store, testMode, runner: _runner }: Props) {
  const [state, setState] = useState(store.getState())
  const dialogRef = useRef<HTMLDivElement>(null)

  useEffect(() => store.subscribe(() => setState(store.getState())), [store])

  useEffect(() => {
    if (!state.open) return
    const dialog = dialogRef.current
    if (!dialog) return
    const returnTo = document.activeElement
    return bindDialogFocus(dialog, returnTo, () => store.close())
  }, [state.open, store])

  if (!state.open) return null

  return (
    <div class="oc-overlay">
      <div
        class="oc-panel"
        role="dialog"
        aria-modal="true"
        aria-label={es.cartTitle}
        tabIndex={-1}
        ref={dialogRef}
      >
        <header class="oc-header">
          <h2>{es.cartTitle}</h2>
          <button type="button" class="oc-close" data-oc-close onClick={() => store.close()}>
            <IconClose />
            {es.close}
          </button>
        </header>
        {testMode ? <p class="oc-test">{es.testMode}</p> : null}
        <CartView
          lines={state.cart.lines}
          notice={state.notice}
          onIncrease={(line) => store.setQuantity(line.id, line.quantity + 1)}
          onDecrease={(line) => store.setQuantity(line.id, line.quantity - 1)}
          onRemove={(line) => store.remove(line.id)}
          onContinue={() => {
            if (state.cart.lines.length === 0) return
            store.startCheckout()
          }}
        />
      </div>
    </div>
  )
}
