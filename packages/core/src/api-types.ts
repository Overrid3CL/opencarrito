export type Money = number

export type Region =
  | 'AP'
  | 'TA'
  | 'AN'
  | 'AT'
  | 'CO'
  | 'VS'
  | 'RM'
  | 'LI'
  | 'ML'
  | 'NB'
  | 'BI'
  | 'AR'
  | 'LR'
  | 'LL'
  | 'AI'
  | 'MA'

/** Respuesta de `GET /comunas`: las regiones en su orden, cada una con sus comunas en orden alfabético. */
export type Comunas = {
  regions: Array<{ code: Region; comunas: Array<{ code: string; name: string }> }>
}

export type Config = {
  store: { name: string }
  livemode: boolean
  currency: 'CLP'
  shipping: {
    delivery: {
      enabled: boolean
      /** `flat`: costo fijo. `zones`: depende de la comuna y del peso; se conoce al cotizar. */
      mode: 'flat' | 'zones'
      /** `null` con `mode` `zones`. */
      cost: Money | null
    }
    pickup: { enabled: boolean; instructions: string }
  }
  gateways: Array<{ id: string; label: string }>
  /**
   * Si la tienda ofrece factura. El servidor siempre lo envía; aquí es opcional para que el
   * widget no falle contra una configuración que no lo trae (equivale a «no ofrece»).
   */
  invoice?: { enabled: boolean }
}

/** Datos de factura de la petición. Todos son obligatorios; el servidor agrega `comuna_code`. */
export type InvoiceRequest = {
  business_name: string
  rut: string
  activity: string
  address: { line1: string; comuna: string; region: Region }
}

/** Una línea de la petición: producto, cantidad y opciones elegidas (nombre → valor). */
export type RequestItem = {
  id: string
  quantity: number
  options?: Record<string, string>
}

export type CreateOrderRequest = {
  items: RequestItem[]
  customer: {
    email: string
    name: string
    phone?: string
    rut?: string
  }
  shipping: {
    method: 'delivery' | 'pickup'
    address?: {
      line1: string
      line2?: string
      comuna: string
      region: Region
    }
  }
  expected_total: Money
  /** Código del cupón tal como lo escribió el comprador, ya normalizado. Se omite sin cupón. */
  coupon?: string
  /** Solo si el comprador eligió «Factura»; sin `invoice` el pedido va con boleta. */
  invoice?: InvoiceRequest
}

/** Lo elegido en una línea, con el modificador que el servidor aplicó. */
export type OrderItemOption = {
  name: string
  value: string
  price_delta: number
}

export type OrderItem = {
  id: string
  name: string
  /** Precio del catálogo más los modificadores de `options`. */
  unit_price: Money
  quantity: number
  options: OrderItemOption[]
  total: Money
  image_url?: string
  url?: string
}

export type OrderTotals = {
  currency: 'CLP'
  subtotal: Money
  discount_total: Money
  shipping_total: Money
  total: Money
  tax_included: Money
}

export type QuoteRequest = {
  items: RequestItem[]
  shipping: {
    method: 'delivery' | 'pickup'
    /** Destino; obligatorio con `delivery`, no se envía con `pickup`. */
    address?: { region: Region; comuna: string }
  }
  coupon?: string
}

/** Resultado del cupón en una cotización: aplicado, o por qué no. */
export type QuoteCoupon = {
  code: string
  applied: boolean
  reason?: 'invalid' | 'min_subtotal'
  min_subtotal?: Money
}

export type Quote = OrderTotals & {
  items: OrderItem[]
  coupon?: QuoteCoupon | null
}

export type OrderStatus = 'pending_payment' | 'paid' | 'expired' | 'cancelled'
export type PaymentStatus = 'created' | 'pending' | 'paid' | 'failed' | 'cancelled' | 'expired'

export type Order = OrderTotals & {
  number: number
  status: OrderStatus
  livemode: boolean
  items: OrderItem[]
  shipping_method: 'delivery' | 'pickup'
  last_payment_status?: PaymentStatus
  created_at: string
  expires_at: string
  paid_at?: string
}

export type CreatedOrder = Order & { token: string }

export type PaymentSession = {
  payment_id: string
  redirect_url: string
}

export type ErrorBody = {
  code: string
  message?: string
  fields?: Record<string, string>
  request_id?: string
  items?: CartInvalidItem[]
  preview?: OrderPreview
  /**
   * Con `coupon_invalid`: por qué el cupón no se aplicó. Con
   * `shipping_destination_unavailable`: `no_zone` (ninguna zona cubre la comuna) o
   * `too_heavy` (el peso no cabe en las tarifas de su zona).
   */
  reason?: 'invalid' | 'min_subtotal' | 'no_zone' | 'too_heavy'
  min_subtotal?: Money
}

export type CartInvalidItem = {
  id: string
  code: 'not_found' | 'options_invalid' | 'duplicated' | 'max_quantity_exceeded'
  max_quantity?: number
  /** Posición en `items` de la primera línea afectada. */
  index: number
}

export type OrderPreview = OrderTotals & {
  items: OrderItem[]
  coupon?: QuoteCoupon | null
}
