import {
  formatCLP,
  type CartInvalidItem,
  type Config,
  type Line,
  type OrderPreview,
  type Quote,
  type Shipping,
} from '@opencarrito/core'
import { es } from '../texts'
import { Notice } from './Notice'

type Props = {
  lines: Line[]
  config: Config
  shipping: Shipping
  gatewayId: string | null
  notice?: string | null
  submitting?: boolean
  mode?: 'review' | 'total-changed' | 'cart-invalid'
  preview?: OrderPreview | null
  quote?: Quote | null
  quoteStatus?: 'idle' | 'loading' | 'ready' | 'error'
  cartProblems?: CartInvalidItem[]
  titleRef?: { current: HTMLHeadingElement | null }
  onGatewayChange: (gatewayId: string) => void
  onPay: () => void
  onBack: () => void
  onConfirmTotal?: () => void
  onUpdateCart?: () => void
  onRetryQuote?: () => void
}

function problemMessage(item: CartInvalidItem): string {
  if (item.code === 'not_found') return es.notAvailable
  if (item.code === 'max_quantity_exceeded') return es.maxUnits(item.max_quantity ?? 0)
  return item.code
}

export function ReviewView({
  lines,
  config,
  shipping,
  gatewayId,
  notice,
  submitting = false,
  mode = 'review',
  preview,
  quote = null,
  quoteStatus = 'idle',
  cartProblems = [],
  titleRef,
  onGatewayChange,
  onPay,
  onBack,
  onConfirmTotal,
  onUpdateCart,
  onRetryQuote,
}: Props) {
  const problems = new Map(cartProblems.map((item) => [item.id, item]))
  const source =
    mode === 'total-changed' && preview
      ? preview
      : mode === 'review' && quoteStatus === 'ready' && quote
        ? quote
        : null

  const displayLines = source?.items
    ? source.items.map((item) => ({
        id: item.id,
        name: item.name,
        price: item.unit_price,
        quantity: item.quantity,
      }))
    : lines

  const shippingTotal = source
    ? source.shipping_total
    : shipping.method === 'delivery'
      ? config.shipping.delivery.cost
      : 0
  const cartSubtotal = source ? source.subtotal : displayLines.reduce((sum, line) => sum + line.price * line.quantity, 0)
  const total = source ? source.total : null

  const noGateways = config.gateways.length === 0
  const singleGateway = config.gateways.length === 1 ? config.gateways[0] : null
  const quoting = mode === 'review' && quoteStatus === 'loading'
  const quoteError = mode === 'review' && quoteStatus === 'error'
  const canPay =
    mode === 'review' &&
    quoteStatus === 'ready' &&
    total !== null &&
    !submitting &&
    !noGateways &&
    !!gatewayId

  return (
    <div class="oc-view">
      <h2 class="oc-step-title" tabindex={-1} ref={titleRef}>
        {es.reviewTitle}
      </h2>
      {mode === 'total-changed' ? (
        <Notice>{es.pricesChanged}</Notice>
      ) : quoteError ? (
        <Notice>{es.quoteFailed}</Notice>
      ) : notice ? (
        <Notice>{notice}</Notice>
      ) : null}
      {noGateways ? <Notice>{es.noGateways}</Notice> : null}

      {quoting ? <p class="oc-empty">{es.calculatingTotal}</p> : null}

      {!quoting ? (
        <div class="oc-lines">
          {displayLines.map((line) => {
            const problem = problems.get(line.id)
            return (
              <article class="oc-line" key={line.id}>
                <span />
                <div>
                  <h3 class="oc-line-name">{line.name}</h3>
                  <p class="oc-line-price">
                    {formatCLP(line.price)} × {line.quantity}
                  </p>
                  {problem ? <p class="oc-line-problem">{problemMessage(problem)}</p> : null}
                </div>
              </article>
            )
          })}
        </div>
      ) : null}

      {!quoting && (source || mode === 'cart-invalid') ? (
        <dl class="oc-totals">
          <div>
            <dt>{es.subtotal}</dt>
            <dd>{formatCLP(cartSubtotal)}</dd>
          </div>
          <div>
            <dt>{es.shipping}</dt>
            <dd>{shippingTotal === 0 ? es.shippingFree : formatCLP(shippingTotal)}</dd>
          </div>
          {total !== null ? (
            <div class="oc-total-row">
              <dt>{es.total}</dt>
              <dd>{formatCLP(total)}</dd>
            </div>
          ) : null}
        </dl>
      ) : null}

      {!quoting && !quoteError && !noGateways && singleGateway ? (
        <p class="oc-gateway-note">{es.payWith(singleGateway.label)}</p>
      ) : null}

      {!quoting && !quoteError && !noGateways && !singleGateway ? (
        <fieldset class="oc-fieldset">
          <legend class="oc-label">{es.gateway}</legend>
          {config.gateways.map((gateway) => (
            <label class="oc-radio" key={gateway.id}>
              <input
                type="radio"
                name="gateway"
                checked={gatewayId === gateway.id}
                onChange={() => onGatewayChange(gateway.id)}
              />
              {gateway.label}
            </label>
          ))}
        </fieldset>
      ) : null}

      <div class="oc-actions">
        {mode === 'cart-invalid' ? (
          <button type="button" class="oc-continue" onClick={onUpdateCart}>
            {es.updateCart}
          </button>
        ) : mode === 'total-changed' && total !== null ? (
          <button type="button" class="oc-continue" onClick={onConfirmTotal}>
            {es.confirmAndPay(total)}
          </button>
        ) : quoteError ? (
          <>
            <button type="button" class="oc-secondary" onClick={onBack}>
              {es.back}
            </button>
            <button type="button" class="oc-continue" onClick={onRetryQuote}>
              {es.retryQuote}
            </button>
          </>
        ) : (
          <>
            <button type="button" class="oc-secondary" onClick={onBack} disabled={submitting || quoting}>
              {es.back}
            </button>
            <button
              type="button"
              class="oc-continue"
              disabled={!canPay}
              onClick={onPay}
            >
              {submitting
                ? es.processing
                : quoting
                  ? es.calculatingTotal
                  : notice
                    ? es.tryAgain
                    : total !== null
                      ? es.pay(total)
                      : es.pay(0)}
            </button>
          </>
        )}
      </div>
    </div>
  )
}
