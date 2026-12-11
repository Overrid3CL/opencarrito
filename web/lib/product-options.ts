import { formatCLP } from '@/lib/clp'

export type CatalogOptionValue = { name: string; priceDelta: number }
export type CatalogOption = { name: string; values: CatalogOptionValue[] }
export type ChosenOption = { name: string; value: string; priceDelta: number }

/** Modificador con signo: 2000 → "+$2.000", -1000 → "−$1.000", 0 → "". */
export function formatPriceDelta(delta: number): string {
  if (delta === 0) return ''
  return `${delta > 0 ? '+' : '−'}${formatCLP(Math.abs(delta))}`
}

/** Una línea por opción para el catálogo: «Talla: S, M, XL (+$2.000)». */
export function describeOptions(options: CatalogOption[] | undefined): string[] {
  return (options ?? []).map((option) => {
    const values = option.values
      .map((value) => {
        const delta = formatPriceDelta(value.priceDelta)
        return delta ? `${value.name} (${delta})` : value.name
      })
      .join(', ')
    return `${option.name}: ${values}`
  })
}

/** Lo elegido en una línea de pedido: «Talla: XL · Estampado: Con estampado». */
export function chosenOptionsText(options: ChosenOption[] | undefined): string {
  return (options ?? []).map((option) => `${option.name}: ${option.value}`).join(' · ')
}
