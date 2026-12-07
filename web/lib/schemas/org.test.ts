import { describe, expect, it } from 'vitest'
import { INDUSTRY_CODES, orgCreateSchema, orgSettingsSchema, taxRateSchema } from '@/lib/schemas/org'

describe('rubro (industry_code)', () => {
  const settingsBase = {
    name: 'Acme',
    legal_name: '',
    trade_name: '',
    address_line1: '',
    city: '',
    province: '',
    email: '',
    phone: '',
  }

  it('el alta toma general por defecto', () => {
    const result = orgCreateSchema.safeParse({ name: 'Acme' })
    expect(result.success).toBe(true)
    if (result.success) expect(result.data.industry_code).toBe('general')
  })

  it('acepta cada rubro registrado en el alta y en ajustes', () => {
    for (const code of INDUSTRY_CODES) {
      expect(orgCreateSchema.safeParse({ name: 'Acme', industry_code: code }).success, code).toBe(true)
      expect(orgSettingsSchema.safeParse({ ...settingsBase, industry_code: code }).success, code).toBe(true)
    }
  })

  it('rechaza un rubro no registrado', () => {
    expect(orgCreateSchema.safeParse({ name: 'Acme', industry_code: 'taller_barcos' }).success).toBe(false)
    expect(orgSettingsSchema.safeParse({ ...settingsBase, industry_code: 'default' }).success).toBe(false)
  })

  it('ajustes exige el rubro', () => {
    expect(orgSettingsSchema.safeParse(settingsBase).success).toBe(false)
  })
})

describe('taxRateSchema', () => {
  it('accepts a valid rate and coerces the percent to a number', () => {
    const result = taxRateSchema.safeParse({
      id: '',
      name: 'IVA',
      percent: '19',
      is_default: true,
    })
    expect(result.success).toBe(true)
    if (result.success) {
      expect(result.data.percent).toBe(19)
    }
  })

  it('rejects an empty name', () => {
    const result = taxRateSchema.safeParse({ id: '', name: '  ', percent: 19, is_default: false })
    expect(result.success).toBe(false)
  })

  it('rejects a percent of zero or below', () => {
    expect(taxRateSchema.safeParse({ id: '', name: 'IVA', percent: '0', is_default: false }).success).toBe(false)
  })

  it('rejects a percent above 100', () => {
    expect(taxRateSchema.safeParse({ id: '', name: 'IVA', percent: '120', is_default: false }).success).toBe(false)
  })

  it('rejects a non-numeric percent', () => {
    expect(taxRateSchema.safeParse({ id: '', name: 'IVA', percent: 'abc', is_default: false }).success).toBe(false)
  })
})
