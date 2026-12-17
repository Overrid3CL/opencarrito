import type { Config, InvoiceForm } from '@opencarrito/core'
import { describe, expect, it } from 'vitest'
import {
  initialCheckoutState,
  quoteFingerprint,
  reduce,
  type CheckoutState,
  type Effect,
} from './checkout-machine'
import type { ApiError } from './http'

const config: Config = {
  store: { name: 'Tienda' },
  livemode: false,
  currency: 'CLP',
  shipping: {
    delivery: { enabled: true, mode: 'flat', cost: 3990 },
    pickup: { enabled: true, instructions: '' },
  },
  gateways: [{ id: 'fake', label: 'Pago simulado' }],
  invoice: { enabled: true },
}
const cart = {
  lines: [{ id: 'p', key: 'p', selected: {}, name: 'Polera', price: 12990, quantity: 2 }],
}
const customer = { email: 'a@b.cl', name: 'Ana', phone: '', rut: '' }
const pickup = { method: 'pickup' as const }
const filled: InvoiceForm = {
  requested: true,
  businessName: 'Comercial Andes SpA',
  rut: '76.543.210-3',
  activity: 'Venta al por menor',
  line1: 'Av. Providencia 1234',
  region: 'RM',
  comuna: 'Providencia',
}

function state(overrides: Partial<CheckoutState> = {}, cfg: Config = config): CheckoutState {
  return {
    ...initialCheckoutState({ cart, customer, shipping: pickup, config: cfg }),
    gatewayId: 'fake',
    ...overrides,
  }
}

function withQuote(s: CheckoutState): CheckoutState {
  return {
    ...s,
    quote: {
      currency: 'CLP',
      subtotal: 25980,
      discount_total: 0,
      shipping_total: 0,
      total: 25980,
      tax_included: 4148,
      items: [],
      coupon: null,
    },
    quoteFingerprint: quoteFingerprint(s.cart, s.shipping),
    quoteStatus: 'ready',
  }
}

function orderBody(effects: Effect[]) {
  const effect = effects.find((item) => item.type === 'createOrder')
  return effect && effect.type === 'createOrder' ? effect.body : null
}

function apiError(code: string, fields?: Record<string, string>): ApiError {
  return { kind: 'api', status: 422, code, message: code, body: { code, fields } }
}

