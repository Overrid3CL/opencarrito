export type Item = {
  id: string
  name: string
  price: number
  url?: string
  image?: string
  description?: string
  maxQuantity?: number
}

export type ItemProblem = {
  field: string
  attribute: string
  message: string
}

export type ParseResult =
  | { ok: true; item: Item; quantity: number }
  | { ok: false; problems: ItemProblem[] }

export const ITEM_ID_PATTERN = /^[A-Za-z0-9._:-]{1,100}$/
export const MAX_QUANTITY = 999
export const MAX_PRICE = 999_999_999_999
export const MAX_LINES = 100

const PRICE_PATTERN = /^[0-9]{1,12}$/
const QTY_PATTERN = /^[0-9]{1,3}$/

const ATTRIBUTE = {
  id: 'data-item-id',
  name: 'data-item-name',
  price: 'data-item-price',
  url: 'data-item-url',
  image: 'data-item-image',
  description: 'data-item-description',
  quantity: 'data-item-quantity',
  maxQuantity: 'data-item-max-quantity',
} as const

type Fields = {
  id: unknown
  name: unknown
  price: unknown
  url: unknown
  image: unknown
  description: unknown
  maxQuantity: unknown
  quantity: unknown
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function problem(field: keyof typeof ATTRIBUTE, message: string): ItemProblem {
  return { field, attribute: ATTRIBUTE[field], message }
}

function readId(value: unknown): string | undefined {
  if (typeof value !== 'string') return undefined
  if (!ITEM_ID_PATTERN.test(value)) return undefined
  return value
}

function readName(value: unknown): string | undefined {
  if (typeof value !== 'string') return undefined
  const text = value.trim()
  if (text.length < 1 || text.length > 200) return undefined
  return text
}

function readPrice(value: unknown): number | undefined {
  if (typeof value === 'number') {
    if (!Number.isSafeInteger(value) || value < 1 || value > MAX_PRICE) return undefined
    return value
  }
  if (typeof value !== 'string' || !PRICE_PATTERN.test(value)) return undefined
  const price = Number(value)
  if (!Number.isSafeInteger(price) || price < 1 || price > MAX_PRICE) return undefined
  return price
}

function readQuantityValue(value: string | number): number | undefined {
  if (typeof value === 'number') {
    if (!Number.isInteger(value) || value < 1 || value > MAX_QUANTITY) return undefined
    return value
  }
  if (!QTY_PATTERN.test(value)) return undefined
  const quantity = Number(value)
  if (quantity < 1 || quantity > MAX_QUANTITY) return undefined
  return quantity
}

function readOptionalText(
  value: unknown,
  maxLength: number,
  trim: boolean,
): { ok: true; value?: string } | { ok: false } {
  if (value === undefined) return { ok: true }
  if (typeof value !== 'string') return { ok: false }
  const text = trim ? value.trim() : value
  if (text.length > maxLength) return { ok: false }
  if (text.length === 0) return { ok: true }
  return { ok: true, value: text }
}

function readMaxQuantity(value: unknown): { ok: true; value?: number } | { ok: false } {
  if (value === undefined) return { ok: true }
  if (typeof value === 'number') {
    if (!Number.isInteger(value) || value < 1 || value > MAX_QUANTITY) return { ok: false }
    return { ok: true, value }
  }
  if (typeof value !== 'string') return { ok: false }
  const quantity = readQuantityValue(value)
  if (quantity === undefined) return { ok: false }
  return { ok: true, value: quantity }
}

function validateFields(fields: Fields): ParseResult {
  const problems: ItemProblem[] = []

  const id = readId(fields.id)
  if (!id) {
    problems.push(
      problem('id', 'El identificador es obligatorio y usa solo letras, números y . _ : - (hasta 100).'),
    )
  }

  const name = readName(fields.name)
  if (!name) {
    problems.push(problem('name', 'El nombre es obligatorio y admite hasta 200 caracteres.'))
  }

  const price = readPrice(fields.price)
  if (price === undefined) {
    problems.push(
      problem('price', 'El precio debe ser un entero entre 1 y 999999999999, solo con dígitos.'),
    )
  }

  const url = readOptionalText(fields.url, 2000, false)
  if (!url.ok) {
    problems.push(problem('url', 'La URL admite hasta 2000 caracteres.'))
  }

  const image = readOptionalText(fields.image, 2000, false)
  if (!image.ok) {
    problems.push(problem('image', 'La imagen admite hasta 2000 caracteres.'))
  }

  const description = readOptionalText(fields.description, 1000, true)
  if (!description.ok) {
    problems.push(problem('description', 'La descripción admite hasta 1000 caracteres.'))
  }

  let quantity = 1
  if (fields.quantity !== undefined) {
    if (typeof fields.quantity !== 'string' && typeof fields.quantity !== 'number') {
      problems.push(problem('quantity', 'La cantidad debe ser un entero entre 1 y 999.'))
    } else {
      const parsed = readQuantityValue(fields.quantity)
      if (parsed === undefined) {
        problems.push(problem('quantity', 'La cantidad debe ser un entero entre 1 y 999.'))
      } else {
        quantity = parsed
      }
    }
  }

  const maxQuantity = readMaxQuantity(fields.maxQuantity)
  if (!maxQuantity.ok) {
    problems.push(problem('maxQuantity', 'La cantidad máxima debe ser un entero entre 1 y 999.'))
  }

  if (problems.length > 0 || !id || !name || price === undefined) {
    return { ok: false, problems }
  }

  const item: Item = { id, name, price }
  if (url.ok && url.value !== undefined) item.url = url.value
  if (image.ok && image.value !== undefined) item.image = image.value
  if (description.ok && description.value !== undefined) item.description = description.value
  if (maxQuantity.ok && maxQuantity.value !== undefined) item.maxQuantity = maxQuantity.value
  return { ok: true, item, quantity }
}

/** attrs: { 'data-item-id': '…', … }. Valores ausentes = undefined. */
export function parseItemAttributes(attrs: Record<string, string | undefined>): ParseResult {
  return validateFields({
    id: attrs[ATTRIBUTE.id],
    name: attrs[ATTRIBUTE.name],
    price: attrs[ATTRIBUTE.price],
    url: attrs[ATTRIBUTE.url],
    image: attrs[ATTRIBUTE.image],
    description: attrs[ATTRIBUTE.description],
    maxQuantity: attrs[ATTRIBUTE.maxQuantity],
    quantity: attrs[ATTRIBUTE.quantity],
  })
}

/** Misma validación para un objeto ya armado (API JavaScript). */
export function validateItem(input: unknown, quantity?: unknown): ParseResult {
  if (!isRecord(input)) {
    return validateFields({
      id: undefined,
      name: undefined,
      price: undefined,
      url: undefined,
      image: undefined,
      description: undefined,
      maxQuantity: undefined,
      quantity,
    })
  }
  return validateFields({
    id: input.id,
    name: input.name,
    price: input.price,
    url: input.url,
    image: input.image,
    description: input.description,
    maxQuantity: input.maxQuantity,
    quantity,
  })
}
