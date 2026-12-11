import {
  formatCLP,
  type CartInvalidItem,
  type Config,
  type Line,
  type OrderPreview,
  type Quote,
  type Shipping,
} from '@opencarrito/core'
import { useState } from 'preact/hooks'
import { es } from '../texts'
import { Field, inputA11y } from './Field'
import { Notice } from './Notice'
import { lineText } from './options'

type Props = {
  lines: Line[]
  config: Config
  shipping: Shipping
  gatewayId: string | null
  coupon?: string
  couponNote?: string | null
  notice?: string | null
  submitting?: boolean
  mode?: 'review' | 'total-changed' | 'cart-invalid'
  preview?: OrderPreview | null
  quote?: Quote | null
  quoteStatus?: 'idle' | 'loading' | 'ready' | 'error'
  cartProblems?: CartInvalidItem[]
  titleRef?: { current: HTMLHeadingElement | null }
  onGatewayChange: (gatewayId: string) => void
  onCouponChange?: (code: string) => void
  onPay: () => void
  onBack: () => void
  onConfirmTotal?: () => void
  onUpdateCart?: () => void
  onRetryQuote?: () => void
}

function problemMessage(item: CartInvalidItem): string {
  if (item.code === 'not_found') return es.notAvailable
  if (item.code === 'options_invalid') return es.optionUnavailable
  if (item.code === 'max_quantity_exceeded') return es.maxUnits(item.max_quantity ?? 0)
  return item.code
}

export function ReviewView({
  lines,
  config,
  shipping,
  gatewayId,
  coupon = '',
  couponNote = null,
  notice,
  submitting = false,
  mode = 'review',
  preview,
  quote = null,
  quoteStatus = 'idle',
  cartProblems = [],
  titleRef,
  onGatewayChange,
  onCouponChange,
  onPay,
  onBack,
  onConfirmTotal,
  onUpdateCart,
  onRetryQuote,
}: Props) {
  const [couponOpen, setCouponOpen] = useState(false)
  const [couponInput, setCouponInput] = useState(coupon)
  const problems = new Map<number, CartInvalidItem>()
  for (const item of cartProblems) if (!problems.has(item.index)) problems.set(item.index, item)
  const source =
    mode === 'total-changed' && preview
      ? preview
      : mode === 'review' && quoteStatus === 'ready' && quote
        ? quote
        : null

  // Sin cotización no hay precios, subtotal ni envío: solo lo que se compra.
  const displayLines = source
    ? source.items.map((item) => ({
        name: item.name,
        price: item.unit_price,
        quantity: item.quantity,
        options: (item.options ?? []).map((option) => `${option.name}: ${option.value}`).join(' · '),
      }))
    : lines.map((line) => ({
        name: line.name,
        price: 0,
        quantity: line.quantity,
        options: lineText(line),
      }))

  const shippingTotal = source?.shipping_total ?? 0
  const cartSubtotal = source?.subtotal ?? 0
  const total = source ? source.total : null

  const applied = source?.coupon?.applied ? source.coupon : null

  const noGateways = config.gateways.length === 0
  const singleGateway = config.gateways.length === 1 ? config.gateways[0] : null
  const quoting = mode === 'review' && quoteStatus === 'loading'
  const quoteError = mode === 'review' && quoteStatus === 'error'
  const couponForm = mode === 'review' && !applied && !quoteError && !!onCouponChange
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
          {displayLines.map((line, index) => {
            const problem = problems.get(index)
            return (
              <article class="oc-line" key={index}>
                <span />
                <div>
                  <h3 class="oc-line-name">{line.name}</h3>
                  {line.options ? <p class="oc-line-options">{line.options}</p> : null}
                  <p class="oc-line-price">
                    {source ? `${formatCLP(line.price)} × ${line.quantity}` : es.quantity(line.quantity)}
                  </p>
                  {problem ? <p class="oc-line-problem">{problemMessage(problem)}</p> : null}
                </div>
              </article>
            )
          })}
        </div>
      ) : null}

      {!quoting && source ? (
        <dl class="oc-totals">
          <div>
            <dt>{es.subtotal}</dt>
            <dd>{formatCLP(cartSubtotal)}</dd>
          </div>
          {applied ? (
            <div>
              <dt>{es.discount(applied.code)}</dt>
              <dd>
                −{formatCLP(source?.discount_total ?? 0)}
                {mode === 'review' ? (
                  <button type="button" onClick={() => onCouponChange?.('')}>
                    {es.removeCoupon}
                  </button>
                ) : null}
              </dd>
            </div>
          ) : null}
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

      {couponForm && !couponOpen && !couponNote ? (
        <button type="button" class="oc-secondary" onClick={() => setCouponOpen(true)}>
          {es.haveCoupon}
        </button>
      ) : null}
      {couponForm && (couponOpen || couponNote) ? (
        <form
          class="oc-field"
          onSubmit={(event) => {
            event.preventDefault()
            onCouponChange?.(couponInput)
          }}
        >
          <Field id="oc-coupon" label={es.couponCode} error={couponNote ?? undefined}>
            <input
              class="oc-input"
              value={couponInput}
              disabled={quoting}
              autoComplete="off"
              onInput={(event) => setCouponInput(event.currentTarget.value)}
              {...inputA11y('oc-coupon', couponNote ?? undefined)}
            />
          </Field>
          <button type="submit" class="oc-secondary" disabled={quoting || couponInput.trim() === ''}>
            {es.apply}
          </button>
        </form>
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
