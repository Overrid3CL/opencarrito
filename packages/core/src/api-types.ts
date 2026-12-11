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

export type Config = {
  store: { name: string }
  livemode: boolean
  currency: 'CLP'
  shipping: {
    delivery: { enabled: boolean; cost: Money }
    pickup: { enabled: boolean; instructions: string }
  }
  gateways: Array<{ id: string; label: string }>
}

export type CreateOrderRequest = {
  items: Array<{ id: string; quantity: number }>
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
}

export type OrderItem = {
  id: string
  name: string
  unit_price: Money
  quantity: number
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
  items: Array<{ id: string; quantity: number }>
  shipping: { method: 'delivery' | 'pickup' }
}

export type Quote = OrderTotals & {
  items: OrderItem[]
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
}

export type CartInvalidItem = {
  id: string
  code: 'not_found' | 'duplicated' | 'max_quantity_exceeded'
  max_quantity?: number
}

export type OrderPreview = OrderTotals & {
  items: OrderItem[]
}
