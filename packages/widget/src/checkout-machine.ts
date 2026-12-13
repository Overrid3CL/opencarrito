import {
  EMPTY_INVOICE,
  applyCartProblems,
  applyPreview,
  buildOrderRequest,
  isComplete,
  orderFingerprint,
  requestItems,
  validateCheckout,
  type Cart,
  type CartInvalidItem,
  type Config,
  type CreateOrderRequest,
  type CreatedOrder,
  type Customer,
  type ErrorBody,
  type FieldErrors,
  type InvoiceForm,
  type Order,
  type OrderPreview,
  type PaymentSession,
  type Quote,
  type QuoteCoupon,
  type QuoteRequest,
  type Region,
  type Shipping,
} from '@opencarrito/core'
import type { ApiError } from './http'
import type { PendingOrder } from './session'
import { es } from './texts'

export type Step =
  | 'cart'
  | 'loading-config'
  | 'details'
  | 'review'
  | 'submitting'
  | 'total-changed'
  | 'cart-invalid'
  | 'redirecting'
  | 'result-loading'
  | 'result-paid'
  | 'result-failed'
  | 'result-pending'
  | 'result-timeout'
  | 'result-expired'
  | 'blocked'

export type CheckoutState = {
  step: Step
  cart: Cart
  config: Config | null
  customer: Customer
  shipping: Shipping
  gatewayId: string | null
  /** Código de cupón aplicado o en prueba (ya normalizado); vacío si no hay. */
  coupon: string
  /** Lo que el comprador escribió en «Necesito factura». Solo viaja si la tienda la ofrece y la casilla está marcada. */
  invoice: InvoiceForm
  /** Por qué el último código no se aplicó. */
  couponNote: string | null
  fieldErrors: FieldErrors
  notice: string | null
  pendingOrder: PendingOrder | null
  paymentInProgressRetries: number
  pollCount: number
  resultToken: string | null
  resultOrder: Order | null
  cartProblems: CartInvalidItem[]
  preview: OrderPreview | null
  quote: Quote | null
  quoteFingerprint: string | null
  quoteStatus: 'idle' | 'loading' | 'ready' | 'error'
  seen: string[]
  panelOpen: boolean
  returnUrl: string
  reloadConfigReason:
    | 'shipping_method_unavailable'
    | 'gateway_unavailable'
    | 'invoice_unavailable'
    | 'retry'
    | null
}

export type Effect =
  | { type: 'fetchConfig' }
  | { type: 'createQuote'; body: QuoteRequest }
  | { type: 'createOrder'; body: CreateOrderRequest }
  | { type: 'createPayment'; token: string; gateway: string; returnUrl: string }
  | { type: 'fetchOrder'; token: string }
  | { type: 'wait'; ms: number; resume: MachineEvent }
  | { type: 'navigate'; url: string }
  | { type: 'clearCart' }
  | { type: 'saveSession' }
  | { type: 'clearPendingOrder' }
  | {
      type: 'emit'
      name: 'order.created' | 'order.paid' | 'order.failed'
      data: Record<string, unknown>
    }
  | { type: 'focusTitle' }
  | { type: 'consoleError'; args: unknown[] }
  | { type: 'closePanel' }
  | { type: 'syncCart'; cart: Cart }

