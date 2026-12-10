import type {
  CartInvalidItem,
  Config,
  CreateOrderRequest,
  OrderPreview,
  Region,
} from './api-types'
import type { Cart } from './cart'
import { subtotal } from './cart'
import { isRegionCode } from './regions'
import { normalizeRut } from './rut'

export type Customer = { email: string; name: string; phone: string; rut: string }
export type Shipping =
  | { method: 'delivery'; line1: string; line2: string; comuna: string; region: string }
  | { method: 'pickup' }

export type FieldErrors = Record<string, string>

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
const PHONE_PATTERN = /^\+?[0-9]{8,15}$/
const ORDER_TOKEN_PATTERN = /^[A-Za-z0-9_-]{43}$/

export function validateCheckout(customer: Customer, shipping: Shipping): FieldErrors {
  const errors: FieldErrors = {}
  const email = customer.email.trim()
  if (!email) errors['customer.email'] = 'El correo es obligatorio'
  else if (email.length > 254 || !EMAIL_PATTERN.test(email)) {
    errors['customer.email'] = 'El correo no es válido'
  }

  const name = customer.name.trim()
  if (!name) errors['customer.name'] = 'El nombre es obligatorio'
  else if (name.length > 120) errors['customer.name'] = 'El nombre es demasiado largo'

  const phone = customer.phone.replace(/\s+/g, '')
  if (customer.phone.trim() !== '' && !PHONE_PATTERN.test(phone)) {
    errors['customer.phone'] = 'El teléfono no es válido'
  }

  if (customer.rut.trim() !== '' && normalizeRut(customer.rut) === null) {
    errors['customer.rut'] = 'El RUT no es válido'
  }

  if (shipping.method === 'delivery') {
    const line1 = shipping.line1.trim()
    if (!line1) errors['shipping.address.line1'] = 'La dirección es obligatoria'
    else if (line1.length > 200) errors['shipping.address.line1'] = 'La dirección es demasiado larga'

    if (shipping.line2.trim().length > 200) {
      errors['shipping.address.line2'] = 'El complemento es demasiado largo'
    }

    const comuna = shipping.comuna.trim()
    if (!comuna) errors['shipping.address.comuna'] = 'La comuna es obligatoria'
    else if (comuna.length > 80) errors['shipping.address.comuna'] = 'La comuna es demasiado larga'

    if (!isRegionCode(shipping.region)) {
      errors['shipping.address.region'] = 'La región no es válida'
    }
  }

  return errors
}

export function expectedTotal(
  cart: Cart,
  config: Config,
  method: 'delivery' | 'pickup',
): number {
  const shippingCost = method === 'delivery' ? config.shipping.delivery.cost : 0
  return subtotal(cart) + shippingCost
}

export function buildOrderRequest(
  cart: Cart,
  customer: Customer,
  shipping: Shipping,
  total: number,
): CreateOrderRequest {
  const body: CreateOrderRequest = {
    items: cart.lines.map((line) => ({ id: line.id, quantity: line.quantity })),
    customer: {
      email: customer.email.trim(),
      name: customer.name.trim(),
    },
    shipping: { method: shipping.method },
    expected_total: total,
  }

  const phone = customer.phone.replace(/\s+/g, '')
  if (phone !== '') body.customer.phone = phone

  const rut = normalizeRut(customer.rut)
  if (rut) body.customer.rut = rut

  if (shipping.method === 'delivery') {
    const address: NonNullable<CreateOrderRequest['shipping']['address']> = {
      line1: shipping.line1.trim(),
      comuna: shipping.comuna.trim(),
      region: shipping.region as Region,
    }
    const line2 = shipping.line2.trim()
    if (line2 !== '') address.line2 = line2
    body.shipping.address = address
  }

  return body
}

export function orderFingerprint(cart: Cart, customer: Customer, shipping: Shipping): string {
  const payload = {
    items: cart.lines.map((line) => ({ id: line.id, quantity: line.quantity })),
    customer: {
      email: customer.email.trim(),
      name: customer.name.trim(),
      phone: customer.phone.replace(/\s+/g, ''),
      rut: customer.rut.trim() === '' ? '' : (normalizeRut(customer.rut) ?? customer.rut.trim()),
    },
    shipping:
      shipping.method === 'pickup'
        ? { method: 'pickup' }
        : {
            method: 'delivery',
            line1: shipping.line1.trim(),
            line2: shipping.line2.trim(),
            comuna: shipping.comuna.trim(),
            region: shipping.region,
          },
  }
  return JSON.stringify(payload)
}

export function applyPreview(cart: Cart, preview: OrderPreview): Cart {
  const byId = new Map(preview.items.map((item) => [item.id, item]))
  return {
    lines: cart.lines.map((line) => {
      const previewItem = byId.get(line.id)
      if (!previewItem) return { ...line }
      return {
        ...line,
        name: previewItem.name,
        price: previewItem.unit_price,
      }
    }),
  }
}

export function applyCartProblems(cart: Cart, items: CartInvalidItem[]): Cart {
  const problems = new Map(items.map((item) => [item.id, item]))
  const lines = []
  for (const line of cart.lines) {
    const problem = problems.get(line.id)
    if (!problem) {
      lines.push({ ...line })
      continue
    }
    if (problem.code === 'not_found') continue
    if (problem.code === 'max_quantity_exceeded') {
      const max = problem.max_quantity ?? line.quantity
      if (max < 1) continue
      lines.push({ ...line, quantity: Math.min(line.quantity, max), maxQuantity: max })
      continue
    }
    lines.push({ ...line })
  }
  return { lines }
}

export function isOrderToken(value: string): boolean {
  return ORDER_TOKEN_PATTERN.test(value)
}
