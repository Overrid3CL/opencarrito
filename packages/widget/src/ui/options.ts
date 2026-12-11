import { formatCLP, type ItemOption, type Line, type OptionValue } from '@opencarrito/core'

/** «XL (+$2.000)»; sin modificador, solo el nombre. */
export function valueLabel(value: OptionValue): string {
  const delta = value.price_delta
  return delta === 0 ? value.name : `${value.name} (${delta > 0 ? '+' : '−'}${formatCLP(Math.abs(delta))})`
}

/** «Talla: XL · Estampado: Con estampado», en el orden de las opciones. */
export function chosenText(options: ItemOption[] | undefined, selected: Record<string, string>): string {
  return (options ?? [])
    .filter((option) => typeof selected[option.name] === 'string')
    .map((option) => `${option.name}: ${selected[option.name]}`)
    .join(' · ')
}

export function lineText(line: Line): string {
  return chosenText(line.options, line.selected)
}
