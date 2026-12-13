/** Textos del panel de pedidos. Las claves son las del servidor. */

export const ORDER_STATUS_LABELS = {
  pending_payment: 'Pendiente de pago',
  paid: 'Pagado',
  expired: 'Vencido',
  cancelled: 'Cancelado',
} as const

export const PAYMENT_STATUS_LABELS = {
  created: 'Iniciando',
  pending: 'Esperando pago',
  paid: 'Pagado',
  failed: 'Rechazado',
  cancelled: 'Anulado por el comprador',
  expired: 'Vencido',
} as const

export const REVIEW_REASON_LABELS = {
  amount_mismatch:
    'La pasarela informó un monto distinto al del pedido. Revísalo en el panel de la pasarela antes de despachar.',
  duplicate_payment:
    'Este pedido recibió más de un pago. Revisa en el panel de la pasarela si corresponde devolver uno.',
  order_not_payable:
    'Se recibió un pago para un pedido que ya no se podía pagar. Revísalo antes de despachar.',
} as const

export const SHIPPING_METHOD_LABELS = {
  delivery: 'Despacho',
  pickup: 'Retiro en tienda',
} as const

/** Etiquetas de entrega según el método de envío del pedido. */
export const FULFILLMENT_LABELS = {
  unfulfilled: 'Pendiente',
  fulfilled_delivery: 'Despachado',
  fulfilled_pickup: 'Entregado',
} as const

export const FULFILLMENT_FILTER_LABELS = {
  '': 'Todas',
  unfulfilled: 'Por despachar',
  fulfilled: 'Entregados',
} as const

export const PAYMENT_EVENT_KIND_LABELS = {
  created: 'Creado',
  transition: 'Cambio de estado',
  review: 'Revisión',
} as const

export const PAYMENT_SOURCE_LABELS = {
  create: 'Al crear el pago',
  webhook: 'Aviso de la pasarela',
  return: 'Vuelta del comprador',
  job: 'Revisión automática',
} as const

export const INVOICE_CARD_TITLE = 'Datos de factura'
export const INVOICE_BADGE_LABEL = 'Factura'
export const INVOICE_FILTER_LABELS = {
  all: 'Todos',
  invoice: 'Con factura',
} as const

export const TEST_MODE_NOTICE = 'Estos pedidos son de prueba. No son ventas reales.'
export const TEST_ORDER_NOTICE = 'Este pedido es de prueba. No es una venta real.'
export const NO_PAYMENTS_MESSAGE = 'El comprador aún no inició un pago.'
export const EMPTY_ORDERS_MESSAGE =
  'Todavía no hay pedidos en este modo. Instala el widget en tu sitio para empezar a vender. Las claves y los dominios permitidos están en Configuración → Tienda.'
export const STORE_SETTINGS_HREF = '/settings/store'
export const STORE_SETTINGS_LABEL = 'Configuración → Tienda'

/** Un RUT normalizado («77777777-7») con puntos y guion («77.777.777-7»). Lo que no tiene esa forma queda igual. */
export function formatRut(normalized: string): string {
  const match = /^(\d{1,8})-([0-9Kk])$/.exec(normalized)
  if (!match) return normalized
  const body = match[1].replace(/\B(?=(\d{3})+(?!\d))/g, '.')
  return `${body}-${match[2].toUpperCase()}`
}

function fromMap(map: Record<string, string>, key: string): string {
  return Object.hasOwn(map, key) ? map[key] : key
}

export function orderStatusLabel(status: string): string {
  return fromMap(ORDER_STATUS_LABELS, status)
}

export function paymentStatusLabel(status: string): string {
  return fromMap(PAYMENT_STATUS_LABELS, status)
}

export function reviewReasonLabel(reason: string): string {
  return fromMap(REVIEW_REASON_LABELS, reason)
}

export function shippingMethodLabel(method: string): string {
  return fromMap(SHIPPING_METHOD_LABELS, method)
}

/** Etiqueta de entrega para listado o detalle. Vacío si el pedido no está pagado. */
export function fulfillmentLabel(
  status: string,
  fulfillmentStatus: string,
  shippingMethod: string,
): string {
  if (status !== 'paid') return ''
  if (fulfillmentStatus === 'unfulfilled') return FULFILLMENT_LABELS.unfulfilled
  if (fulfillmentStatus === 'fulfilled') {
    return shippingMethod === 'pickup'
      ? FULFILLMENT_LABELS.fulfilled_pickup
      : FULFILLMENT_LABELS.fulfilled_delivery
  }
  return fulfillmentStatus
}

export function fulfillmentActionLabel(shippingMethod: string): string {
  return shippingMethod === 'pickup' ? 'Marcar como entregado' : 'Marcar como despachado'
}

export function paymentEventKindLabel(kind: string): string {
  return fromMap(PAYMENT_EVENT_KIND_LABELS, kind)
}

export function paymentSourceLabel(source: string): string {
  return fromMap(PAYMENT_SOURCE_LABELS, source)
}
