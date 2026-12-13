import { formatCLP } from '@/lib/clp'

/** Una tarifa de zona tal como la entrega `GET /settings/shipping` (internal/feature/shipping/dto.go). */
export type ShippingRateDTO = { maxWeightGrams: number | null; price: number }

/** Resumen de las áreas de una región dentro de una zona. */
export type ShippingAreaSummaryDTO = {
  region: string
  regionName: string
  whole: boolean
  comunaCount: number
}

export type ShippingZoneListDTO = {
  id: string
  name: string
  areas: ShippingAreaSummaryDTO[]
  rates: ShippingRateDTO[]
}

export type ShippingZoneFormDTO = {
  id: string
  name: string
  regions: string[]
  comunas: string[]
  rates: ShippingRateDTO[]
}

export type RegionOption = { code: string; name: string }
export type ComunaOption = { code: string; name: string; region: string }

export type ShippingMode = 'flat' | 'zones'

/** 500 → "500 g"; 1000 → "1 kg"; 1250 → "1,25 kg". Igual que el correo al comerciante. */
export function formatWeight(grams: number): string {
  if (grams < 1000) return `${grams} g`
  const kg = (grams / 1000).toFixed(3).replace(/0+$/, '').replace(/\.$/, '')
  return `${kg.replace('.', ',')} kg`
}

/** «Metropolitana de Santiago (toda la región)» o «3 comunas de Valparaíso». */
export function areaSummary(area: ShippingAreaSummaryDTO): string {
  if (area.whole) return `${area.regionName} (toda la región)`
  const noun = area.comunaCount === 1 ? 'comuna' : 'comunas'
  return `${area.comunaCount} ${noun} de ${area.regionName}`
}

/** «hasta 1 kg $2.990 · hasta 5 kg $4.990 · sin límite $9.990». */
export function rateSummary(rates: ShippingRateDTO[]): string {
  return rates
    .map((rate) =>
      rate.maxWeightGrams === null
        ? `sin límite ${formatCLP(rate.price)}`
        : `hasta ${formatWeight(rate.maxWeightGrams)} ${formatCLP(rate.price)}`,
    )
    .join(' · ')
}

export type AreaMode = 'none' | 'whole' | 'some'

/** Cómo parte cada región en el formulario: completa, con algunas comunas o sin incluir. */
export function initialAreaModes(
  regions: RegionOption[],
  comunas: ComunaOption[],
  wholeRegions: string[],
  selectedComunas: string[],
): Record<string, AreaMode> {
  const whole = new Set(wholeRegions)
  const chosen = new Set(selectedComunas)
  const modes: Record<string, AreaMode> = {}
  for (const region of regions) {
    if (whole.has(region.code)) modes[region.code] = 'whole'
    else if (comunas.some((c) => c.region === region.code && chosen.has(c.code))) modes[region.code] = 'some'
    else modes[region.code] = 'none'
  }
  return modes
}

export type RateRow = { max: string; price: string; unlimited: boolean }

export function rateRowsFrom(rates: ShippingRateDTO[]): RateRow[] {
  if (rates.length === 0) return [{ max: '', price: '', unlimited: false }]
  return rates.map((rate) => ({
    max: rate.maxWeightGrams === null ? '' : String(rate.maxWeightGrams),
    price: String(rate.price),
    unlimited: rate.maxWeightGrams === null,
  }))
}

/** Lo que se envía al servidor: listas paralelas; un límite vacío es «sin límite de peso». */
export function zonePayload(
  name: string,
  modes: Record<string, AreaMode>,
  comunas: ComunaOption[],
  selectedComunas: string[],
  rows: RateRow[],
) {
  const chosen = new Set(selectedComunas)
  const regions = Object.entries(modes)
    .filter(([, mode]) => mode === 'whole')
    .map(([code]) => code)
  const someComunas = comunas
    .filter((c) => modes[c.region] === 'some' && chosen.has(c.code))
    .map((c) => c.code)
  return {
    name,
    region: regions,
    comuna: someComunas,
    rate_max_weight_grams: rows.map((row) => (row.unlimited ? '' : row.max.trim())),
    rate_price: rows.map((row) => row.price.trim()),
  }
}