export type MachineEvent =
  | { type: 'START_CHECKOUT' }
  | { type: 'CONFIG_LOADED'; config: Config }
  | { type: 'CONFIG_FAILED'; error: ApiError }
  | { type: 'SET_CUSTOMER'; customer: Customer }
  | { type: 'SET_SHIPPING'; shipping: Shipping }
  | { type: 'SET_GATEWAY'; gatewayId: string }
  | { type: 'SET_COUPON'; code: string }
  | { type: 'SET_INVOICE'; invoice: InvoiceForm }
  | { type: 'DETAILS_CONTINUE' }
  | { type: 'BACK_TO_CART' }
  | { type: 'BACK_TO_DETAILS' }
  | { type: 'PAY'; returnUrl: string }
  | { type: 'ORDER_CREATED'; order: CreatedOrder }
  | { type: 'ORDER_FAILED'; error: ApiError }
  | { type: 'PAYMENT_CREATED'; session: PaymentSession }
  | { type: 'PAYMENT_FAILED'; error: ApiError }
  | { type: 'CONFIRM_TOTAL' }
  | { type: 'UPDATE_CART' }
  | { type: 'RETRY_PAY'; returnUrl: string }
  | { type: 'RETRY_QUOTE' }
  | { type: 'QUOTE_LOADED'; quote: Quote; fingerprint: string }
  | { type: 'QUOTE_FAILED'; error: ApiError; fingerprint: string }
  | { type: 'LOAD_RESULT'; token: string }
  | { type: 'POLL_ORDER' }
  | { type: 'RETRY_PAYMENT_IN_PROGRESS' }
  | { type: 'ORDER_LOADED'; order: Order }
  | { type: 'ORDER_LOAD_FAILED'; error: ApiError }
  | { type: 'CART_UPDATED'; cart: Cart }

export function initialCheckoutState(input: {
  cart: Cart
  customer?: Customer
  shipping?: Shipping
  gatewayId?: string | null
  coupon?: string
  invoice?: InvoiceForm
  pendingOrder?: PendingOrder | null
  seen?: string[]
  config?: Config | null
}): CheckoutState {
  return {
    step: 'cart',
    cart: input.cart,
    config: input.config ?? null,
    customer: input.customer ?? { email: '', name: '', phone: '', rut: '' },
    shipping:
      input.shipping ?? { method: 'delivery', line1: '', line2: '', comuna: '', region: '' },
    gatewayId: input.gatewayId ?? null,
    coupon: input.coupon ?? '',
    invoice: input.invoice ?? EMPTY_INVOICE,
    couponNote: null,
    fieldErrors: {},
    notice: null,
    pendingOrder: input.pendingOrder ?? null,
    paymentInProgressRetries: 0,
    pollCount: 0,
    resultToken: null,
    resultOrder: null,
    cartProblems: [],
    preview: null,
    quote: null,
    quoteFingerprint: null,
    quoteStatus: 'idle',
    seen: input.seen ?? [],
    panelOpen: false,
    returnUrl: '',
    reloadConfigReason: null,
  }
}

/** Con despacho la cotización lleva el destino: la tarifa depende de la comuna. */
function quoteRequest(cart: Cart, shipping: Shipping, coupon = ''): QuoteRequest {
  const body: QuoteRequest = { items: requestItems(cart), shipping: { method: shipping.method } }
  if (shipping.method === 'delivery') {
    body.shipping.address = { region: shipping.region as Region, comuna: shipping.comuna.trim() }
  }
  if (coupon !== '') body.coupon = coupon
  return body
}

/** Texto bajo el campo de cupón cuando el servidor no lo aplicó. */
function couponMessage(reason?: string, minSubtotal?: number): string {
  return reason === 'min_subtotal' && minSubtotal !== undefined
    ? es.couponMin(minSubtotal)
    : es.couponInvalid
}

/** Es el cuerpo de la petición: el runner lo calcula igual y así reconoce respuestas de un carrito viejo. */
export function quoteFingerprint(cart: Cart, shipping: Shipping, coupon = ''): string {
  return JSON.stringify(quoteRequest(cart, shipping, coupon))
}

function enterReview(
  state: CheckoutState,
  extras: Partial<CheckoutState> = {},
  extraEffects: Effect[] = [],
) {
  const fingerprint = quoteFingerprint(state.cart, state.shipping, state.coupon)
  const reuse =
    state.quoteStatus === 'ready' &&
    state.quote &&
    state.quoteFingerprint === fingerprint
  const next: CheckoutState = {
    ...state,
    couponNote: null,
    ...extras,
    step: 'review',
    panelOpen: true,
    quoteFingerprint: fingerprint,
    quoteStatus: reuse ? 'ready' : 'loading',
    quote: reuse ? state.quote : null,
    // `notice: null` en extras borra el aviso; solo sin la clave se conserva el que había.
    notice: reuse ? ('notice' in extras ? (extras.notice ?? null) : state.notice) : null,
  }
  const effects: Effect[] = [...extraEffects, { type: 'focusTitle' }]
  if (!reuse) effects.unshift({ type: 'createQuote', body: quoteRequest(state.cart, state.shipping, state.coupon) })
  return ok(next, effects)
}

