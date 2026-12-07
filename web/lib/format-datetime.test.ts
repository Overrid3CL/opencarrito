import { describe, expect, it } from 'vitest'
import { formatQuotationDate, formatQuotationDateTime, formatQuotationTime } from '@/lib/format-datetime'

describe('formatQuotationDate', () => {
  it('returns "—" for empty string', () => {
    expect(formatQuotationDate('')).toBe('—')
  })

  it('converts ISO date-only string to dd-mm-yyyy', () => {
    expect(formatQuotationDate('2025-03-15')).toBe('15-03-2025')
  })

  it('converts datetime string to date only', () => {
    const result = formatQuotationDate('2025-03-15T10:30:00Z')
    expect(result).toMatch(/15-03-2025/)
  })

  it('returns raw value for unparseable input', () => {
    expect(formatQuotationDate('not-a-date')).toBe('not-a-date')
  })

  it('zero-pads day and month', () => {
    expect(formatQuotationDate('2025-01-05')).toBe('05-01-2025')
  })

  // LIB-03: el instante debe interpretarse en la zona del tenant (America/Santiago),
  // no en la del navegador, para no desplazar el día. 02:00Z = 23:00 del día anterior
  // en Chile (UTC-3), por lo que la fecha mostrada es el 14, no el 15.
  it('uses tenant timezone for datetime, avoiding day shift', () => {
    expect(formatQuotationDate('2025-03-15T02:00:00Z')).toBe('14-03-2025')
  })

  it('keeps the same day when the instant stays within Chile that day', () => {
    expect(formatQuotationDate('2025-03-15T10:30:00Z')).toBe('15-03-2025')
  })
})

describe('formatQuotationDateTime', () => {
  it('returns "—" for empty string', () => {
    expect(formatQuotationDateTime('')).toBe('—')
  })

  it('returns raw value for unparseable input', () => {
    expect(formatQuotationDateTime('garbage')).toBe('garbage')
  })

  it('formats datetime string to dd-mm-yyyy hh:mm', () => {
    const result = formatQuotationDateTime('2025-12-31T23:59:00')
    expect(result).toMatch(/31-12-2025 \d{2}:\d{2}/)
  })
})

describe('formatQuotationTime', () => {
  it('returns "—" for empty string', () => {
    expect(formatQuotationTime('')).toBe('—')
  })

  it('returns "—" for unparseable input', () => {
    expect(formatQuotationTime('garbage')).toBe('—')
  })

  // HOME-01: hora derivada del instante en la zona del tenant, sin partir strings.
  it('formats time in tenant timezone (America/Santiago)', () => {
    // 12:30Z = 09:30 en Chile (UTC-3).
    expect(formatQuotationTime('2025-03-15T12:30:00Z')).toBe('09:30')
  })
})
