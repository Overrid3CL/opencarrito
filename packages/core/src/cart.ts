import { MAX_LINES, MAX_QUANTITY, type Item, type ItemOption } from './item'

/**
 * Una línea es un producto más las opciones elegidas. `key` la identifica: el
 * `id` si el producto no tiene opciones, y `id#["XL",null]` si las tiene.
 */
export type Line = Item & { quantity: number; selected: Record<string, string>; key: string }
export type Cart = { lines: Line[] }
export type CartResult = {
  cart: Cart
  capped?: { id: string; max: number }
  full?: true
}

export const emptyCart: Cart = { lines: [] }

function copyLine(line: Line): Line {
  return { ...line, selected: { ...line.selected } }
}

function copyCart(cart: Cart): Cart {
  return { lines: cart.lines.map(copyLine) }
}

function limitOf(item: Item): number {
  if (item.maxQuantity === undefined) return MAX_QUANTITY
  return Math.min(MAX_QUANTITY, item.maxQuantity)
}

function chosen(selected: Record<string, string>, name: string): string | undefined {
  const value = selected[name]
  return typeof value === 'string' ? value : undefined
}

/** `#` no puede aparecer en un `id`, así que una clave con opciones nunca choca con otra sin ellas. */
export function lineKey(
  id: string,
  options: ItemOption[] | undefined,
  selected: Record<string, string>,
): string {
  if (!options?.length) return id
  return `${id}#${JSON.stringify(options.map((option) => chosen(selected, option.name) ?? null))}`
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
  const weight = next.weight !== undefined ? next.weight : previous?.weight
  if (weight !== undefined) item.weight = weight
  if (next.options !== undefined) item.options = next.options
  return item
}

/** Unidades de las otras líneas del mismo producto. */
function others(cart: Cart, line: { id: string; key: string }): number {
  let total = 0
  for (const other of cart.lines) {
    if (other.id === line.id && other.key !== line.key) total += other.quantity
  }
  return total
}

/** Pone al día los datos del producto en todas sus líneas y funde las que queden iguales. */
function refresh(cart: Cart, item: Item) {
  const lines: Line[] = []
  for (const line of cart.lines) {
    if (line.id !== item.id) {
      lines.push(line)
      continue
    }
    const { options: _old, ...rest } = line
    const updated: Line = { ...rest, ...item, selected: {}, key: '', quantity: line.quantity }
    for (const [name, value] of Object.entries(line.selected)) {
      const option = item.options?.find((candidate) => candidate.name === name)
      if (option?.values.some((candidate) => candidate.name === value)) updated.selected[name] = value
    }
    updated.key = lineKey(updated.id, updated.options, updated.selected)
    const twin = lines.find((other) => other.key === updated.key)
    if (twin) twin.quantity = Math.min(twin.quantity + updated.quantity, MAX_QUANTITY)
    else lines.push(updated)
  }
  cart.lines = lines
}

export function addItem(cart: Cart, item: Item, quantity: number): CartResult {
  if (!Number.isInteger(quantity) || quantity < 1) {
    return { cart: copyCart(cart) }
  }

  const next = copyCart(cart)
  const merged = withOptional(
    next.lines.find((line) => line.id === item.id),
    item,
  )
  refresh(next, merged)

  const selected = item.selected ?? {}
  const key = lineKey(item.id, merged.options, selected)
  const index = next.lines.findIndex((line) => line.key === key)
  if (index === -1 && next.lines.length >= MAX_LINES) {
    return { cart: copyCart(cart), full: true }
  }

  const max = limitOf(merged)
  const room = max - others(next, { id: item.id, key })
  const desired = (index === -1 ? 0 : next.lines[index].quantity) + quantity
  const qty = Math.min(desired, room)
  if (qty < 1) return { cart: next, capped: { id: item.id, max } }

  const line: Line = { ...merged, selected: { ...selected }, key, quantity: qty }
  if (index === -1) next.lines.push(line)
  else next.lines[index] = line

  if (qty < desired) return { cart: next, capped: { id: item.id, max } }
  return { cart: next }
}

export function setQuantity(cart: Cart, key: string, quantity: number): CartResult {
  const index = cart.lines.findIndex((line) => line.key === key)
  if (index === -1) return { cart: copyCart(cart) }
  if (!Number.isInteger(quantity)) return { cart: copyCart(cart) }
  if (quantity < 1) return { cart: removeItem(cart, key) }

  const next = copyCart(cart)
  const line = next.lines[index]
  const max = limitOf(line)
  const qty = Math.min(quantity, max - others(next, line))
  line.quantity = qty
  if (qty < quantity) return { cart: next, capped: { id: line.id, max } }
  return { cart: next }
}

export function removeItem(cart: Cart, key: string): Cart {
  return { lines: cart.lines.filter((line) => line.key !== key).map(copyLine) }
}

/** Cambia lo elegido en una línea. Si queda igual a otra, se funden sumando cantidades. */
export function selectOption(cart: Cart, key: string, option: string, value: string): CartResult {
  const next = copyCart(cart)
  const line = next.lines.find((candidate) => candidate.key === key)
  const known = line?.options
    ?.find((candidate) => candidate.name === option)
    ?.values.some((candidate) => candidate.name === value)
  if (!line || !known) return { cart: next }

  line.selected = { ...line.selected, [option]: value }
  line.key = lineKey(line.id, line.options, line.selected)
  const twin = next.lines.find((other) => other !== line && other.key === line.key)
  if (!twin) return { cart: next }

  const desired = twin.quantity + line.quantity
  twin.quantity = Math.min(desired, MAX_QUANTITY)
  next.lines = next.lines.filter((other) => other !== line)
  if (twin.quantity < desired) return { cart: next, capped: { id: line.id, max: MAX_QUANTITY } }
  return { cart: next }
}

export function count(cart: Cart): number {
  let total = 0
  for (const line of cart.lines) total += line.quantity
  return total
}

/** Precio del catálogo más los modificadores de lo elegido. */
export function unitPrice(line: Line): number {
  let price = line.price
  for (const option of line.options ?? []) {
    const value = option.values.find((candidate) => candidate.name === chosen(line.selected, option.name))
    price += value?.price_delta ?? 0
  }
  return price
}

export function subtotal(cart: Cart): number {
  let total = 0
  for (const line of cart.lines) total += unitPrice(line) * line.quantity
  return total
}

/** Todas las líneas tienen todas sus opciones elegidas. */
export function isComplete(cart: Cart): boolean {
  return cart.lines.every((line) =>
    (line.options ?? []).every((option) => chosen(line.selected, option.name) !== undefined),
  )
}
