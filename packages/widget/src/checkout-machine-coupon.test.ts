import type { Config, Quote } from '@opencarrito/core'
import { describe, expect, it } from 'vitest'
import {
  initialCheckoutState,
  quoteFingerprint,
  reduce,
  type CheckoutState,
} from './checkout-machine'
import type { ApiError } from './http'

const config: Config = {
  store: { name: 'Poleras' },
  livemode: false,
  currency: 'CLP',
  shipping: {
    delivery: { enabled: true, mode: 'flat', cost: 3990 },
    pickup: { enabled: true, instructions: '' },
  },
  gateways: [{ id: 'fake', label: 'Pago simulado' }],
}
const cart = {
  lines: [{ id: 'p', key: 'p', selected: {}, name: 'Polera', price: 12990, quantity: 2 }],
}
const customer = { email: 'a@b.cl', name: 'Ana', phone: '', rut: '' }
const shipping = { method: 'pickup' as const }

function review(overrides: Partial<CheckoutState> = {}): CheckoutState {
  return {
    ...initialCheckoutState({ cart, customer, shipping, config }),
    gatewayId: 'fake',
    step: 'review',
    quoteStatus: 'ready',
    quoteFingerprint: quoteFingerprint(cart, { method: 'pickup' }),
    quote: quote(),
    ...overrides,
  }
}

function quote(overrides: Partial<Quote> = {}): Quote {
  return {
    currency: 'CLP',
    subtotal: 25980,
    discount_total: 0,
    shipping_total: 0,
    total: 25980,
    tax_included: 4148,
    items: [],
    coupon: null,
    ...overrides,
  }
}

function apiError(code: string, extra: Record<string, unknown> = {}): ApiError {
  return { kind: 'api', status: 422, code, message: code, body: { code, ...extra } }
}

