import { addItem, type Cart } from './cart'
import { validateItem } from './item'

export const STORAGE_VERSION = 1

export function storageKey(publicKey: string): string {
  return `opencarrito:cart:v1:${publicKey}`
}

export function serialize(cart: Cart): string {
  return JSON.stringify({ version: STORAGE_VERSION, lines: cart.lines })
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

/** Nunca lanza. Descarta una versión desconocida y las líneas que no pasan la validación. */
export function deserialize(raw: string | null): Cart {
  if (raw === null || raw === '') return { lines: [] }

  let parsed: unknown
  try {
    parsed = JSON.parse(raw)
  } catch {
    return { lines: [] }
  }

  if (!isRecord(parsed) || parsed.version !== STORAGE_VERSION || !Array.isArray(parsed.lines)) {
    return { lines: [] }
  }

  let cart: Cart = { lines: [] }
  for (const line of parsed.lines) {
    if (!isRecord(line)) continue
    const result = validateItem(line, line.quantity)
    if (!result.ok) continue
    cart = addItem(cart, result.item, result.quantity).cart
  }
  return cart
}