/** Los datos de factura que viajan: solo si la tienda ofrece factura; con la casilla desmarcada no hay `invoice`. */
function activeInvoice(state: CheckoutState): InvoiceForm | undefined {
  return state.config?.invoice?.enabled ? state.invoice : undefined
}

function ok(state: CheckoutState, effects: Effect[] = []) {
  return { state, effects }
}

function defaultGateway(config: Config | null, current: string | null): string | null {
  if (!config || config.gateways.length === 0) return null
  if (current && config.gateways.some((gateway) => gateway.id === current)) return current
  return config.gateways[0]?.id ?? null
}

function normalizeShipping(config: Config, shipping: Shipping): Shipping {
  const delivery = config.shipping.delivery.enabled
  const pickup = config.shipping.pickup.enabled
  if (shipping.method === 'delivery' && !delivery && pickup) return { method: 'pickup' }
  if (shipping.method === 'pickup' && !pickup && delivery) {
    return { method: 'delivery', line1: '', line2: '', comuna: '', region: '' }
  }
  return shipping
}

function connectionMessage(error: ApiError): string {
  if (error.kind === 'network' || error.kind === 'timeout') {
    return 'No pudimos conectar. Revisa tu conexión e intenta de nuevo.'
  }
  if (error.kind === 'api' && (error.status === 429 || error.code === 'rate_limited')) {
    return 'Demasiados intentos. Espera un momento.'
  }
  if (error.kind === 'api' && error.code === 'gateway_error') {
    return 'El medio de pago no respondió'
  }
  if (
    error.kind === 'api' &&
    error.message &&
    error.code !== 'unknown' &&
    error.status < 500
  ) {
    return error.message
  }
  return 'Algo salió mal. Intenta de nuevo en unos minutos.'
}

function beginDetails(state: CheckoutState, config: Config, notice: string | null = null) {
  return ok(
    {
      ...state,
      config,
      shipping: normalizeShipping(config, state.shipping),
      gatewayId: defaultGateway(config, state.gatewayId),
      step: 'details',
      notice,
      reloadConfigReason: null,
      panelOpen: true,
    },
    [{ type: 'focusTitle' }],
  )
}

function createOrderEffects(state: CheckoutState, total: number) {
  const body = buildOrderRequest(
    state.cart,
    state.customer,
    state.shipping,
    total,
    state.coupon,
    activeInvoice(state),
  )
  return ok(
    {
      ...state,
      step: 'submitting',
      notice: null,
      paymentInProgressRetries: 0,
    },
    [{ type: 'createOrder', body }],
  )
}

function createPaymentEffects(state: CheckoutState) {
  const gateway = state.gatewayId
  const token = state.pendingOrder?.token
  if (!gateway || !token) {
    return ok({
      ...state,
      step: 'review',
      notice: 'Algo salió mal. Intenta de nuevo en unos minutos.',
    })
  }
  return ok(
    { ...state, step: 'submitting', notice: null },
    [{ type: 'createPayment', token, gateway, returnUrl: state.returnUrl }],
  )
}

