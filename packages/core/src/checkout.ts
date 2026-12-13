import type {
  CartInvalidItem,
  Config,
  CreateOrderRequest,
  OrderPreview,
  Region,
  RequestItem,
} from './api-types'
import type { Cart, Line } from './cart'
import { invoiceRequest, validateInvoice, type InvoiceForm } from './invoice'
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

export function validateCheckout(
  customer: Customer,
  shipping: Shipping,
  invoice?: InvoiceForm,
): FieldErrors {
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

  if (invoice) Object.assign(errors, validateInvoice(invoice))

  return errors
}

/** Lo que viaja por línea: el producto, la cantidad y, si tiene opciones, lo elegido en el orden del producto. */
export function requestItems(cart: Cart): RequestItem[] {
  return cart.lines.map((line) => {
    const item: RequestItem = { id: line.id, quantity: line.quantity }
    if (line.options?.length) {
      item.options = Object.fromEntries(
        line.options.map((option) => [option.name, line.selected[option.name]]),
      )
    }
    return item
  })
}

export function buildOrderRequest(
  cart: Cart,
  customer: Customer,
  shipping: Shipping,
  total: number,
  coupon = '',
  invoice?: InvoiceForm,
): CreateOrderRequest {
  const body: CreateOrderRequest = {
    items: requestItems(cart),
    customer: {
      email: customer.email.trim(),
      name: customer.name.trim(),
    },
    shipping: { method: shipping.method },
    expected_total: total,
  }
  if (coupon !== '') body.coupon = coupon
  const invoiceBody = invoiceRequest(invoice)
  if (invoiceBody) body.invoice = invoiceBody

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

export function orderFingerprint(
  cart: Cart,
  customer: Customer,
  shipping: Shipping,
  coupon = '',
  invoice?: InvoiceForm,
): string {
  const invoiceBody = invoiceRequest(invoice)
  const payload = {
    items: requestItems(cart),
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
    // Sin cupón la huella queda como siempre; con cupón un pedido pendiente sin él no se reutiliza.
    ...(coupon !== '' && { coupon }),
    // Igual con la factura: sin ella la huella no cambia; con ella, cambiar un dato crea un pedido nuevo.
    ...(invoiceBody && { invoice: invoiceBody }),
  }
  return JSON.stringify(payload)
}

/**
 * El servidor devuelve las líneas en el orden en que las recibió: la línea i de la
 * vista previa es la línea i del carrito. Su `unit_price` ya suma los modificadores.
 */
export function applyPreview(cart: Cart, preview: OrderPreview): Cart {
  return {
    lines: cart.lines.map((line, index) => {
      const item = preview.items[index]
      if (!item) return { ...line }
      const deltas = item.options.reduce((sum, option) => sum + option.price_delta, 0)
      return { ...line, name: item.name, price: item.unit_price - deltas }
    }),
  }
}

/** Cada problema trae la posición de su primera línea (`index`) en el carrito que se envió. */
export function applyCartProblems(cart: Cart, items: CartInvalidItem[]): Cart {
  const drop = new Set<number>()
  const limits = new Map<string, number>()
  for (const problem of items) {
    const line = cart.lines[problem.index]
    if (!line || line.id !== problem.id) continue
    if (problem.code === 'options_invalid') drop.add(problem.index)
    if (problem.code === 'not_found') {
      cart.lines.forEach((other, index) => other.id === line.id && drop.add(index))
    }
    if (problem.code === 'max_quantity_exceeded') limits.set(line.id, problem.max_quantity ?? 0)
  }
  const lines: Line[] = []
  cart.lines.forEach((line, index) => {
    if (drop.has(index)) return
    const max = limits.get(line.id)
    if (max === undefined) {
      lines.push({ ...line, selected: { ...line.selected } })
      return
    }
    // El máximo es del producto: las líneas se reparten lo que cabe, en orden.
    const used = lines.reduce((sum, other) => sum + (other.id === line.id ? other.quantity : 0), 0)
    const quantity = Math.min(line.quantity, max - used)
    if (quantity >= 1) lines.push({ ...line, selected: { ...line.selected }, quantity, maxQuantity: max })
  })
  return { lines }
}

export function isOrderToken(value: string): boolean {
  return ORDER_TOKEN_PATTERN.test(value)
}
