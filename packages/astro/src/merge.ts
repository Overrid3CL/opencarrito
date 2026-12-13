import type { ItemOption } from '@opencarrito/core'
import type { Found } from './scan'

export type CatalogProduct = {
  id: string
  name: string
  price: number
  url?: string
  image_url?: string
  description?: string
  max_quantity?: number
  weight_grams?: number
  options?: ItemOption[]
}

export type Conflict = {
  id: string
  field: 'name' | 'price' | 'maxQuantity' | 'weight' | 'options'
  values: { file: string; value: string }[]
}

function maxQuantityKey(value: number | undefined): string {
  return value === undefined ? '' : String(value)
}

function weightKey(value: number | undefined): string {
  return value === undefined ? '' : String(value)
}

/** Forma normalizada y ordenada: dos botones coinciden si declaran lo mismo en el mismo orden. */
function optionsKey(options: ItemOption[] | undefined): string {
  return options?.length ? JSON.stringify(options) : ''
}

/** Fusiona botones encontrados en un catálogo; detecta contradicciones. */
export function mergeFound(found: Found[]): {
  products: CatalogProduct[]
  conflicts: Conflict[]
} {
  const ordered = [...found].sort((a, b) => {
    const byFile = a.file.localeCompare(b.file)
    if (byFile !== 0) return byFile
    return 0
  })

  type Acc = {
    id: string
    name: string
    price: number
    maxQuantity?: number
    weight?: number
    options?: ItemOption[]
    url?: string
    image?: string
    description?: string
    files: string[]
    nameValues: { file: string; value: string }[]
    priceValues: { file: string; value: string }[]
    maxValues: { file: string; value: string }[]
    weightValues: { file: string; value: string }[]
    optionValues: { file: string; value: string }[]
  }

  const byId = new Map<string, Acc>()

  for (const entry of ordered) {
    const existing = byId.get(entry.item.id)
    if (!existing) {
      byId.set(entry.item.id, {
        id: entry.item.id,
        name: entry.item.name,
        price: entry.item.price,
        maxQuantity: entry.item.maxQuantity,
        weight: entry.item.weight,
        options: entry.item.options,
        url: entry.item.url,
        image: entry.item.image,
        description: entry.item.description,
        files: [entry.file],
        nameValues: [{ file: entry.file, value: entry.item.name }],
        priceValues: [{ file: entry.file, value: String(entry.item.price) }],
        maxValues: [{ file: entry.file, value: maxQuantityKey(entry.item.maxQuantity) }],
        weightValues: [{ file: entry.file, value: weightKey(entry.item.weight) }],
        optionValues: [{ file: entry.file, value: optionsKey(entry.item.options) }],
      })
      continue
    }

    existing.files.push(entry.file)
    existing.nameValues.push({ file: entry.file, value: entry.item.name })
    existing.priceValues.push({ file: entry.file, value: String(entry.item.price) })
    existing.maxValues.push({
      file: entry.file,
      value: maxQuantityKey(entry.item.maxQuantity),
    })
    existing.weightValues.push({ file: entry.file, value: weightKey(entry.item.weight) })
    existing.optionValues.push({ file: entry.file, value: optionsKey(entry.item.options) })
  }

  const conflicts: Conflict[] = []
  const products: CatalogProduct[] = []

  const ids = [...byId.keys()].sort((a, b) => a.localeCompare(b))
  for (const id of ids) {
    const acc = byId.get(id)!
    const nameSet = new Set(acc.nameValues.map((v) => v.value))
    if (nameSet.size > 1) {
      conflicts.push({ id, field: 'name', values: acc.nameValues })
    }
    const priceSet = new Set(acc.priceValues.map((v) => v.value))
    if (priceSet.size > 1) {
      conflicts.push({ id, field: 'price', values: acc.priceValues })
    }
    const maxSet = new Set(acc.maxValues.map((v) => v.value))
    if (maxSet.size > 1) {
      conflicts.push({ id, field: 'maxQuantity', values: acc.maxValues })
    }

    const weightSet = new Set(acc.weightValues.map((v) => v.value))
    if (weightSet.size > 1) {
      conflicts.push({ id, field: 'weight', values: acc.weightValues })
    }

    const optionSet = new Set(acc.optionValues.map((v) => v.value))
    if (optionSet.size > 1) {
      conflicts.push({ id, field: 'options', values: acc.optionValues })
    }

    if (nameSet.size > 1 || priceSet.size > 1 || maxSet.size > 1 || weightSet.size > 1 || optionSet.size > 1) {
      continue
    }

    const product: CatalogProduct = {
      id: acc.id,
      name: acc.name,
      price: acc.price,
    }
    if (acc.url !== undefined) product.url = acc.url
    if (acc.image !== undefined) product.image_url = acc.image
    if (acc.description !== undefined) product.description = acc.description
    if (acc.maxQuantity !== undefined) product.max_quantity = acc.maxQuantity
    if (acc.weight !== undefined) product.weight_grams = acc.weight
    if (acc.options?.length) product.options = acc.options
    products.push(product)
  }

  return { products, conflicts }
}