export function reduce(
  state: CheckoutState,
  event: MachineEvent,
): { state: CheckoutState; effects: Effect[] } {
  switch (event.type) {
    case 'CART_UPDATED': {
      // Mientras se envía el pedido, el carrito que se cobra es el que ya salió.
      if (state.step === 'submitting' || state.step === 'redirecting') return ok(state)
      if (state.step === 'review' || state.step === 'total-changed' || state.step === 'cart-invalid') {
        const fresh = {
          ...state,
          cart: event.cart,
          quote: null,
          quoteFingerprint: null,
          quoteStatus: 'idle' as const,
          cartProblems: [],
          preview: null,
        }
        if (event.cart.lines.length === 0 || !isComplete(event.cart)) {
          return ok({ ...fresh, step: 'cart', notice: null }, [{ type: 'focusTitle' }])
        }
        return enterReview(fresh, { notice: null })
      }
      return ok({ ...state, cart: event.cart })
    }

    case 'SET_CUSTOMER':
      return ok({ ...state, customer: event.customer })

    case 'SET_SHIPPING':
      return ok({ ...state, shipping: event.shipping })

    case 'SET_GATEWAY':
      return ok({ ...state, gatewayId: event.gatewayId })

    case 'SET_INVOICE':
      return ok({ ...state, invoice: event.invoice })

    case 'SET_COUPON': {
      if (state.step !== 'review') return ok(state)
      const coupon = event.code.trim().toUpperCase()
      if (coupon === state.coupon && coupon !== '') return ok(state)
      return ok(
        {
          ...state,
          coupon,
          couponNote: null,
          quote: null,
          quoteFingerprint: quoteFingerprint(state.cart, state.shipping, coupon),
          quoteStatus: 'loading',
          notice: null,
        },
        [{ type: 'createQuote', body: quoteRequest(state.cart, state.shipping, coupon) }, { type: 'saveSession' }],
      )
    }

    case 'START_CHECKOUT': {
      if (state.cart.lines.length === 0 || !isComplete(state.cart)) return ok(state)
      if (state.config) return beginDetails(state, state.config)
      return ok(
        { ...state, step: 'loading-config', panelOpen: true, notice: null },
        [{ type: 'fetchConfig' }, { type: 'focusTitle' }],
      )
    }

    case 'CONFIG_LOADED': {
      if (state.reloadConfigReason === 'shipping_method_unavailable') {
        return beginDetails(
          state,
          event.config,
          'Ese método de entrega ya no está disponible. Elige otro.',
        )
      }
      if (state.reloadConfigReason === 'invoice_unavailable') {
        // La tienda dejó de ofrecer factura: se vuelve a Datos sin la casilla y sin los datos de factura.
        return beginDetails(
          { ...state, invoice: { ...state.invoice, requested: false } },
          event.config,
          es.invoiceUnavailable,
        )
      }
      if (state.reloadConfigReason === 'gateway_unavailable') {
        const withConfig = {
          ...state,
          config: event.config,
          shipping: normalizeShipping(event.config, state.shipping),
          gatewayId: defaultGateway(event.config, state.gatewayId),
          reloadConfigReason: null as CheckoutState['reloadConfigReason'],
        }
        return enterReview(withConfig, {
          notice: 'Ese medio de pago ya no está disponible. Elige otro.',
        })
      }
      if (state.reloadConfigReason === 'retry') {
        const withConfig = {
          ...state,
          config: event.config,
          shipping: normalizeShipping(event.config, state.shipping),
          gatewayId: defaultGateway(event.config, state.gatewayId),
          reloadConfigReason: null as CheckoutState['reloadConfigReason'],
        }
        return enterReview(withConfig, { notice: null })
      }
      if (state.step === 'loading-config' || state.step === 'cart') {
        return beginDetails(state, event.config)
      }
      return ok({
        ...state,
        config: event.config,
        gatewayId: defaultGateway(event.config, state.gatewayId),
      })
    }

    case 'CONFIG_FAILED': {
      const cleared = { ...state, reloadConfigReason: null as CheckoutState['reloadConfigReason'] }
      if (state.reloadConfigReason === 'retry') {
        return ok(
          {
            ...cleared,
            step: 'result-failed',
            notice: connectionMessage(event.error),
            panelOpen: true,
          },
          [{ type: 'focusTitle' }],
        )
      }
      if (event.error.kind === 'api' && (event.error.status === 401 || event.error.status === 403)) {
        return ok(
          { ...cleared, step: 'blocked', panelOpen: true },
          [
            {
              type: 'consoleError',
              args: [`[opencarrito] ${event.error.code}`, event.error.message],
            },
            { type: 'focusTitle' },
          ],
        )
      }
      return ok({
        ...cleared,
        step: 'cart',
        notice: connectionMessage(event.error),
        panelOpen: true,
      })
    }

    case 'DETAILS_CONTINUE': {
      if (state.step !== 'details') return ok(state)
      if (!isComplete(state.cart)) return ok({ ...state, step: 'cart', notice: null }, [{ type: 'focusTitle' }])
      const errors = validateCheckout(state.customer, state.shipping, activeInvoice(state))
      if (Object.keys(errors).length > 0) return ok({ ...state, fieldErrors: errors })
      return enterReview(
        {
          ...state,
          fieldErrors: {},
          gatewayId: defaultGateway(state.config, state.gatewayId),
        },
        { notice: null },
        [{ type: 'saveSession' }],
      )
    }

    case 'BACK_TO_CART':
      return ok({ ...state, step: 'cart', notice: null, fieldErrors: {} }, [{ type: 'focusTitle' }])

    case 'BACK_TO_DETAILS':
      return ok({ ...state, step: 'details', notice: null }, [{ type: 'focusTitle' }])

    case 'PAY': {
      // Doble clic: en submitting se ignora.
      if (state.step === 'submitting') return ok(state)
      if (state.step !== 'review' && state.step !== 'result-failed') return ok(state)
      if (!state.config || !state.gatewayId || state.config.gateways.length === 0) return ok(state)
      const config = state.config

      const next = {
        ...state,
        config,
        returnUrl: event.returnUrl,
        paymentInProgressRetries: 0,
        notice: null,
      }
      const fingerprint = orderFingerprint(
        next.cart,
        next.customer,
        next.shipping,
        next.coupon,
        activeInvoice(next),
      )
      if (next.pendingOrder && next.pendingOrder.fingerprint === fingerprint) {
        return createPaymentEffects(next)
      }
      if (state.quoteStatus !== 'ready' || !state.quote) return ok(state)
      return createOrderEffects(next, state.quote.total)
    }

    case 'RETRY_QUOTE': {
      if (state.step !== 'review') return ok(state)
      const fingerprint = quoteFingerprint(state.cart, state.shipping, state.coupon)
      return ok(
        {
          ...state,
          quote: null,
          quoteFingerprint: fingerprint,
          quoteStatus: 'loading',
          notice: null,
        },
        [{ type: 'createQuote', body: quoteRequest(state.cart, state.shipping, state.coupon) }],
      )
    }

    case 'QUOTE_LOADED': {
      if (state.step !== 'review' || state.quoteStatus !== 'loading') return ok(state)
      if (state.quoteFingerprint !== event.fingerprint) return ok(state)
      const coupon: QuoteCoupon | null | undefined = event.quote.coupon
      if (state.coupon !== '' && coupon && !coupon.applied) {
        // El servidor no aplicó el código: los totales ya son los de «sin cupón».
        return ok(
          {
            ...state,
            quote: event.quote,
            quoteStatus: 'ready',
            notice: null,
            coupon: '',
            couponNote: couponMessage(coupon.reason, coupon.min_subtotal),
            quoteFingerprint: quoteFingerprint(state.cart, state.shipping),
          },
          [{ type: 'saveSession' }],
        )
      }
      return ok({
        ...state,
        quote: event.quote,
        quoteStatus: 'ready',
        notice: null,
      })
    }

    case 'QUOTE_FAILED':
      return handleQuoteFailed(state, event.error, event.fingerprint)

    case 'RETRY_PAY': {
      // «Intentar de nuevo» nunca inicia el pago solo: lleva al Resumen.
      if (state.step !== 'result-failed') return ok(state)
      if (state.config) {
        const withConfig = {
          ...state,
          returnUrl: event.returnUrl || state.returnUrl,
          shipping: normalizeShipping(state.config, state.shipping),
          gatewayId: defaultGateway(state.config, state.gatewayId),
        }
        return enterReview(withConfig, { notice: null })
      }
      return ok(
        {
          ...state,
          step: 'loading-config',
          reloadConfigReason: 'retry',
          notice: null,
          returnUrl: event.returnUrl || state.returnUrl,
          panelOpen: true,
        },
        [{ type: 'fetchConfig' }, { type: 'focusTitle' }],
      )
    }

    case 'CONFIRM_TOTAL': {
      if (state.step !== 'total-changed' || !state.preview) return ok(state)
      return createOrderEffects(state, state.preview.total)
    }

    case 'ORDER_CREATED': {
      if (state.step !== 'submitting') return ok(state)
      const fingerprint = orderFingerprint(
        state.cart,
        state.customer,
        state.shipping,
        state.coupon,
        activeInvoice(state),
      )
      const pendingOrder: PendingOrder = {
        token: event.order.token,
        number: event.order.number,
        total: event.order.total,
        fingerprint,
      }
      const next = { ...state, pendingOrder }
      const payment = createPaymentEffects(next)
      return ok(payment.state, [
        { type: 'saveSession' },
        {
          type: 'emit',
          name: 'order.created',
          data: { number: event.order.number, total: event.order.total },
        },
        ...payment.effects,
      ])
    }

    case 'ORDER_FAILED':
      return handleOrderFailed(state, event.error)

    case 'PAYMENT_CREATED': {
      if (state.step !== 'submitting') return ok(state)
      return ok(
        { ...state, step: 'redirecting' },
        [{ type: 'navigate', url: event.session.redirect_url }, { type: 'focusTitle' }],
      )
    }

    case 'PAYMENT_FAILED':
      return handlePaymentFailed(state, event.error)

    case 'UPDATE_CART': {
      if (state.step !== 'cart-invalid') return ok(state)
      const cart = applyCartProblems(state.cart, state.cartProblems)
      return ok(
        {
          ...state,
          cart,
          step: 'cart',
          cartProblems: [],
          pendingOrder: null,
          notice: null,
        },
        [
          { type: 'syncCart', cart },
          { type: 'clearPendingOrder' },
          { type: 'focusTitle' },
        ],
      )
    }

    case 'LOAD_RESULT': {
      if (state.seen.includes(event.token)) {
        return ok({ ...state, panelOpen: false })
      }
      return ok(
        {
          ...state,
          step: 'result-loading',
          resultToken: event.token,
          panelOpen: true,
          pollCount: 0,
          notice: null,
        },
        [{ type: 'fetchOrder', token: event.token }, { type: 'focusTitle' }],
      )
    }

    case 'POLL_ORDER': {
      if (state.step !== 'result-pending' || !state.resultToken) return ok(state)
      return ok(state, [{ type: 'fetchOrder', token: state.resultToken }])
    }

    case 'RETRY_PAYMENT_IN_PROGRESS': {
      if (state.step !== 'submitting') return ok(state)
      return createPaymentEffects(state)
    }

    case 'ORDER_LOADED':
      return handleOrderLoaded(state, event.order)

    case 'ORDER_LOAD_FAILED': {
      if (event.error.kind === 'api' && event.error.status === 404) {
        return ok(
          { ...state, step: 'cart', panelOpen: false, resultToken: null },
          [{ type: 'closePanel' }],
        )
      }
      return ok({
        ...state,
        step: 'result-timeout',
        notice: connectionMessage(event.error),
      })
    }

    default:
      return ok(state)
  }
}

