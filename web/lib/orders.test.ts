import { describe, expect, it } from 'vitest'
import {
  EMPTY_ORDERS_MESSAGE,
  FULFILLMENT_LABELS,
  INVOICE_BADGE_LABEL,
  INVOICE_CARD_TITLE,
  INVOICE_FILTER_LABELS,
  NO_PAYMENTS_MESSAGE,
  ORDER_STATUS_LABELS,
  PAYMENT_STATUS_LABELS,
  REVIEW_REASON_LABELS,
  STORE_SETTINGS_HREF,
  STORE_SETTINGS_LABEL,
  TEST_MODE_NOTICE,
  TEST_ORDER_NOTICE,
  formatRut,
  fulfillmentActionLabel,
  fulfillmentLabel,
  orderStatusLabel,
  paymentEventKindLabel,
  paymentSourceLabel,
  paymentStatusLabel,
  reviewReasonLabel,
  shippingMethodLabel,
} from '@/lib/orders'

describe('orderStatusLabel', () => {
  it('traduce los estados del pedido', () => {
    expect(orderStatusLabel('pending_payment')).toBe('Pendiente de pago')
    expect(orderStatusLabel('paid')).toBe('Pagado')
    expect(orderStatusLabel('expired')).toBe('Vencido')
    expect(orderStatusLabel('cancelled')).toBe('Cancelado')
    expect(Object.keys(ORDER_STATUS_LABELS)).toEqual([
      'pending_payment',
      'paid',
      'expired',
      'cancelled',
    ])
  })
})

describe('paymentStatusLabel', () => {
  it('traduce los estados del pago', () => {
    expect(paymentStatusLabel('created')).toBe('Iniciando')
    expect(paymentStatusLabel('pending')).toBe('Esperando pago')
    expect(paymentStatusLabel('paid')).toBe('Pagado')
    expect(paymentStatusLabel('failed')).toBe('Rechazado')
    expect(paymentStatusLabel('cancelled')).toBe('Anulado por el comprador')
    expect(paymentStatusLabel('expired')).toBe('Vencido')
    expect(Object.keys(PAYMENT_STATUS_LABELS)).toEqual([
      'created',
      'pending',
      'paid',
      'failed',
      'cancelled',
      'expired',
    ])
  })
})

describe('reviewReasonLabel', () => {
  it('Monto distinto: dice que la pasarela informó un monto distinto y que hay que revisarlo antes de despachar', () => {
    expect(reviewReasonLabel('amount_mismatch')).toBe(REVIEW_REASON_LABELS.amount_mismatch)
    expect(reviewReasonLabel('amount_mismatch')).toContain(
      'La pasarela informó un monto distinto al del pedido',
    )
    expect(reviewReasonLabel('amount_mismatch')).toContain(
      'Revísalo en el panel de la pasarela antes de despachar',
    )
  })

  it('explica un pago duplicado y un pedido que ya no se podía pagar', () => {
    expect(reviewReasonLabel('duplicate_payment')).toBe(REVIEW_REASON_LABELS.duplicate_payment)
    expect(reviewReasonLabel('order_not_payable')).toBe(REVIEW_REASON_LABELS.order_not_payable)
  })
})

describe('avisos del panel', () => {
  it('Modo de prueba: indica de forma visible que son de prueba', () => {
    expect(TEST_MODE_NOTICE).toBe('Estos pedidos son de prueba. No son ventas reales.')
  })

  it('Pedido en modo de prueba: lo indica de forma visible', () => {
    expect(TEST_ORDER_NOTICE).toBe('Este pedido es de prueba. No es una venta real.')
  })

  it('Pedido sin intentos: el comprador aún no inició un pago', () => {
    expect(NO_PAYMENTS_MESSAGE).toBe('El comprador aún no inició un pago.')
  })

  it('Sin pedidos: explica cómo instalar el widget y enlaza a Configuración → Tienda', () => {
    expect(EMPTY_ORDERS_MESSAGE).toContain('Instala el widget')
    expect(STORE_SETTINGS_LABEL).toBe('Configuración → Tienda')
    expect(STORE_SETTINGS_HREF).toBe('/settings/store')
  })
})

describe('etiquetas de entrega y bitácora', () => {
  it('nombra el despacho y el retiro', () => {
    expect(shippingMethodLabel('delivery')).toBe('Despacho')
    expect(shippingMethodLabel('pickup')).toBe('Retiro en tienda')
  })

  it('Columna de entrega: Pendiente, Despachado, Entregado o vacía', () => {
    expect(fulfillmentLabel('paid', 'unfulfilled', 'delivery')).toBe(FULFILLMENT_LABELS.unfulfilled)
    expect(fulfillmentLabel('paid', 'fulfilled', 'delivery')).toBe(
      FULFILLMENT_LABELS.fulfilled_delivery,
    )
    expect(fulfillmentLabel('paid', 'fulfilled', 'pickup')).toBe(FULFILLMENT_LABELS.fulfilled_pickup)
    expect(fulfillmentLabel('pending_payment', 'unfulfilled', 'delivery')).toBe('')
    expect(fulfillmentActionLabel('delivery')).toBe('Marcar como despachado')
    expect(fulfillmentActionLabel('pickup')).toBe('Marcar como entregado')
  })

  it('nombra el tipo y el origen de un evento', () => {
    expect(paymentEventKindLabel('created')).toBe('Creado')
    expect(paymentEventKindLabel('transition')).toBe('Cambio de estado')
    expect(paymentSourceLabel('return')).toBe('Vuelta del comprador')
  })
})

describe('datos de factura', () => {
  it('formatRut escribe el RUT normalizado con puntos y guion', () => {
    expect(formatRut('77777777-7')).toBe('77.777.777-7')
    expect(formatRut('12345678-5')).toBe('12.345.678-5')
    expect(formatRut('1234567-4')).toBe('1.234.567-4')
    expect(formatRut('10000013-k')).toBe('10.000.013-K')
    expect(formatRut('1-9')).toBe('1-9')
  })

  it('formatRut deja igual lo que no es un RUT normalizado', () => {
    expect(formatRut('')).toBe('')
    expect(formatRut('77.777.777-7')).toBe('77.777.777-7')
    expect(formatRut('sin guion')).toBe('sin guion')
    expect(formatRut('123456789-0')).toBe('123456789-0')
  })

  it('los textos de la tarjeta, la etiqueta y el filtro son los del diseño', () => {
    expect(INVOICE_CARD_TITLE).toBe('Datos de factura')
    expect(INVOICE_BADGE_LABEL).toBe('Factura')
    expect(INVOICE_FILTER_LABELS.invoice).toBe('Con factura')
  })
})
