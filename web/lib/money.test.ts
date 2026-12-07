import { describe, expect, it } from 'vitest'
import {
  decimalPlaces,
  formatMoney,
  integerMoneySchema,
  isWholeMoney,
  moneyInputStep,
  roundMoney,
} from '@/lib/money'

describe('decimalPlaces', () => {
  it('returns 2 for the default currency and 0 for CLP', () => {
    expect(decimalPlaces()).toBe(2)
    expect(decimalPlaces('CLP')).toBe(0)
    expect(decimalPlaces('clp')).toBe(0)
  })

  it('returns 0 for JPY', () => {
    expect(decimalPlaces('JPY')).toBe(0)
  })

  it('returns 2 for USD', () => {
    expect(decimalPlaces('USD')).toBe(2)
  })

  it('returns 2 for EUR', () => {
    expect(decimalPlaces('EUR')).toBe(2)
  })
})

describe('roundMoney', () => {
  it('rounds to 0 decimals for CLP', () => {
    expect(roundMoney(1234.5, 'CLP')).toBe(1235)
    expect(roundMoney(1234.4, 'CLP')).toBe(1234)
  })

  it('rounds to 2 decimals for USD', () => {
    expect(roundMoney(1.004, 'USD')).toBe(1.0)
    expect(roundMoney(1.995, 'USD')).toBe(2.0)
    expect(roundMoney(1.994, 'USD')).toBe(1.99)
  })

  it('uses USD as default', () => {
    expect(roundMoney(999.994)).toBe(999.99)
  })

  it('handles negative amounts', () => {
    expect(roundMoney(-100.6, 'CLP')).toBe(-101)
  })
})

describe('formatMoney', () => {
  it('formats CLP without decimals', () => {
    const result = formatMoney(1000, 'CLP')
    expect(result).toContain('1.000')
    expect(result).not.toMatch(/,\d\d/)
  })

  it('formats USD with two decimals', () => {
    const result = formatMoney(1234.5, 'USD')
    expect(result).toContain('1.234,50')
  })

  it('uses USD as default currency', () => {
    const result = formatMoney(500)
    expect(result).toContain('500,00')
  })
})

describe('moneyInputStep', () => {
  it('returns "1" for CLP and "0.01" by default', () => {
    expect(moneyInputStep('CLP')).toBe('1')
    expect(moneyInputStep()).toBe('0.01')
  })

  it('returns "0.01" for USD', () => {
    expect(moneyInputStep('USD')).toBe('0.01')
  })
})

describe('isWholeMoney', () => {
  it('returns true for whole CLP amounts', () => {
    expect(isWholeMoney(1000, 'CLP')).toBe(true)
    expect(isWholeMoney(0, 'CLP')).toBe(true)
  })

  it('returns false for fractional CLP amounts', () => {
    expect(isWholeMoney(1000.5, 'CLP')).toBe(false)
    expect(isWholeMoney(999.99, 'CLP')).toBe(false)
  })

  it('returns true for USD amounts with up to 2 decimals', () => {
    expect(isWholeMoney(10.99, 'USD')).toBe(true)
    expect(isWholeMoney(10.0, 'USD')).toBe(true)
  })

  it('returns false for USD amounts with more than 2 decimals', () => {
    expect(isWholeMoney(10.999, 'USD')).toBe(false)
  })
})

describe('integerMoneySchema', () => {
  it('passes for whole CLP amount', () => {
    expect(integerMoneySchema('CLP').safeParse(1000).success).toBe(true)
  })

  it('fails for fractional CLP amount', () => {
    const result = integerMoneySchema('CLP').safeParse(1000.5)
    expect(result.success).toBe(false)
  })

  it('coerces string numbers', () => {
    expect(integerMoneySchema('CLP').safeParse('1000').success).toBe(true)
  })
})