/** Vuelve a Datos con el motivo bajo la comuna; al cambiarla y continuar se cotiza de nuevo. */
function destinationUnavailable(state: CheckoutState, reason?: string) {
  const message = reason === 'too_heavy' ? es.destinationTooHeavy : es.destinationNoZone
  return ok(
    {
      ...state,
      step: 'details' as const,
      quote: null,
      quoteFingerprint: null,
      quoteStatus: 'idle' as const,
      fieldErrors: { 'shipping.address.comuna': message },
      notice: null,
    },
    [{ type: 'focusTitle' }] as Effect[],
  )
}

function handleQuoteFailed(state: CheckoutState, error: ApiError, fingerprint: string) {
  if (state.step !== 'review' || state.quoteStatus !== 'loading') return ok(state)
  if (state.quoteFingerprint !== fingerprint) return ok(state)

  if (error.kind === 'api' && error.code === 'cart_invalid') {
    return ok(
      {
        ...state,
        step: 'cart-invalid',
        quoteStatus: 'idle',
        quote: null,
        cartProblems: error.body.items ?? [],
      },
      [{ type: 'focusTitle' }],
    )
  }
  if (error.kind === 'api' && error.code === 'shipping_destination_unavailable') {
    return destinationUnavailable(state, error.body.reason)
  }
  if (error.kind === 'api' && error.code === 'shipping_method_unavailable') {
    return ok(
      {
        ...state,
        step: 'loading-config',
        quoteStatus: 'idle',
        quote: null,
        reloadConfigReason: 'shipping_method_unavailable',
      },
      [{ type: 'fetchConfig' }],
    )
  }
  return ok({
    ...state,
    quoteStatus: 'error',
    quote: null,
    notice: null,
  }, [{ type: 'focusTitle' }])
}

