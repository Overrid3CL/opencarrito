/** Un valor elegible y lo que suma (o resta, si es negativo) al precio. */
export type OptionValue = { name: string; price_delta: number }
/** Una opción del producto («Talla»). El orden es el orden en que se muestra. */
export type ItemOption = { name: string; values: OptionValue[] }

export type Item = {
  id: string
  name: string
  price: number
  url?: string
  image?: string
  description?: string
  maxQuantity?: number
  /** Peso unitario en gramos (0 a 1 000 000). Lo usa el despacho por zonas; falta si no se declaró. */
  weight?: number
  options?: ItemOption[]
  /** Lo ya elegido: nombre de la opción → valor. Puede ser parcial. */
  selected?: Record<string, string>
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
export const MAX_WEIGHT = 1_000_000
export const MAX_LINES = 100
export const MAX_OPTIONS = 5
export const MAX_OPTION_VALUES = 50
export const MAX_OPTION_NAME = 50

const PRICE_PATTERN = /^[0-9]{1,12}$/
const QTY_PATTERN = /^[0-9]{1,3}$/
const WEIGHT_PATTERN = /^[0-9]{1,7}$/

const ATTRIBUTE = {
  id: 'data-item-id',
  name: 'data-item-name',
  price: 'data-item-price',
  url: 'data-item-url',
  image: 'data-item-image',
  description: 'data-item-description',
  quantity: 'data-item-quantity',
  maxQuantity: 'data-item-max-quantity',
  weight: 'data-item-weight',
  options: 'data-item-options',
  selected: 'data-item-selected',
} as const

type Fields = {
  id: unknown
  name: unknown
  price: unknown
  url: unknown
  image: unknown
  description: unknown
  maxQuantity: unknown
  weight: unknown
  quantity: unknown
  options: unknown
  selected: unknown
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

/** Gramos enteros, de 0 a MAX_WEIGHT. Como texto, solo dígitos. */
function readWeight(value: unknown): { ok: true; value?: number } | { ok: false } {
  if (value === undefined) return { ok: true }
  if (typeof value === 'number') {
    if (!Number.isInteger(value) || value < 0 || value > MAX_WEIGHT) return { ok: false }
    return { ok: true, value }
  }
  if (typeof value !== 'string' || !WEIGHT_PATTERN.test(value)) return { ok: false }
  const grams = Number(value)
  if (grams > MAX_WEIGHT) return { ok: false }
  return { ok: true, value: grams }
}

const NOT_JSON = Symbol('not-json')
const CONTROL_CHARS = /[\u0000-\u001f\u007f-\u009f]/

function parseJSON(text: string | undefined): unknown {
  if (text === undefined) return undefined
  try {
    return JSON.parse(text)
  } catch {
    return NOT_JSON
  }
}

/** 1 a 50 caracteres después de recortar y sin caracteres de control. */
function readLabel(value: unknown): string | undefined {
  if (typeof value !== 'string') return undefined
  const text = value.trim()
  const length = [...text].length
  if (length < 1 || length > MAX_OPTION_NAME || CONTROL_CHARS.test(text)) return undefined
  return text
}

function onlyKeys(value: Record<string, unknown>, ...keys: string[]): boolean {
  return Object.keys(value).every((key) => keys.includes(key))
}

function readValue(raw: unknown): OptionValue | undefined {
  const entry = typeof raw === 'string' ? { name: raw } : raw
  if (!isRecord(entry) || !onlyKeys(entry, 'name', 'price_delta')) return undefined
  const name = readLabel(entry.name)
  const delta = entry.price_delta === undefined ? 0 : entry.price_delta
  if (name === undefined || typeof delta !== 'number') return undefined
  if (!Number.isSafeInteger(delta) || Math.abs(delta) > MAX_PRICE) return undefined
  return { name, price_delta: delta }
}

/** Normaliza los valores escritos como cadena a la forma completa. */
function readOptions(value: unknown): ItemOption[] | undefined {
  if (!Array.isArray(value) || value.length > MAX_OPTIONS) return undefined
  const names = new Set<string>()
  const options: ItemOption[] = []
  for (const raw of value) {
    if (!isRecord(raw) || !onlyKeys(raw, 'name', 'values') || !Array.isArray(raw.values)) return undefined
    const name = readLabel(raw.name)
    if (name === undefined || names.has(name)) return undefined
    if (raw.values.length < 1 || raw.values.length > MAX_OPTION_VALUES) return undefined
    names.add(name)
    const seen = new Set<string>()
    const values: OptionValue[] = []
    for (const rawValue of raw.values) {
      const parsed = readValue(rawValue)
      if (!parsed || seen.has(parsed.name)) return undefined
      seen.add(parsed.name)
      values.push(parsed)
    }
    options.push({ name, values })
  }
  return options
}

/** Con la combinación más barata el precio queda en 1 o más; con la más cara, en MAX_PRICE o menos. */
function priceFits(price: number, options: ItemOption[]): boolean {
  let lowest = price
  let highest = price
  for (const option of options) {
    const deltas = option.values.map((value) => value.price_delta)
    lowest += Math.min(...deltas)
    highest += Math.max(...deltas)
  }
  return lowest >= 1 && highest <= MAX_PRICE
}

function readSelected(
  value: unknown,
  options: ItemOption[],
): Record<string, string> | undefined {
  if (!isRecord(value)) return undefined
  const selected: Record<string, string> = {}
  for (const [name, chosen] of Object.entries(value)) {
    const option = options.find((candidate) => candidate.name === name)
    if (!option || !option.values.some((candidate) => candidate.name === chosen)) return undefined
    selected[name] = chosen as string
  }
  return selected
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

  const weight = readWeight(fields.weight)
  if (!weight.ok) {
    problems.push(problem('weight', 'El peso debe ser un entero en gramos, entre 0 y 1000000, solo con dígitos.'))
  }

  let options: ItemOption[] = []
  let selected: Record<string, string> = {}
  const parsedOptions = fields.options === undefined ? [] : readOptions(fields.options)
  if (parsedOptions === undefined || (price !== undefined && !priceFits(price, parsedOptions))) {
    problems.push(
      problem('options', 'Las opciones deben ser un arreglo JSON de hasta 5 opciones con sus valores.'),
    )
  } else {
    options = parsedOptions
    const parsedSelected =
      fields.selected === undefined ? {} : readSelected(fields.selected, options)
    if (parsedSelected === undefined) {
      problems.push(problem('selected', 'Lo elegido debe ser un objeto con opciones y valores que existan.'))
    } else {
      selected = parsedSelected
    }
  }

  if (problems.length > 0 || !id || !name || price === undefined) {
    return { ok: false, problems }
  }

  const item: Item = { id, name, price }
  if (url.ok && url.value !== undefined) item.url = url.value
  if (image.ok && image.value !== undefined) item.image = image.value
  if (description.ok && description.value !== undefined) item.description = description.value
  if (maxQuantity.ok && maxQuantity.value !== undefined) item.maxQuantity = maxQuantity.value
  if (weight.ok && weight.value !== undefined) item.weight = weight.value
  if (options.length > 0) item.options = options
  if (Object.keys(selected).length > 0) item.selected = selected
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
    weight: attrs[ATTRIBUTE.weight],
    quantity: attrs[ATTRIBUTE.quantity],
    options: parseJSON(attrs[ATTRIBUTE.options]),
    selected: parseJSON(attrs[ATTRIBUTE.selected]),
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
      weight: undefined,
      quantity,
      options: undefined,
      selected: undefined,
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
    weight: input.weight,
    quantity,
    options: input.options,
    selected: input.selected,
  })
}
