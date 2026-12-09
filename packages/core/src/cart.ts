import { MAX_LINES, MAX_QUANTITY, type Item } from './item'

export type Line = Item & { quantity: number }
export type Cart = { lines: Line[] }
export type CartResult = {
  cart: Cart
  capped?: { id: string; max: number }
  full?: true
}

export const emptyCart: Cart = { lines: [] }

function copyLine(line: Line): Line {
  return { ...line }
}

function copyCart(cart: Cart): Cart {
  return { lines: cart.lines.map(copyLine) }
}

function limitOf(item: Item): number {
  if (item.maxQuantity === undefined) return MAX_QUANTITY
  return Math.min(MAX_QUANTITY, item.maxQuantity)
}

function withOptional(previous: Item | undefined, next: Item): Item {
  const item: Item = { id: next.id, name: next.name, price: next.price }
  const url = next.url !== undefined ? next.url : previous?.url
  const image = next.image !== undefined ? next.image : previous?.image
  const description = next.description !== undefined ? next.description : previous?.description
  const maxQuantity = next.maxQuantity !== undefined ? next.maxQuantity : previous?.maxQuantity
  if (url !== undefined) item.url = url
  if (image !== undefined) item.image = image
  if (description !== undefined) item.description = description
  if (maxQuantity !== undefined) item.maxQuantity = maxQuantity
  return item
}

export function addItem(cart: Cart, item: Item, quantity: number): CartResult {
  if (!Number.isInteger(quantity) || quantity < 1) {
    return { cart: copyCart(cart) }
  }

  const index = cart.lines.findIndex((line) => line.id === item.id)
  if (index === -1 && cart.lines.length >= MAX_LINES) {
    return { cart: copyCart(cart), full: true }
  }

  const next = copyCart(cart)
  const previous = index === -1 ? undefined : next.lines[index]
  const merged = withOptional(previous, item)
  const max = limitOf(merged)
  const desired = (previous?.quantity ?? 0) + quantity
  const qty = Math.min(desired, max)
  const line: Line = { ...merged, quantity: qty }
  if (index === -1) next.lines.push(line)
  else next.lines[index] = line

  if (qty < desired) return { cart: next, capped: { id: item.id, max } }
  return { cart: next }
}

export function setQuantity(cart: Cart, id: string, quantity: number): CartResult {
  const index = cart.lines.findIndex((line) => line.id === id)
  if (index === -1) return { cart: copyCart(cart) }
  if (!Number.isInteger(quantity)) return { cart: copyCart(cart) }
  if (quantity < 1) {
    return { cart: { lines: cart.lines.filter((line) => line.id !== id).map(copyLine) } }
  }

  const next = copyCart(cart)
  const max = limitOf(next.lines[index])
  const qty = Math.min(quantity, max)
  next.lines[index] = { ...next.lines[index], quantity: qty }
  if (qty < quantity) return { cart: next, capped: { id, max } }
  return { cart: next }
}

export function removeItem(cart: Cart, id: string): Cart {
  return { lines: cart.lines.filter((line) => line.id !== id).map(copyLine) }
}

export function count(cart: Cart): number {
  let total = 0
  for (const line of cart.lines) total += line.quantity
  return total
}

export function subtotal(cart: Cart): number {
  let total = 0
  for (const line of cart.lines) total += line.price * line.quantity
  return total
}