function handleOrderFailed(state: CheckoutState, error: ApiError) {
  if (state.step !== 'submitting') return ok(state)

  if (error.kind !== 'api') {
    return ok({
      ...state,
      step: 'review',
      notice: connectionMessage(error),
    }, [{ type: 'focusTitle' }])
  }

  const body: ErrorBody = error.body
  switch (error.code) {
    case 'total_changed': {
      if (!body.preview) break
      const cart = applyPreview(state.cart, body.preview)
      return ok(
        {
          ...state,
          step: 'total-changed',
          cart,
          preview: body.preview,
          quote: body.preview,
          quoteFingerprint: quoteFingerprint(cart, state.shipping, state.coupon),
          quoteStatus: 'ready',
          notice: 'Los precios cambiaron',
        },
        [{ type: 'syncCart', cart }, { type: 'focusTitle' }],
      )
    }
    case 'coupon_invalid':
      // El pedido no se creó: se vuelve al Resumen sin el cupón y se cotiza de nuevo.
      return enterReview(
        { ...state, coupon: '' },
        { couponNote: couponMessage(body.reason, body.min_subtotal), notice: null },
        [{ type: 'saveSession' }],
      )
    case 'cart_invalid':
      return ok(
        {
          ...state,
          step: 'cart-invalid',
          cartProblems: body.items ?? [],
        },
        [{ type: 'focusTitle' }],
      )
    case 'validation_failed':
      // La tienda dejó de ofrecer factura mientras el comprador estaba aquí: se recarga la configuración.
      if (body.fields && 'invoice' in body.fields) {
        return ok(
          { ...state, step: 'loading-config', reloadConfigReason: 'invoice_unavailable' },
          [{ type: 'fetchConfig' }],
        )
      }
      return ok(
        {
          ...state,
          step: 'details',
          fieldErrors: body.fields ?? {},
          notice: null,
        },
        [{ type: 'focusTitle' }],
      )
    case 'shipping_destination_unavailable':
      return destinationUnavailable(state, body.reason)
    case 'shipping_method_unavailable':
      return ok(
        {
          ...state,
          step: 'loading-config',
          reloadConfigReason: 'shipping_method_unavailable',
        },
        [{ type: 'fetchConfig' }],
      )
    default:
      break
  }

  return reviewError(state, error)
}

