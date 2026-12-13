import { useEffect, useRef, useState } from 'preact/hooks'
import type { CheckoutView } from '../checkout-contract'
import type { CheckoutRunner } from '../checkout-runner'
import { buildReturnUrl } from '../return-url'
import { es } from '../texts'
import { DetailsView } from './DetailsView'
import { ResultView } from './ResultView'
import { ReviewView } from './ReviewView'

type Props = {
  runner: CheckoutRunner
  onChange: (view: CheckoutView) => void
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

/** Lo que la entrada dibuja alrededor del checkout: título del diálogo, indicador de pasos y Carrito. */
export function viewOf(step: string, notice: string | null): CheckoutView {
  const title =
    step === 'details' || step === 'loading-config'
      ? es.detailsTitle
      : step === 'review' ||
          step === 'submitting' ||
          step === 'total-changed' ||
          step === 'cart-invalid'
        ? es.reviewTitle
        : step.startsWith('result')
          ? es.resultTitle
          : null
  return {
    step,
    cart: step === 'cart',
    title,
    progress: step !== 'blocked' && !step.startsWith('result') ? stepIndicator(step) : null,
    notice,
  }
}

/** Pasos Datos, Resumen y Resultado. El paso Carrito lo dibuja la entrada, así que aquí no pinta nada. */
export function CheckoutApp({ runner, onChange }: Props) {
  const [checkout, setCheckout] = useState(runner.getState())
  const titleRef = useRef<HTMLHeadingElement>(null)

  useEffect(() => {
    const sync = () => {
      const next = runner.getState()
      setCheckout(next)
      // La entrada se entera antes de que este árbol pinte, para que no se vean los dos pasos a la vez.
      onChange(viewOf(next.step, next.notice))
    }
    sync()
    return runner.subscribe(sync)
  }, [runner, onChange])

  const step = checkout.step

  return (
    <>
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

      {checkout && step === 'details' && checkout.config ? (
        <DetailsView
          config={checkout.config}
          customer={checkout.customer}
          shipping={checkout.shipping}
          fieldErrors={checkout.fieldErrors}
          notice={checkout.notice}
          titleRef={titleRef}
          comunas={runner.comunas}
          onCustomerChange={(customer) => runner?.dispatch({ type: 'SET_CUSTOMER', customer })}
          onShippingChange={(shipping) => runner?.dispatch({ type: 'SET_SHIPPING', shipping })}
          invoice={checkout.invoice}
          onInvoiceChange={(invoice) => runner?.dispatch({ type: 'SET_INVOICE', invoice })}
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
          coupon={checkout.coupon}
          couponNote={checkout.couponNote}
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
          onCouponChange={(code) => runner?.dispatch({ type: 'SET_COUPON', code })}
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
    </>
  )
}