describe('cupón en la máquina del checkout', () => {
  it('SET_COUPON normaliza, cotiza con el código y lo guarda', () => {
    const { state, effects } = reduce(review(), { type: 'SET_COUPON', code: '  verano10 ' })
    expect(state.coupon).toBe('VERANO10')
    expect(state.quoteStatus).toBe('loading')
    expect(state.quoteFingerprint).toBe(quoteFingerprint(cart, { method: 'pickup' }, 'VERANO10'))
    expect(effects).toContainEqual({
      type: 'createQuote',
      body: { items: [{ id: 'p', quantity: 2 }], shipping: { method: 'pickup' }, coupon: 'VERANO10' },
    })
    expect(effects).toContainEqual({ type: 'saveSession' })
  })

  it('SET_COUPON vacío quita el cupón y cotiza sin el campo coupon', () => {
    const { state, effects } = reduce(review({ coupon: 'VERANO10' }), { type: 'SET_COUPON', code: '' })
    expect(state.coupon).toBe('')
    const quoteEffect = effects.find((effect) => effect.type === 'createQuote')
    expect(quoteEffect && 'body' in quoteEffect ? quoteEffect.body : null).not.toHaveProperty('coupon')
  })

  it('SET_COUPON fuera del Resumen no hace nada', () => {
    const before = review({ step: 'details' })
    expect(reduce(before, { type: 'SET_COUPON', code: 'X1X' }).state).toBe(before)
  })

  it('un código que el servidor no aplica se descarta con su mensaje', () => {
    const loading = review({
      coupon: 'MINIMO',
      quoteStatus: 'loading',
      quote: null,
      quoteFingerprint: quoteFingerprint(cart, { method: 'pickup' }, 'MINIMO'),
    })
    const loaded = quote({ coupon: { code: 'MINIMO', applied: false, reason: 'min_subtotal', min_subtotal: 30000 } })
    const { state } = reduce(loading, {
      type: 'QUOTE_LOADED',
      quote: loaded,
      fingerprint: quoteFingerprint(cart, { method: 'pickup' }, 'MINIMO'),
    })
    expect(state.coupon).toBe('')
    expect(state.couponNote).toBe('Este cupón requiere una compra mínima de $30.000')
    expect(state.quoteFingerprint).toBe(quoteFingerprint(cart, { method: 'pickup' }))
    expect(state.quoteStatus).toBe('ready')
  })

  it('un código aplicado se conserva', () => {
    const loading = review({
      coupon: 'VERANO10',
      quoteStatus: 'loading',
      quote: null,
      quoteFingerprint: quoteFingerprint(cart, { method: 'pickup' }, 'VERANO10'),
    })
    const loaded = quote({ discount_total: 2598, total: 23382, coupon: { code: 'VERANO10', applied: true } })
    const { state } = reduce(loading, {
      type: 'QUOTE_LOADED',
      quote: loaded,
      fingerprint: quoteFingerprint(cart, { method: 'pickup' }, 'VERANO10'),
    })
    expect(state.coupon).toBe('VERANO10')
    expect(state.couponNote).toBeNull()
  })

  it('PAY envía el cupón y el total con descuento', () => {
    const state = review({
      coupon: 'VERANO10',
      quote: quote({ discount_total: 2598, total: 23382, coupon: { code: 'VERANO10', applied: true } }),
      quoteFingerprint: quoteFingerprint(cart, { method: 'pickup' }, 'VERANO10'),
    })
    const { effects } = reduce(state, { type: 'PAY', returnUrl: 'https://shop.example/' })
    const effect = effects.find((e) => e.type === 'createOrder')
    expect(effect && 'body' in effect ? effect.body : null).toMatchObject({
      coupon: 'VERANO10',
      expected_total: 23382,
    })
  })

  it('coupon_invalid vuelve al Resumen sin cupón y cotiza de nuevo', () => {
    const { state, effects } = reduce(
      review({
        step: 'submitting',
        coupon: 'VERANO10',
        quoteFingerprint: quoteFingerprint(cart, { method: 'pickup' }, 'VERANO10'),
      }),
      { type: 'ORDER_FAILED', error: apiError('coupon_invalid', { reason: 'invalid' }) },
    )
    expect(state.step).toBe('review')
    expect(state.coupon).toBe('')
    expect(state.couponNote).toBe('El cupón no es válido o ya no está disponible')
    expect(state.quoteStatus).toBe('loading')
    const quoteEffect = effects.find((effect) => effect.type === 'createQuote')
    expect(quoteEffect && 'body' in quoteEffect ? quoteEffect.body : null).not.toHaveProperty('coupon')
  })

  it('coupon_invalid por compra mínima explica el mínimo', () => {
    const { state } = reduce(
      review({ step: 'submitting', coupon: 'MINIMO' }),
      { type: 'ORDER_FAILED', error: apiError('coupon_invalid', { reason: 'min_subtotal', min_subtotal: 30000 }) },
    )
    expect(state.couponNote).toBe('Este cupón requiere una compra mínima de $30.000')
  })

  it('un pedido pendiente sin cupón no se reutiliza al aplicar uno', () => {
    const pending = {
      token: 't'.repeat(43),
      number: 1,
      total: 25980,
      fingerprint: JSON.stringify('otra'),
    }
    const state = review({
      coupon: 'VERANO10',
      pendingOrder: pending,
      quote: quote({ discount_total: 2598, total: 23382, coupon: { code: 'VERANO10', applied: true } }),
      quoteFingerprint: quoteFingerprint(cart, { method: 'pickup' }, 'VERANO10'),
    })
    const { effects } = reduce(state, { type: 'PAY', returnUrl: 'https://shop.example/' })
    expect(effects.some((effect) => effect.type === 'createOrder')).toBe(true)
    expect(effects.some((effect) => effect.type === 'createPayment')).toBe(false)
  })

  it('al pagar el pedido el cupón se olvida', () => {
    const state = review({ step: 'result-loading', coupon: 'VERANO10', resultToken: 't'.repeat(43) })
    const paid = {
      ...quote(),
      number: 1,
      status: 'paid' as const,
      livemode: false,
      shipping_method: 'pickup' as const,
      created_at: '',
      expires_at: '',
    }
    expect(reduce(state, { type: 'ORDER_LOADED', order: paid }).state.coupon).toBe('')
  })
})
