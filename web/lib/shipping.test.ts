import { describe, expect, it } from 'vitest'
import {
  areaSummary,
  formatWeight,
  initialAreaModes,
  rateRowsFrom,
  rateSummary,
  zonePayload,
  type ComunaOption,
  type RegionOption,
} from '@/lib/shipping'

const regions: RegionOption[] = [
  { code: 'VS', name: 'Valparaíso' },
  { code: 'RM', name: 'Metropolitana de Santiago' },
]
const comunas: ComunaOption[] = [
  { code: '05101', name: 'Valparaíso', region: 'VS' },
  { code: '05109', name: 'Viña del Mar', region: 'VS' },
  { code: '13101', name: 'Santiago', region: 'RM' },
]

describe('formatWeight', () => {
  it('usa gramos bajo 1 kg y kilos con coma decimal desde ahí', () => {
    expect(formatWeight(0)).toBe('0 g')
    expect(formatWeight(500)).toBe('500 g')
    expect(formatWeight(999)).toBe('999 g')
    expect(formatWeight(1000)).toBe('1 kg')
    expect(formatWeight(1250)).toBe('1,25 kg')
    expect(formatWeight(5000)).toBe('5 kg')
    expect(formatWeight(1001)).toBe('1,001 kg')
  })
})

describe('areaSummary y rateSummary', () => {
  it('resume regiones completas y comunas', () => {
    expect(areaSummary({ region: 'RM', regionName: 'Metropolitana de Santiago', whole: true, comunaCount: 0 })).toBe(
      'Metropolitana de Santiago (toda la región)',
    )
    expect(areaSummary({ region: 'VS', regionName: 'Valparaíso', whole: false, comunaCount: 3 })).toBe(
      '3 comunas de Valparaíso',
    )
    expect(areaSummary({ region: 'VS', regionName: 'Valparaíso', whole: false, comunaCount: 1 })).toBe(
      '1 comuna de Valparaíso',
    )
  })

  it('resume los tramos con el sin límite al final', () => {
    expect(
      rateSummary([
        { maxWeightGrams: 1000, price: 2990 },
        { maxWeightGrams: 5000, price: 4990 },
        { maxWeightGrams: null, price: 9990 },
      ]),
    ).toBe('hasta 1 kg $2.990 · hasta 5 kg $4.990 · sin límite $9.990')
  })
})

describe('formulario de zona', () => {
  it('cada región parte como completa, con algunas comunas o sin incluir', () => {
    expect(initialAreaModes(regions, comunas, ['RM'], [])).toEqual({ VS: 'none', RM: 'whole' })
    expect(initialAreaModes(regions, comunas, [], ['05109'])).toEqual({ VS: 'some', RM: 'none' })
  })

  it('arma las listas paralelas y descarta comunas de regiones que no están en «algunas»', () => {
    const payload = zonePayload(
      'Mixta',
      { VS: 'some', RM: 'whole' },
      comunas,
      ['05109', '13101'],
      [
        { max: ' 1000 ', price: '2990', unlimited: false },
        { max: '777', price: '9990', unlimited: true },
      ],
    )
    expect(payload).toEqual({
      name: 'Mixta',
      region: ['RM'],
      comuna: ['05109'],
      rate_max_weight_grams: ['1000', ''],
      rate_price: ['2990', '9990'],
    })
  })

  it('una zona nueva parte con una fila de tarifa vacía', () => {
    expect(rateRowsFrom([])).toEqual([{ max: '', price: '', unlimited: false }])
    expect(rateRowsFrom([{ maxWeightGrams: null, price: 10 }])).toEqual([{ max: '', price: '10', unlimited: true }])
  })
})