function handlePaymentFailed(state: CheckoutState, error: ApiError) {
  if (state.step !== 'submitting') return ok(state)

  if (error.kind !== 'api') {
    return ok({
      ...state,
      step: 'review',
      notice: connectionMessage(error),
    }, [{ type: 'focusTitle' }])
  }

  switch (error.code) {
    case 'order_not_payable':
      return ok(
        {
          ...state,
          step: 'review',
          pendingOrder: null,
          notice: error.message || 'El pedido ya no se puede pagar. Intenta de nuevo.',
        },
        [{ type: 'clearPendingOrder' }, { type: 'focusTitle' }],
      )
    case 'payment_in_progress':
      if (state.paymentInProgressRetries < 1) {
        return ok(
          { ...state, paymentInProgressRetries: state.paymentInProgressRetries + 1 },
          [{ type: 'wait', ms: 1500, resume: { type: 'RETRY_PAYMENT_IN_PROGRESS' } }],
        )
      }
      return ok({
        ...state,
        step: 'review',
        notice: 'Hay un pago en curso. Espera unos minutos e intenta de nuevo.',
      }, [{ type: 'focusTitle' }])
    case 'gateway_unavailable':
      return ok(
        {
          ...state,
          step: 'loading-config',
          reloadConfigReason: 'gateway_unavailable',
        },
        [{ type: 'fetchConfig' }],
      )
    case 'gateway_error':
      return ok({
        ...state,
        step: 'review',
        notice: 'El medio de pago no respondió',
      }, [{ type: 'focusTitle' }])
    default:
      break
  }

  return reviewError(state, error)
}