describe('factura en la máquina del checkout', () => {
  it('SET_INVOICE guarda lo escrito', () => {
    const result = reduce(state({ step: 'details' }), { type: 'SET_INVOICE', invoice: filled })
    expect(result.state.invoice).toEqual(filled)
  })

  it('Campos incompletos: Continuar no avanza y marca los campos', () => {
    const result = reduce(state({ step: 'details', invoice: { ...filled, rut: '', activity: '' } }), {
      type: 'DETAILS_CONTINUE',
    })
    expect(result.state.step).toBe('details')
    expect(Object.keys(result.state.fieldErrors)).toEqual(['invoice.rut', 'invoice.activity'])
  })

  it('Con «Boleta» elegida no se valida nada de factura', () => {
    const result = reduce(
      state({ step: 'details', invoice: { ...filled, requested: false, rut: '' } }),
      { type: 'DETAILS_CONTINUE' },
    )
    expect(result.state.step).toBe('review')
  })

  it('Enviar con factura: el pedido lleva invoice', () => {
    const result = reduce(withQuote(state({ step: 'review', invoice: filled })), {
      type: 'PAY',
      returnUrl: 'https://shop.example/',
    })
    expect(orderBody(result.effects)?.invoice).toEqual({
      business_name: 'Comercial Andes SpA',
      rut: '76543210-3',
      activity: 'Venta al por menor',
      address: { line1: 'Av. Providencia 1234', comuna: 'Providencia', region: 'RM' },
    })
  })

  // Escenario «Enviar con boleta»: «Boleta» es lo elegido al entrar.
  it('Enviar con boleta: al entrar «Boleta» está elegida y el pedido no lleva invoice', () => {
    const initial = state()
    expect(initial.invoice.requested).toBe(false)
    const details = reduce({ ...initial, step: 'details' }, { type: 'DETAILS_CONTINUE' })
    expect(details.state.step).toBe('review')
    const result = reduce(withQuote({ ...details.state, step: 'review' }), {
      type: 'PAY',
      returnUrl: 'https://shop.example/',
    })
    expect(orderBody(result.effects)).not.toBeNull()
    expect(orderBody(result.effects)).not.toHaveProperty('invoice')
  })

  // Escenario «Volver a Boleta».
  it('Volver a Boleta: el pedido no lleva invoice aunque queden datos escritos', () => {
    const result = reduce(
      withQuote(state({ step: 'review', invoice: { ...filled, requested: false } })),
      { type: 'PAY', returnUrl: 'https://shop.example/' },
    )
    expect(orderBody(result.effects)).not.toBeNull()
    expect(orderBody(result.effects)).not.toHaveProperty('invoice')
  })

  it('Tienda sin factura: el pedido no lleva invoice', () => {
    const { invoice: _omit, ...without } = config
    const result = reduce(withQuote(state({ step: 'review', invoice: filled }, without)), {
      type: 'PAY',
      returnUrl: 'https://shop.example/',
    })
    expect(orderBody(result.effects)).not.toHaveProperty('invoice')
  })

  it('La tienda dejó de ofrecer factura: se recarga la configuración y se vuelve a Datos sin el selector', () => {
    const failed = reduce(state({ step: 'submitting', invoice: filled }), {
      type: 'ORDER_FAILED',
      error: apiError('validation_failed', { invoice: 'La tienda no ofrece factura.' }),
    })
    expect(failed.state.step).toBe('loading-config')
    expect(failed.effects).toContainEqual({ type: 'fetchConfig' })
    const loaded = reduce(failed.state, {
      type: 'CONFIG_LOADED',
      config: { ...config, invoice: { enabled: false } },
    })
    expect(loaded.state.step).toBe('details')
    expect(loaded.state.invoice.requested).toBe(false)
    expect(loaded.state.notice).toBe('La tienda ya no ofrece factura.')
  })

  it('Tras ese aviso, Continuar lleva al Resumen sin el aviso y el pedido va sin invoice', () => {
    const failed = reduce(withQuote(state({ step: 'submitting', invoice: filled })), {
      type: 'ORDER_FAILED',
      error: apiError('validation_failed', { invoice: 'La tienda no ofrece factura.' }),
    })
    const loaded = reduce(failed.state, {
      type: 'CONFIG_LOADED',
      config: { ...config, invoice: { enabled: false } },
    })
    const review = reduce(loaded.state, { type: 'DETAILS_CONTINUE' })
    expect(review.state.step).toBe('review')
    // La cotización se reutiliza (el carrito y el método no cambiaron) y el aviso no la acompaña.
    expect(review.state.quoteStatus).toBe('ready')
    expect(review.state.notice).toBeNull()
    const paid = reduce(review.state, { type: 'PAY', returnUrl: 'https://shop.example/' })
    expect(orderBody(paid.effects)).not.toBeNull()
    expect(orderBody(paid.effects)).not.toHaveProperty('invoice')
  })

  it('Un error de un campo de factura vuelve a Datos con el error en su campo', () => {
    const result = reduce(state({ step: 'submitting', invoice: filled }), {
      type: 'ORDER_FAILED',
      error: apiError('validation_failed', { 'invoice.rut': 'El RUT no es válido.' }),
    })
    expect(result.state.step).toBe('details')
    expect(result.state.fieldErrors['invoice.rut']).toBe('El RUT no es válido.')
  })
})

describe('factura y despacho por zonas a la vez', () => {
  const zonesConfig: Config = {
    ...config,
    shipping: { ...config.shipping, delivery: { enabled: true, mode: 'zones', cost: null } },
  }
  const delivery = {
    method: 'delivery' as const,
    line1: 'Av. Siempre Viva 742',
    line2: '',
    comuna: 'Providencia',
    region: 'RM',
  }

  function inReview(): CheckoutState {
    const base = state({ step: 'details', shipping: delivery, invoice: filled }, zonesConfig)
    const loading = reduce(base, { type: 'DETAILS_CONTINUE' })
    expect(loading.effects.some((item) => item.type === 'createQuote')).toBe(true)
    return withQuote({ ...loading.state, step: 'review', shipping: delivery })
  }

  function quoteRequested(effects: Effect[]) {
    return effects.some((item) => item.type === 'createQuote')
  }

  it('Cambiar la comuna de la factura no pide una cotización nueva', () => {
    const review = inReview()
    const back = reduce(review, { type: 'BACK_TO_DETAILS' })
    const edited = reduce(back.state, {
      type: 'SET_INVOICE',
      invoice: { ...filled, region: 'VS', comuna: 'Viña del Mar' },
    })
    expect(quoteRequested(edited.effects)).toBe(false)
    expect(edited.state.shipping).toEqual(delivery)
    const again = reduce(edited.state, { type: 'DETAILS_CONTINUE' })
    expect(again.state.step).toBe('review')
    expect(quoteRequested(again.effects)).toBe(false)
    expect(again.state.quoteStatus).toBe('ready')
  })

  it('Cambiar la comuna de despacho sí pide una cotización nueva', () => {
    const review = inReview()
    const back = reduce(review, { type: 'BACK_TO_DETAILS' })
    const edited = reduce(back.state, {
      type: 'SET_SHIPPING',
      shipping: { ...delivery, region: 'VS', comuna: 'Viña del Mar' },
    })
    const again = reduce(edited.state, { type: 'DETAILS_CONTINUE' })
    expect(again.state.step).toBe('review')
    expect(quoteRequested(again.effects)).toBe(true)
    expect(again.state.quoteStatus).toBe('loading')
  })
})
