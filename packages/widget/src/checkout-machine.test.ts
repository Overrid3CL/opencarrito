import {
  orderFingerprint,
  type Config,
  type CreatedOrder,
  type Order,
  type PaymentSession,
} from '@opencarrito/core'
import { describe, expect, it } from 'vitest'
import {
  initialCheckoutState,
  quoteFingerprint,
  reduce,
  type CheckoutState,
  type MachineEvent,
} from './checkout-machine'
import type { ApiError } from './http'

const config: Config = {
  store: { name: 'Poleras Ñuñoa' },
  livemode: false,
  currency: 'CLP',
  shipping: {
    delivery: { enabled: true, mode: 'flat', cost: 3990 },
    pickup: { enabled: true, instructions: 'Retiro en tienda' },
  },
  gateways: [{ id: 'fake', label: 'Pago simulado' }],
}

const cart = {
  lines: [{ id: 'polera-negra', key: 'polera-negra', selected: {}, name: 'Polera negra', price: 12990, quantity: 2 }],
}

const customer = {
  email: 'ana@example.com',
  name: 'Ana Rojas',
  phone: '+56912345678',
  rut: '12345678-5',
}

const shipping = {
  method: 'delivery' as const,
  line1: 'Av. Siempre Viva 742',
  line2: '',
  comuna: 'Ñuñoa',
  region: 'RM',
}

const token = 'a'.repeat(43)
const returnUrl = 'https://shop.example/checkout'

function base(overrides: Partial<CheckoutState> = {}): CheckoutState {
  return {
    ...initialCheckoutState({ cart, customer, shipping, config }),
    gatewayId: 'fake',
    ...overrides,
  }
}

function apiError(
  status: number,
  code: string,
  body: ApiError extends { kind: 'api'; body: infer B } ? Partial<B> & { code?: string } : never = {},
): ApiError {
  return {
    kind: 'api',
    status,
    code,
    message: body.message ?? code,
    body: { code, ...body },
  }
}

function sampleQuote(overrides: Partial<import('@opencarrito/core').Quote> = {}): import('@opencarrito/core').Quote {
  return {
    currency: 'CLP',
    subtotal: 25980,
    discount_total: 0,
    shipping_total: 3990,
    total: 29970,
    tax_included: 4786,
    items: [
      {
        id: 'polera-negra',
        name: 'Polera negra',
        unit_price: 12990,
        quantity: 2,
        options: [],
        total: 25980,
      },
    ],
    ...overrides,
  }
}

function withQuote(state: CheckoutState): CheckoutState {
  return {
    ...state,
    quote: sampleQuote(),
    quoteFingerprint: quoteFingerprint(state.cart, state.shipping),
    quoteStatus: 'ready',
  }
}

function createdOrder(overrides: Partial<CreatedOrder> = {}): CreatedOrder {
  return {
    token,
    number: 12,
    status: 'pending_payment',
    livemode: false,
    currency: 'CLP',
    subtotal: 25980,
    discount_total: 0,
    shipping_total: 3990,
    total: 29970,
    tax_included: 4786,
    items: [
      {
        id: 'polera-negra',
        name: 'Polera negra',
        unit_price: 12990,
        quantity: 2,
        options: [],
        total: 25980,
      },
    ],
    shipping_method: 'delivery',
    created_at: '2026-01-01T00:00:00Z',
    expires_at: '2026-01-01T01:00:00Z',
    ...overrides,
  }
}

function order(overrides: Partial<Order> = {}): Order {
  const { token: _token, ...rest } = createdOrder()
  return { ...rest, ...overrides }
}

function payment(): PaymentSession {
  return { payment_id: '11111111-1111-1111-1111-111111111111', redirect_url: 'https://pay.example/go' }
}

function run(state: CheckoutState, event: MachineEvent) {
  return reduce(state, event)
}

