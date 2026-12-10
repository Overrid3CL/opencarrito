import type { Order } from '@opencarrito/core'
import { es } from '../texts'
import { Notice } from './Notice'

type Props = {
  variant: 'loading' | 'paid' | 'failed' | 'pending' | 'timeout' | 'expired'
  order?: Order | null
  notice?: string | null
  titleRef?: { current: HTMLHeadingElement | null }
  onRetry?: () => void
  onBackToCart?: () => void
}

export function ResultView({
  variant,
  order,
  notice,
  titleRef,
  onRetry,
  onBackToCart,
}: Props) {
  return (
    <div class="oc-view">
      <h2 class="oc-step-title" tabindex={-1} ref={titleRef}>
        {es.resultTitle}
      </h2>

      {variant === 'loading' ? <p class="oc-empty">{es.consultingOrder}</p> : null}

      {variant === 'paid' ? (
        <div class="oc-result">
          <p class="oc-result-lead">{es.thanks}</p>
          {order ? <p>{es.orderNumber(order.number)}</p> : null}
          <p>{es.confirmationEmail}</p>
        </div>
      ) : null}

      {variant === 'failed' ? (
        <div class="oc-result">
          <Notice>{es.paymentFailed}</Notice>
          {notice ? <Notice>{notice}</Notice> : null}
          <button type="button" class="oc-continue" onClick={onRetry}>
            {es.tryAgain}
          </button>
        </div>
      ) : null}

      {variant === 'pending' ? <p class="oc-empty">{es.confirmingPayment}</p> : null}

      {variant === 'timeout' ? <Notice>{es.paymentTimeout}</Notice> : null}

      {variant === 'expired' ? (
        <div class="oc-result">
          <Notice>{es.orderExpired}</Notice>
          <button type="button" class="oc-continue" onClick={onBackToCart}>
            {es.backToCart}
          </button>
        </div>
      ) : null}
    </div>
  )
}
