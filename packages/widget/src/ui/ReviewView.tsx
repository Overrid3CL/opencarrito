import {
  expectedTotal,
  formatCLP,
  subtotal,
  type CartInvalidItem,
  type Config,
  type Line,
  type OrderPreview,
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
  cartProblems?: CartInvalidItem[]
  titleRef?: { current: HTMLHeadingElement | null }
  onGatewayChange: (gatewayId: string) => void
  onPay: () => void
  onBack: () => void
  onConfirmTotal?: () => void
  onUpdateCart?: () => void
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
  cartProblems = [],
  titleRef,
  onGatewayChange,
  onPay,
  onBack,
  onConfirmTotal,
  onUpdateCart,
}: Props) {
  const problems = new Map(cartProblems.map((item) => [item.id, item]))
  const displayLines =
    mode === 'total-changed' && preview
      ? preview.items.map((item) => ({
          id: item.id,
          name: item.name,
          price: item.unit_price,
          quantity: item.quantity,
        }))
      : lines

  const shippingTotal =
    mode === 'total-changed' && preview
      ? preview.shipping_total
      : shipping.method === 'delivery'
        ? config.shipping.delivery.cost
        : 0
  const cartSubtotal =
    mode === 'total-changed' && preview ? preview.subtotal : subtotal({ lines: displayLines })
  const total =
    mode === 'total-changed' && preview
      ? preview.total
      : expectedTotal({ lines }, config, shipping.method)

  const noGateways = config.gateways.length === 0
  const singleGateway = config.gateways.length === 1 ? config.gateways[0] : null

  return (
    <div class="oc-view">
      <h2 class="oc-step-title" tabindex={-1} ref={titleRef}>
        {es.reviewTitle}
      </h2>
      {mode === 'total-changed' ? (
        <Notice>{es.pricesChanged}</Notice>
      ) : notice ? (
        <Notice>{notice}</Notice>
      ) : null}
      {noGateways ? <Notice>{es.noGateways}</Notice> : null}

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

      <dl class="oc-totals">
        <div>
          <dt>{es.subtotal}</dt>
          <dd>{formatCLP(cartSubtotal)}</dd>
        </div>
        <div>
          <dt>{es.shipping}</dt>
          <dd>{shippingTotal === 0 ? es.shippingFree : formatCLP(shippingTotal)}</dd>
        </div>
        <div class="oc-total-row">
          <dt>{es.total}</dt>
          <dd>{formatCLP(total)}</dd>
        </div>
      </dl>

      {!noGateways && singleGateway ? (
        <p class="oc-gateway-note">{es.payWith(singleGateway.label)}</p>
      ) : null}

      {!noGateways && !singleGateway ? (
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
        ) : mode === 'total-changed' ? (
          <button type="button" class="oc-continue" onClick={onConfirmTotal}>
            {es.confirmAndPay(total)}
          </button>
        ) : (
          <>
            <button type="button" class="oc-secondary" onClick={onBack} disabled={submitting}>
              {es.back}
            </button>
            <button
              type="button"
              class="oc-continue"
              disabled={submitting || noGateways || !gatewayId}
              onClick={onPay}
            >
              {submitting ? es.processing : notice ? es.tryAgain : es.pay(total)}
            </button>
          </>
        )}
      </div>
    </div>
  )
}