function reviewError(state: CheckoutState, error: ApiError) {
  const notice = connectionMessage(error)
  const effects: Effect[] = [{ type: 'focusTitle' }]
  if (error.kind === 'api') {
    effects.unshift({ type: 'consoleError', args: ['[opencarrito]', error.status, error.code] })
  }
  return ok({ ...state, step: 'review', notice }, effects)
}

function handleOrderLoaded(state: CheckoutState, order: Order) {
  if (state.step !== 'result-loading' && state.step !== 'result-pending') return ok(state)

  if (order.status === 'paid') {
    const seen = state.resultToken ? [...new Set([...state.seen, state.resultToken])] : state.seen
    const cart = { lines: [] as Cart['lines'] }
    return ok(
      {
        ...state,
        step: 'result-paid',
        resultOrder: order,
        pendingOrder: null,
        coupon: '',
        couponNote: null,
        seen,
        cart,
      },
      [
        { type: 'clearCart' },
        { type: 'clearPendingOrder' },
        { type: 'saveSession' },
        { type: 'syncCart', cart },
        { type: 'emit', name: 'order.paid', data: { number: order.number, total: order.total } },
        { type: 'focusTitle' },
      ],
    )
  }

  if (order.status === 'expired' || order.status === 'cancelled') {
    return ok(
      {
        ...state,
        step: 'result-expired',
        resultOrder: order,
        pendingOrder: null,
      },
      [{ type: 'clearPendingOrder' }, { type: 'focusTitle' }],
    )
  }

  if (order.status === 'pending_payment') {
    const payment = order.last_payment_status
    if (payment === 'failed' || payment === 'cancelled' || payment === 'expired') {
      return ok(
        { ...state, step: 'result-failed', resultOrder: order },
        [
          {
            type: 'emit',
            name: 'order.failed',
            data: { number: order.number, reason: payment },
          },
          { type: 'focusTitle' },
        ],
      )
    }

    // pending / created / missing: poll until timeout (máximo 20 consultas)
    const nextCount = state.pollCount + 1
    if (nextCount >= 20) {
      return ok(
        { ...state, step: 'result-timeout', resultOrder: order, pollCount: nextCount },
        [{ type: 'focusTitle' }],
      )
    }

    return ok(
      {
        ...state,
        step: 'result-pending',
        resultOrder: order,
        pollCount: nextCount,
      },
      [{ type: 'wait', ms: 3000, resume: { type: 'POLL_ORDER' } }],
    )
  }

  return ok({ ...state, step: 'result-timeout', resultOrder: order })
}