describe('checkout-machine transitions', () => {
  it('cart + Continuar sin config → loading-config + fetchConfig', () => {
    const state = base({ config: null })
    const result = run(state, { type: 'START_CHECKOUT' })
    expect(result.state.step).toBe('loading-config')
    expect(result.effects).toContainEqual({ type: 'fetchConfig' })
  })

  it('cart + Continuar con config → details', () => {
    const result = run(base(), { type: 'START_CHECKOUT' })
    expect(result.state.step).toBe('details')
  })

  it('loading-config + config → details', () => {
    const result = run(base({ step: 'loading-config', config: null }), {
      type: 'CONFIG_LOADED',
      config,
    })
    expect(result.state.step).toBe('details')
    expect(result.state.config).toEqual(config)
  })

  it('loading-config + 401/403 → blocked + consoleError', () => {
    const result = run(base({ step: 'loading-config' }), {
      type: 'CONFIG_FAILED',
      error: apiError(403, 'origin_not_allowed', { message: 'Origen no permitido' }),
    })
    expect(result.state.step).toBe('blocked')
    expect(result.effects).toContainEqual({
      type: 'consoleError',
      args: ['[opencarrito] origin_not_allowed', 'Origen no permitido'],
    })
  })

  it('details + Continuar válido → review + saveSession', () => {
    const result = run(base({ step: 'details' }), { type: 'DETAILS_CONTINUE' })
    expect(result.state.step).toBe('review')
    expect(result.state.quoteStatus).toBe('loading')
    expect(result.effects.some((effect) => effect.type === 'createQuote')).toBe(true)
    expect(result.effects).toContainEqual({ type: 'saveSession' })
  })

  it('review + Pagar sin pedido → submitting + createOrder', () => {
    const result = run(withQuote(base({ step: 'review' })), { type: 'PAY', returnUrl })
    expect(result.state.step).toBe('submitting')
    expect(result.effects[0]?.type).toBe('createOrder')
    const body = result.effects[0] && result.effects[0].type === 'createOrder' ? result.effects[0].body : null
    expect(body?.expected_total).toBe(29970)
    expect(body?.items).toEqual([{ id: 'polera-negra', quantity: 2 }])
  })

  it('Reintento sin duplicar el pedido', () => {
    const fingerprint = orderFingerprint(cart, customer, shipping)
    const withOrder = run(
      base({
        step: 'review',
        pendingOrder: { token, number: 12, total: 29970, fingerprint },
      }),
      { type: 'PAY', returnUrl },
    )
    expect(withOrder.effects.some((effect) => effect.type === 'createPayment')).toBe(true)
    expect(withOrder.effects.some((effect) => effect.type === 'createOrder')).toBe(false)
  })

  it('review + Pagar con misma huella → createPayment', () => {
    const fingerprint = orderFingerprint(cart, customer, shipping)
    const result = run(
      base({
        step: 'review',
        pendingOrder: { token, number: 12, total: 29970, fingerprint },
      }),
      { type: 'PAY', returnUrl },
    )
    expect(result.effects).toContainEqual({
      type: 'createPayment',
      token,
      gateway: 'fake',
      returnUrl,
    })
  })

  it('El carrito cambió → crea pedido nuevo', () => {
    const oldFingerprint = orderFingerprint(
      { lines: [{ id: 'polera-negra', name: 'Polera negra', price: 12990, quantity: 1 }] },
      customer,
      shipping,
    )
    const result = run(
      withQuote(
        base({
          step: 'review',
          pendingOrder: { token, number: 12, total: 16980, fingerprint: oldFingerprint },
        }),
      ),
      { type: 'PAY', returnUrl },
    )
    expect(result.effects.some((effect) => effect.type === 'createOrder')).toBe(true)
  })

  it('submitting + pedido creado → createPayment + emit order.created', () => {
    const result = run(base({ step: 'submitting', returnUrl }), {
      type: 'ORDER_CREATED',
      order: createdOrder(),
    })
    expect(result.state.pendingOrder?.token).toBe(token)
    expect(result.effects).toContainEqual({
      type: 'emit',
      name: 'order.created',
      data: { number: 12, total: 29970 },
    })
    expect(result.effects.some((effect) => effect.type === 'createPayment')).toBe(true)
  })

  it('submitting + total_changed → total-changed', () => {
    const preview = {
      currency: 'CLP' as const,
      subtotal: 25980,
      discount_total: 0,
      shipping_total: 3990,
      total: 29970,
      tax_included: 4786,
      items: [
        {
          id: 'polera-negra',
          name: 'Polera negra',
          unit_price: 12990,
          quantity: 2,
          options: [],
          total: 25980,
        },
      ],
    }
    const result = run(
      base({
        step: 'submitting',
        cart: { lines: [{ id: 'polera-negra', key: 'polera-negra', selected: {}, name: 'Polera negra', price: 1, quantity: 2 }] },
      }),
      {
        type: 'ORDER_FAILED',
        error: apiError(409, 'total_changed', { preview, message: 'Los precios cambiaron' }),
      },
    )
    expect(result.state.step).toBe('total-changed')
    expect(result.state.cart.lines[0]?.price).toBe(12990)
    expect(result.state.notice).toBe('Los precios cambiaron')
  })

  it('total-changed + Confirmar y pagar → createOrder con total nuevo', () => {
    const preview = {
      currency: 'CLP' as const,
      subtotal: 25980,
      discount_total: 0,
      shipping_total: 3990,
      total: 29970,
      tax_included: 4786,
      items: [
        {
          id: 'polera-negra',
          name: 'Polera negra',
          unit_price: 12990,
          quantity: 2,
          options: [],
          total: 25980,
        },
      ],
    }
    const result = run(base({ step: 'total-changed', preview }), { type: 'CONFIRM_TOTAL' })
    expect(result.state.step).toBe('submitting')
    const body = result.effects.find((effect) => effect.type === 'createOrder')
    expect(body && body.type === 'createOrder' && body.body.expected_total).toBe(29970)
  })

  it('submitting + cart_invalid → cart-invalid', () => {
    const result = run(base({ step: 'submitting' }), {
      type: 'ORDER_FAILED',
      error: apiError(422, 'cart_invalid', {
        items: [
          { id: 'gone', code: 'not_found', index: 0 },
          { id: 'limited', code: 'max_quantity_exceeded', max_quantity: 5, index: 1 },
        ],
      }),
    })
    expect(result.state.step).toBe('cart-invalid')
    expect(result.state.cartProblems).toHaveLength(2)
  })

  it('cart-invalid + Actualizar carrito → cart', () => {
    const result = run(
      base({
        step: 'cart-invalid',
        cart: {
          lines: [
            { id: 'gone', key: 'gone', selected: {}, name: 'X', price: 1, quantity: 1 },
            { id: 'limited', key: 'limited', selected: {}, name: 'Y', price: 2, quantity: 9 },
          ],
        },
        cartProblems: [
          { id: 'gone', code: 'not_found', index: 0 },
          { id: 'limited', code: 'max_quantity_exceeded', max_quantity: 5, index: 1 },
        ],
        pendingOrder: { token, number: 1, total: 1, fingerprint: 'x' },
      }),
      { type: 'UPDATE_CART' },
    )
    expect(result.state.step).toBe('cart')
    expect(result.state.cart.lines).toEqual([
      { id: 'limited', key: 'limited', selected: {}, name: 'Y', price: 2, quantity: 5, maxQuantity: 5 },
    ])
    expect(result.state.pendingOrder).toBeNull()
    expect(result.effects).toContainEqual({ type: 'clearPendingOrder' })
  })

  it('submitting + validation_failed → details con errores', () => {
    const result = run(base({ step: 'submitting' }), {
      type: 'ORDER_FAILED',
      error: apiError(422, 'validation_failed', {
        fields: { 'customer.email': 'El correo no es válido.' },
      }),
    })
    expect(result.state.step).toBe('details')
    expect(result.state.fieldErrors['customer.email']).toBe('El correo no es válido.')
  })

  it('submitting + shipping_method_unavailable → loading-config', () => {
    const result = run(base({ step: 'submitting' }), {
      type: 'ORDER_FAILED',
      error: apiError(422, 'shipping_method_unavailable'),
    })
    expect(result.state.step).toBe('loading-config')
    expect(result.effects).toContainEqual({ type: 'fetchConfig' })
  })

  it('submitting + pago creado → redirecting + navigate', () => {
    const result = run(base({ step: 'submitting' }), {
      type: 'PAYMENT_CREATED',
      session: payment(),
    })
    expect(result.state.step).toBe('redirecting')
    expect(result.effects).toContainEqual({
      type: 'navigate',
      url: 'https://pay.example/go',
    })
  })

  it('Pedido vencido: order_not_payable → review + clearPendingOrder', () => {
    const result = run(
      base({
        step: 'submitting',
        pendingOrder: { token, number: 12, total: 29970, fingerprint: 'fp' },
      }),
      { type: 'PAYMENT_FAILED', error: apiError(409, 'order_not_payable') },
    )
    expect(result.state.step).toBe('review')
    expect(result.state.pendingOrder).toBeNull()
    expect(result.effects).toContainEqual({ type: 'clearPendingOrder' })
  })

  it('payment_in_progress 1.ª vez → wait + reintento', () => {
    const result = run(base({ step: 'submitting', returnUrl, paymentInProgressRetries: 0 }), {
      type: 'PAYMENT_FAILED',
      error: apiError(409, 'payment_in_progress'),
    })
    expect(result.state.step).toBe('submitting')
    expect(result.state.paymentInProgressRetries).toBe(1)
    expect(result.effects[0]).toMatchObject({
      type: 'wait',
      ms: 1500,
      resume: { type: 'RETRY_PAYMENT_IN_PROGRESS' },
    })
  })

  it('payment_in_progress 2.ª vez → review con aviso', () => {
    const result = run(base({ step: 'submitting', paymentInProgressRetries: 1 }), {
      type: 'PAYMENT_FAILED',
      error: apiError(409, 'payment_in_progress'),
    })
    expect(result.state.step).toBe('review')
    expect(result.state.notice).toMatch(/pago en curso/i)
  })

  it('gateway_unavailable → loading-config', () => {
    const result = run(base({ step: 'submitting' }), {
      type: 'PAYMENT_FAILED',
      error: apiError(422, 'gateway_unavailable'),
    })
    expect(result.state.step).toBe('loading-config')
    expect(result.effects).toContainEqual({ type: 'fetchConfig' })
  })

  it('La pasarela no responde: gateway_error', () => {
    const result = run(base({ step: 'submitting' }), {
      type: 'PAYMENT_FAILED',
      error: apiError(502, 'gateway_error'),
    })
    expect(result.state.step).toBe('review')
    expect(result.state.notice).toBe('El medio de pago no respondió')
  })

  it('Sin conexión al crear pedido', () => {
    const result = run(base({ step: 'submitting' }), {
      type: 'ORDER_FAILED',
      error: { kind: 'network' },
    })
    expect(result.state.step).toBe('review')
    expect(result.state.notice).toBe('No pudimos conectar. Revisa tu conexión e intenta de nuevo.')
    expect(result.state.cart.lines).toHaveLength(1)
    expect(result.state.customer.email).toBe('ana@example.com')
  })

  it('Error inesperado 500', () => {
    const result = run(base({ step: 'submitting' }), {
      type: 'ORDER_FAILED',
      error: apiError(500, 'unknown'),
    })
    expect(result.state.step).toBe('review')
    expect(result.state.notice).toBe('Algo salió mal. Intenta de nuevo en unos minutos.')
    expect(result.effects.some((effect) => effect.type === 'consoleError')).toBe(true)
  })

  it('Doble clic: en submitting se ignora PAY', () => {
    const result = run(base({ step: 'submitting' }), { type: 'PAY', returnUrl })
    expect(result.state.step).toBe('submitting')
    expect(result.effects).toEqual([])
  })

  it('carga con opencarrito_order → result-loading + fetchOrder', () => {
    const result = run(base(), { type: 'LOAD_RESULT', token })
    expect(result.state.step).toBe('result-loading')
    expect(result.state.panelOpen).toBe(true)
    expect(result.effects).toContainEqual({ type: 'fetchOrder', token })
  })

  it('Pago aprobado', () => {
    const result = run(base({ step: 'result-loading', resultToken: token }), {
      type: 'ORDER_LOADED',
      order: order({ status: 'paid', total: 29970, number: 12 }),
    })
    expect(result.state.step).toBe('result-paid')
    expect(result.state.cart.lines).toEqual([])
    expect(result.state.seen).toContain(token)
    expect(result.effects).toContainEqual({
      type: 'emit',
      name: 'order.paid',
      data: { number: 12, total: 29970 },
    })
    expect(result.effects).toContainEqual({ type: 'clearCart' })
  })

  it('Pago rechazado o anulado', () => {
    const result = run(base({ step: 'result-loading', resultToken: token }), {
      type: 'ORDER_LOADED',
      order: order({ status: 'pending_payment', last_payment_status: 'failed' }),
    })
    expect(result.state.step).toBe('result-failed')
    expect(result.effects).toContainEqual({
      type: 'emit',
      name: 'order.failed',
      data: { number: 12, reason: 'failed' },
    })
  })

  it('Pago aún sin confirmar → result-pending + wait', () => {
    const result = run(base({ step: 'result-loading', resultToken: token, pollCount: 0 }), {
      type: 'ORDER_LOADED',
      order: order({ status: 'pending_payment', last_payment_status: 'pending' }),
    })
    expect(result.state.step).toBe('result-pending')
    expect(result.effects[0]).toMatchObject({ type: 'wait', ms: 3000, resume: { type: 'POLL_ORDER' } })
  })

  it('result-pending + 20 consultas → result-timeout', () => {
    const result = run(base({ step: 'result-pending', resultToken: token, pollCount: 19 }), {
      type: 'ORDER_LOADED',
      order: order({ status: 'pending_payment', last_payment_status: 'pending' }),
    })
    expect(result.state.step).toBe('result-timeout')
  })

  it('Pedido vencido en resultado', () => {
    const result = run(base({ step: 'result-loading', resultToken: token }), {
      type: 'ORDER_LOADED',
      order: order({ status: 'expired' }),
    })
    expect(result.state.step).toBe('result-expired')
    expect(result.effects).toContainEqual({ type: 'clearPendingOrder' })
  })

  it('Token desconocido: 404 cierra el panel', () => {
    const result = run(base({ step: 'result-loading', resultToken: token }), {
      type: 'ORDER_LOAD_FAILED',
      error: apiError(404, 'not_found'),
    })
    expect(result.state.step).toBe('cart')
    expect(result.state.panelOpen).toBe(false)
    expect(result.effects).toContainEqual({ type: 'closePanel' })
  })

  it('Recarga de la página de resultado', () => {
    const result = run(base({ seen: [token] }), { type: 'LOAD_RESULT', token })
    expect(result.state.panelOpen).toBe(false)
    expect(result.state.step).toBe('cart')
    expect(result.effects).toEqual([])
  })

  it('Intentar de nuevo sin config pide configuración y luego reutiliza el pedido', () => {
    const fingerprint = orderFingerprint(cart, customer, shipping)
    let state = initialCheckoutState({
      cart,
      customer,
      shipping,
      pendingOrder: { token, number: 12, total: 29970, fingerprint },
    })
    expect(state.config).toBeNull()

    state = run(state, { type: 'LOAD_RESULT', token }).state
    state = run(state, {
      type: 'ORDER_LOADED',
      order: order({ status: 'pending_payment', last_payment_status: 'failed' }),
    }).state
    expect(state.step).toBe('result-failed')

    const retry = run(state, { type: 'RETRY_PAY', returnUrl })
    expect(retry.state.step).toBe('loading-config')
    expect(retry.state.reloadConfigReason).toBe('retry')
    expect(retry.effects).toContainEqual({ type: 'fetchConfig' })
    expect(retry.effects.some((effect) => effect.type === 'createPayment')).toBe(false)
    expect(retry.effects.some((effect) => effect.type === 'createOrder')).toBe(false)

    const loaded = run(retry.state, { type: 'CONFIG_LOADED', config })
    expect(loaded.state.step).toBe('review')
    expect(loaded.state.config).toEqual(config)
    expect(loaded.state.reloadConfigReason).toBeNull()
    expect(loaded.state.gatewayId).toBe('fake')
    expect(loaded.effects.some((effect) => effect.type === 'createQuote')).toBe(true)

    const pay = run(loaded.state, { type: 'PAY', returnUrl })
    expect(pay.effects.some((effect) => effect.type === 'createPayment')).toBe(true)
    expect(pay.effects.some((effect) => effect.type === 'createOrder')).toBe(false)
  })

  it('CONFIG_FAILED en reintento vuelve a result-failed y limpia el motivo', () => {
    const fingerprint = orderFingerprint(cart, customer, shipping)
    let state = initialCheckoutState({
      cart,
      customer,
      shipping,
      pendingOrder: { token, number: 12, total: 29970, fingerprint },
    })
    state = run(state, { type: 'LOAD_RESULT', token }).state
    state = run(state, {
      type: 'ORDER_LOADED',
      order: order({ status: 'pending_payment', last_payment_status: 'failed' }),
    }).state
    state = run(state, { type: 'RETRY_PAY', returnUrl }).state

    const failed = run(state, { type: 'CONFIG_FAILED', error: { kind: 'network' } })
    expect(failed.state.step).toBe('result-failed')
    expect(failed.state.reloadConfigReason).toBeNull()
    expect(failed.state.notice).toBe('No pudimos conectar. Revisa tu conexión e intenta de nuevo.')

    const later = run(failed.state, { type: 'CONFIG_LOADED', config })
    expect(later.state.step).toBe('result-failed')
    expect(later.state.reloadConfigReason).toBeNull()
  })

  it('RETRY_PAY fuera de result-failed no hace nada', () => {
    const result = run(base({ step: 'review' }), { type: 'RETRY_PAY', returnUrl })
    expect(result.state.step).toBe('review')
    expect(result.effects).toEqual([])
  })

  it('Cotización al llegar al Resumen', () => {
    const result = run(base({ step: 'details' }), { type: 'DETAILS_CONTINUE' })
    expect(result.state.step).toBe('review')
    expect(result.state.quoteStatus).toBe('loading')
    const effect = result.effects.find((item) => item.type === 'createQuote')
    expect(effect && effect.type === 'createQuote' && effect.body).toEqual({
      items: [{ id: 'polera-negra', quantity: 2 }],
      shipping: { method: 'delivery', address: { region: 'RM', comuna: 'Ñuñoa' } },
    })
  })

  it('Ir y volver sin cambios', () => {
    let state = withQuote(base({ step: 'review' }))
    state = run(state, { type: 'BACK_TO_DETAILS' }).state
    const again = run(state, { type: 'DETAILS_CONTINUE' })
    expect(again.state.quoteStatus).toBe('ready')
    expect(again.effects.some((effect) => effect.type === 'createQuote')).toBe(false)
  })

  it('Cambia el método de entrega', () => {
    let state = withQuote(base({ step: 'review' }))
    state = run(state, { type: 'BACK_TO_DETAILS' }).state
    state = run(state, { type: 'SET_SHIPPING', shipping: { method: 'pickup' } }).state
    const again = run(state, { type: 'DETAILS_CONTINUE' })
    expect(again.state.quoteStatus).toBe('loading')
    expect(again.effects.some((effect) => effect.type === 'createQuote')).toBe(true)
    const effect = again.effects.find((item) => item.type === 'createQuote')
    expect(effect && effect.type === 'createQuote' && effect.body.shipping.method).toBe('pickup')
  })

  it('La cotización falla por red', () => {
    const loading = run(base({ step: 'details' }), { type: 'DETAILS_CONTINUE' })
    const failed = run(loading.state, {
      type: 'QUOTE_FAILED',
      error: { kind: 'network' },
      fingerprint: loading.state.quoteFingerprint ?? '',
    })
    expect(failed.state.quoteStatus).toBe('error')
    expect(failed.state.quote).toBeNull()
    const pay = run(failed.state, { type: 'PAY', returnUrl })
    expect(pay.effects.some((effect) => effect.type === 'createOrder')).toBe(false)
  })

  it('Comuna sin despacho: vuelve a Datos con el mensaje bajo la comuna', () => {
    for (const [reason, message] of [
      ['no_zone', 'No hacemos despacho a esta comuna'],
      ['too_heavy', 'Tu pedido supera el peso máximo para despacho a esta comuna'],
    ] as const) {
      const loading = run(base({ step: 'details' }), { type: 'DETAILS_CONTINUE' })
      const failed = run(loading.state, {
        type: 'QUOTE_FAILED',
        fingerprint: loading.state.quoteFingerprint ?? '',
        error: apiError(422, 'shipping_destination_unavailable', { reason }),
      })
      expect(failed.state.step).toBe('details')
      expect(failed.state.fieldErrors['shipping.address.comuna']).toBe(message)
      expect(failed.state.quote).toBeNull()
      expect(failed.state.quoteStatus).toBe('idle')
    }
  })

  it('El pedido también vuelve a Datos si la comuna no tiene despacho', () => {
    const result = run(base({ step: 'submitting' }), {
      type: 'ORDER_FAILED',
      error: apiError(422, 'shipping_destination_unavailable', { reason: 'no_zone' }),
    })
    expect(result.state.step).toBe('details')
    expect(result.state.fieldErrors['shipping.address.comuna']).toBe('No hacemos despacho a esta comuna')
  })

  it('Cambiar de comuna cotiza de nuevo con la nueva comuna', () => {
    const first = run(base({ step: 'details' }), { type: 'DETAILS_CONTINUE' })
    const failed = run(first.state, {
      type: 'QUOTE_FAILED',
      fingerprint: first.state.quoteFingerprint ?? '',
      error: apiError(422, 'shipping_destination_unavailable', { reason: 'no_zone' }),
    })
    const changed = run(failed.state, {
      type: 'SET_SHIPPING',
      shipping: { ...shipping, comuna: 'Providencia' },
    })
    const again = run(changed.state, { type: 'DETAILS_CONTINUE' })
    expect(again.state.step).toBe('review')
    const effect = again.effects.find((item) => item.type === 'createQuote')
    expect(effect && effect.type === 'createQuote' && effect.body.shipping.address).toEqual({
      region: 'RM',
      comuna: 'Providencia',
    })
    expect(again.state.quoteFingerprint).not.toBe(first.state.quoteFingerprint)
  })

  it('Retiro: la cotización no lleva destino', () => {
    const result = run(base({ step: 'details', shipping: { method: 'pickup' } }), { type: 'DETAILS_CONTINUE' })
    const effect = result.effects.find((item) => item.type === 'createQuote')
    expect(effect && effect.type === 'createQuote' && effect.body.shipping).toEqual({ method: 'pickup' })
  })

  it('El carrito no se puede vender', () => {
    const loading = run(base({ step: 'details' }), { type: 'DETAILS_CONTINUE' })
    const failed = run(loading.state, {
      type: 'QUOTE_FAILED',
      fingerprint: loading.state.quoteFingerprint ?? '',
      error: apiError(422, 'cart_invalid', {
        items: [{ id: 'polera-negra', code: 'not_found', index: 0 }],
      }),
    })
    expect(failed.state.step).toBe('cart-invalid')
    expect(failed.state.cartProblems[0]?.code).toBe('not_found')
  })

  describe('El carrito cambia mientras se compra', () => {
    const other = {
      id: 'gorro',
      key: 'gorro',
      selected: {},
      name: 'Gorro',
      price: 5990,
      quantity: 1,
    }
    const changed = { lines: [...cart.lines, other] }

    it('En el Resumen descarta la cotización y pide otra', () => {
      const result = run(withQuote(base({ step: 'review' })), { type: 'CART_UPDATED', cart: changed })
      expect(result.state.step).toBe('review')
      expect(result.state.quote).toBeNull()
      expect(result.state.quoteStatus).toBe('loading')
      const effect = result.effects.find((item) => item.type === 'createQuote')
      expect(effect && effect.type === 'createQuote' && effect.body.items).toEqual([
        { id: 'polera-negra', quantity: 2 },
        { id: 'gorro', quantity: 1 },
      ])
      expect(result.state.quoteFingerprint).toBe(quoteFingerprint(changed, result.state.shipping))
    })

    it('La respuesta de la cotización vieja se ignora', () => {
      const old = withQuote(base({ step: 'review' }))
      const stale = old.quoteFingerprint ?? ''
      const loading = run(old, { type: 'CART_UPDATED', cart: changed }).state
      const late = run(loading, { type: 'QUOTE_LOADED', quote: sampleQuote(), fingerprint: stale })
      expect(late.state.quoteStatus).toBe('loading')
      expect(late.state.quote).toBeNull()
      const lateError = run(loading, {
        type: 'QUOTE_FAILED',
        error: { kind: 'network' },
        fingerprint: stale,
      })
      expect(lateError.state.quoteStatus).toBe('loading')
      const fresh = run(loading, {
        type: 'QUOTE_LOADED',
        quote: sampleQuote(),
        fingerprint: loading.quoteFingerprint ?? '',
      })
      expect(fresh.state.quoteStatus).toBe('ready')
    })

    it('Desde total-changed y cart-invalid también vuelve a cotizar', () => {
      for (const step of ['total-changed', 'cart-invalid'] as const) {
        const result = run(base({ step, cartProblems: [{ id: 'x', code: 'not_found', index: 0 }] }), {
          type: 'CART_UPDATED',
          cart: changed,
        })
        expect(result.state.step).toBe('review')
        expect(result.state.cartProblems).toEqual([])
        expect(result.state.preview).toBeNull()
        expect(result.effects.some((effect) => effect.type === 'createQuote')).toBe(true)
      }
    })

    it('Con el carrito vacío vuelve al carrito', () => {
      const result = run(withQuote(base({ step: 'review' })), { type: 'CART_UPDATED', cart: { lines: [] } })
      expect(result.state.step).toBe('cart')
      expect(result.state.quote).toBeNull()
      expect(result.effects.some((effect) => effect.type === 'createQuote')).toBe(false)
    })

    it('Enviando el pedido no cambia nada', () => {
      for (const step of ['submitting', 'redirecting'] as const) {
        const state = base({ step })
        const result = run(state, { type: 'CART_UPDATED', cart: changed })
        expect(result.state).toBe(state)
        expect(result.effects).toEqual([])
      }
    })

    it('En el carrito solo guarda el carrito nuevo', () => {
      const result = run(base({ step: 'cart' }), { type: 'CART_UPDATED', cart: changed })
      expect(result.state.cart).toBe(changed)
      expect(result.effects).toEqual([])
    })
  })

  describe('Opciones', () => {
    const shirt = {
      id: 'poleron',
      name: 'Polerón',
      price: 24990,
      options: [{ name: 'Talla', values: [{ name: 'M', price_delta: 0 }, { name: 'XL', price_delta: 2000 }] }],
    }
    const chosen = {
      lines: [{ ...shirt, key: 'poleron#["XL"]', selected: { Talla: 'XL' }, quantity: 1 }],
    }
    const pending = {
      lines: [{ ...shirt, key: 'poleron#[null]', selected: {}, quantity: 1 }],
    }

    it('No pasa al checkout con una opción sin elegir', () => {
      const result = run(base({ cart: pending }), { type: 'START_CHECKOUT' })
      expect(result.state.step).toBe('cart')
      expect(result.effects).toEqual([])
    })

    it('Pasa al checkout con todo elegido', () => {
      const result = run(base({ cart: chosen }), { type: 'START_CHECKOUT' })
      expect(result.state.step).toBe('details')
    })

    it('La cotización lleva las opciones elegidas', () => {
      const result = run(base({ step: 'details', cart: chosen }), { type: 'DETAILS_CONTINUE' })
      const effect = result.effects.find((item) => item.type === 'createQuote')
      expect(effect && effect.type === 'createQuote' && effect.body.items).toEqual([
        { id: 'poleron', quantity: 1, options: { Talla: 'XL' } },
      ])
    })

    it('Cambiar la talla en el Resumen cotiza de nuevo', () => {
      const other = {
        lines: [{ ...chosen.lines[0], key: 'poleron#["M"]', selected: { Talla: 'M' } }],
      }
      const state = withQuote(base({ step: 'review', cart: chosen }))
      const result = run(state, { type: 'CART_UPDATED', cart: other })
      expect(result.state.quoteStatus).toBe('loading')
      const effect = result.effects.find((item) => item.type === 'createQuote')
      expect(effect && effect.type === 'createQuote' && effect.body.items[0]?.options).toEqual({ Talla: 'M' })
    })

    it('Una opción pendiente en el Resumen devuelve al carrito', () => {
      const result = run(withQuote(base({ step: 'review' })), { type: 'CART_UPDATED', cart: pending })
      expect(result.state.step).toBe('cart')
    })
  })
})
