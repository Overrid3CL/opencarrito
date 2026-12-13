import type { Customer, InvoiceForm, Shipping } from '@opencarrito/core'

export type PendingOrder = {
  token: string
  number: number
  total: number
  fingerprint: string
}

export type CheckoutSession = {
  customer: Customer
  shipping: Shipping
  gatewayId?: string
  coupon?: string
  /** Datos de factura que el comprador escribió en esta visita. Solo en sessionStorage, nunca en localStorage. */
  invoice?: InvoiceForm
  order?: PendingOrder
  seen: string[]
}

const memory = new Map<string, string>()

export function sessionKey(publicKey: string): string {
  return `opencarrito:checkout:v1:${publicKey}`
}

function browserSessionStorage(): Storage | null {
  try {
    return sessionStorage
  } catch {
    return null
  }
}

function defaultSession(): CheckoutSession {
  return {
    customer: { email: '', name: '', phone: '', rut: '' },
    shipping: { method: 'delivery', line1: '', line2: '', comuna: '', region: '' },
    seen: [],
  }
}

function isCustomer(value: unknown): value is Customer {
  if (!value || typeof value !== 'object') return false
  const customer = value as Customer
  return (
    typeof customer.email === 'string' &&
    typeof customer.name === 'string' &&
    typeof customer.phone === 'string' &&
    typeof customer.rut === 'string'
  )
}

function isShipping(value: unknown): value is Shipping {
  if (!value || typeof value !== 'object') return false
  const shipping = value as Shipping
  if (shipping.method === 'pickup') return true
  if (shipping.method !== 'delivery') return false
  return (
    typeof shipping.line1 === 'string' &&
    typeof shipping.line2 === 'string' &&
    typeof shipping.comuna === 'string' &&
    typeof shipping.region === 'string'
  )
}

function isInvoice(value: unknown): value is InvoiceForm {
  if (!value || typeof value !== 'object') return false
  const invoice = value as InvoiceForm
  return (
    typeof invoice.requested === 'boolean' &&
    typeof invoice.businessName === 'string' &&
    typeof invoice.rut === 'string' &&
    typeof invoice.activity === 'string' &&
    typeof invoice.line1 === 'string' &&
    typeof invoice.region === 'string' &&
    typeof invoice.comuna === 'string'
  )
}

function isPendingOrder(value: unknown): value is PendingOrder {
  if (!value || typeof value !== 'object') return false
  const order = value as PendingOrder
  return (
    typeof order.token === 'string' &&
    typeof order.number === 'number' &&
    typeof order.total === 'number' &&
    typeof order.fingerprint === 'string'
  )
}

function parseSession(raw: string | null): CheckoutSession {
  if (!raw) return defaultSession()
  try {
    const parsed = JSON.parse(raw) as Partial<CheckoutSession>
    const session = defaultSession()
    if (isCustomer(parsed.customer)) session.customer = parsed.customer
    if (isShipping(parsed.shipping)) session.shipping = parsed.shipping
    if (typeof parsed.gatewayId === 'string') session.gatewayId = parsed.gatewayId
    if (typeof parsed.coupon === 'string' && parsed.coupon !== '') session.coupon = parsed.coupon
    if (isInvoice(parsed.invoice)) session.invoice = parsed.invoice
    if (isPendingOrder(parsed.order)) session.order = parsed.order
    if (Array.isArray(parsed.seen) && parsed.seen.every((item) => typeof item === 'string')) {
      session.seen = parsed.seen
    }
    return session
  } catch {
    return defaultSession()
  }
}

export type SessionStore = {
  read(): CheckoutSession
  write(session: CheckoutSession): void
  clear(): void
}

export function createSessionStore(options: {
  publicKey: string
  storage?: Storage | null
}): SessionStore {
  const key = sessionKey(options.publicKey)
  let backend = options.storage === undefined ? browserSessionStorage() : options.storage
  let disabled = backend === null

  function readRaw(): string | null {
    if (disabled || !backend) return memory.get(key) ?? null
    try {
      return backend.getItem(key)
    } catch {
      disabled = true
      backend = null
      return memory.get(key) ?? null
    }
  }

  function writeRaw(value: string) {
    memory.set(key, value)
    if (disabled || !backend) return
    try {
      backend.setItem(key, value)
    } catch {
      disabled = true
      backend = null
    }
  }

  return {
    read() {
      return parseSession(readRaw())
    },
    write(session) {
      writeRaw(JSON.stringify(session))
    },
    clear() {
      memory.delete(key)
      if (disabled || !backend) return
      try {
        backend.removeItem(key)
      } catch {
        disabled = true
        backend = null
      }
    },
  }
}
