import { useEffect, useRef, useState } from 'preact/hooks'
import type { CheckoutRunner } from '../checkout-runner'
import { buildReturnUrl } from '../return-url'
import type { Store } from '../store'
import { es } from '../texts'
import { CartView } from './CartView'
import { DetailsView } from './DetailsView'
import { ResultView } from './ResultView'
import { ReviewView } from './ReviewView'
import { Steps } from './Steps'
import { bindDialogFocus } from './focus'
import { IconClose } from './icons'

type Props = {
  store: Store
  testMode: boolean
  runner?: CheckoutRunner
}

function stepIndicator(
  step: string,
): 'cart' | 'details' | 'review' {
  if (step === 'details' || step === 'loading-config') return 'details'
  if (
    step === 'review' ||
    step === 'submitting' ||
    step === 'total-changed' ||
    step === 'cart-invalid' ||
    step === 'redirecting'
  ) {
    return 'review'
  }
  return 'cart'
}

export function App({ store, testMode, runner }: Props) {
  const [state, setState] = useState(store.getState())
  const [checkout, setCheckout] = useState(runner?.getState() ?? null)
  const dialogRef = useRef<HTMLDivElement>(null)
  const titleRef = useRef<HTMLHeadingElement>(null)

  useEffect(() => store.subscribe(() => setState(store.getState())), [store])
  useEffect(() => {
    if (!runner) return
    setCheckout(runner.getState())
    return runner.subscribe(() => setCheckout(runner.getState()))
  }, [runner])

  useEffect(() => {
    if (!state.open) return
    const dialog = dialogRef.current
    if (!dialog) return
    const returnTo = document.activeElement
    return bindDialogFocus(dialog, returnTo, () => store.close())
  }, [state.open, store])

  useEffect(() => {
    if (!checkout || !state.open) return
    titleRef.current?.focus()
  }, [checkout?.step, state.open])

  if (!state.open) return null

  const step = checkout?.step ?? 'cart'
  const showCart = step === 'cart' || !checkout
  const ariaLabel =
    step === 'details' || step === 'loading-config'
      ? es.detailsTitle
      : step === 'review' ||
          step === 'submitting' ||
          step === 'total-changed' ||
          step === 'cart-invalid'
        ? es.reviewTitle
        : step.startsWith('result')
          ? es.resultTitle
          : es.cartTitle

  return (
    <div class="oc-overlay">
      <div
        class="oc-panel"
        role="dialog"
        aria-modal="true"
        aria-label={ariaLabel}
        tabIndex={-1}
        ref={dialogRef}
      >
        <header class="oc-header">
          <h2>{ariaLabel}</h2>
          <button type="button" class="oc-close" data-oc-close onClick={() => store.close()}>
            <IconClose />
            {es.close}
          </button>
        </header>
        {testMode ? <p class="oc-test">{es.testMode}</p> : null}
        {checkout && step !== 'blocked' && !step.startsWith('result') ? (
          <Steps current={stepIndicator(step)} />
        ) : null}

        {step === 'blocked' ? (
          <div class="oc-view">
            <h2 class="oc-step-title" tabindex={-1} ref={titleRef}>
              {es.storeUnavailable}
            </h2>
          </div>
        ) : null}

        {step === 'loading-config' || step === 'redirecting' ? (
          <div class="oc-view">
            <h2 class="oc-step-title" tabindex={-1} ref={titleRef}>
              {step === 'redirecting' ? es.redirecting : es.loading}
            </h2>
            <p class="oc-empty">{step === 'redirecting' ? es.redirecting : es.loading}</p>
          </div>
        ) : null}

        {showCart ? (
          <CartView
            lines={state.cart.lines}
            notice={checkout?.notice ?? state.notice}
            onIncrease={(line) => store.setQuantity(line.key, line.quantity + 1)}
            onDecrease={(line) => store.setQuantity(line.key, line.quantity - 1)}
            onRemove={(line) => store.remove(line.key)}
            onSelect={(line, option, value) => store.select(line.key, option, value)}
            onContinue={() => {
              if (state.cart.lines.length === 0) return
              store.startCheckout()
            }}
          />
        ) : null}

        {checkout && step === 'details' && checkout.config ? (
          <DetailsView
            config={checkout.config}
            customer={checkout.customer}
            shipping={checkout.shipping}
            fieldErrors={checkout.fieldErrors}
            notice={checkout.notice}
            titleRef={titleRef}
            onCustomerChange={(customer) => runner?.dispatch({ type: 'SET_CUSTOMER', customer })}
            onShippingChange={(shipping) => runner?.dispatch({ type: 'SET_SHIPPING', shipping })}
            onContinue={() => runner?.dispatch({ type: 'DETAILS_CONTINUE' })}
            onBack={() => runner?.dispatch({ type: 'BACK_TO_CART' })}
          />
        ) : null}

        {checkout &&
        checkout.config &&
        (step === 'review' ||
          step === 'submitting' ||
          step === 'total-changed' ||
          step === 'cart-invalid') ? (
          <ReviewView
            lines={checkout.cart.lines}
            config={checkout.config}
            shipping={checkout.shipping}
            gatewayId={checkout.gatewayId}
            notice={checkout.notice}
            submitting={step === 'submitting'}
            mode={
              step === 'total-changed'
                ? 'total-changed'
                : step === 'cart-invalid'
                  ? 'cart-invalid'
                  : 'review'
            }
            preview={checkout.preview}
            quote={checkout.quote}
            quoteStatus={checkout.quoteStatus}
            cartProblems={checkout.cartProblems}
            titleRef={titleRef}
            onGatewayChange={(gatewayId) => runner?.dispatch({ type: 'SET_GATEWAY', gatewayId })}
            onPay={() => runner?.dispatch({ type: 'PAY', returnUrl: buildReturnUrl() })}
            onBack={() => runner?.dispatch({ type: 'BACK_TO_DETAILS' })}
            onConfirmTotal={() => runner?.dispatch({ type: 'CONFIRM_TOTAL' })}
            onUpdateCart={() => runner?.dispatch({ type: 'UPDATE_CART' })}
            onRetryQuote={() => runner?.dispatch({ type: 'RETRY_QUOTE' })}
          />
        ) : null}

        {checkout && step.startsWith('result') ? (
          <ResultView
            variant={
              step === 'result-loading'
                ? 'loading'
                : step === 'result-paid'
                  ? 'paid'
                  : step === 'result-failed'
                    ? 'failed'
                    : step === 'result-pending'
                      ? 'pending'
                      : step === 'result-timeout'
                        ? 'timeout'
                        : 'expired'
            }
            order={checkout.resultOrder}
            notice={checkout.notice}
            titleRef={titleRef}
            onRetry={() =>
              runner?.dispatch({ type: 'RETRY_PAY', returnUrl: buildReturnUrl() })
            }
            onBackToCart={() => runner?.dispatch({ type: 'BACK_TO_CART' })}
          />
        ) : null}
      </div>
    </div>
  )
}
