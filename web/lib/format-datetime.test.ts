import { afterEach, beforeEach, describe, expect, it } from 'vitest'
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

  it('muestra la hora de Chile en verano (UTC-3) y en invierno (UTC-4)', () => {
    // Medianoche de Chile: debe salir 00:00, no 24:00.
    expect(formatQuotationDateTime('2026-12-01T03:00:00Z')).toBe('01-12-2026 00:00')
    expect(formatQuotationDateTime('2026-07-01T16:30:00Z')).toBe('01-07-2026 12:30')
  })

  it('el día y la hora salen del mismo instante cuando en Chile aún es el día anterior', () => {
    expect(formatQuotationDateTime('2025-03-15T02:00:00Z')).toBe('14-03-2025 23:00')
  })

  it('acepta instantes con cualquier desplazamiento', () => {
    expect(formatQuotationDateTime('2026-12-11T10:30:00-03:00')).toBe('11-12-2026 10:30')
    expect(formatQuotationDateTime('2026-12-11T22:30:00+09:00')).toBe('11-12-2026 10:30')
  })

  it('una fecha sin hora se muestra como día calendario, sin inventar hora', () => {
    expect(formatQuotationDateTime('2025-03-15')).toBe('15-03-2025')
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

// El panel muestra los datos de la tienda en la hora de Chile, esté donde esté el
// navegador. Cada caso se repite con el proceso en tres zonas: si alguna función
// volviera a leer la zona local (getHours, toLocaleString sin timeZone), falla.
const PROCESS_ZONES = [
  { zone: 'UTC', localHour: 3 },
  { zone: 'America/Santiago', localHour: 0 },
  { zone: 'Asia/Tokyo', localHour: 12 },
]

describe.each(PROCESS_ZONES)('con el proceso en $zone', ({ zone, localHour }) => {
  let original: string | undefined

  beforeEach(() => {
    original = process.env.TZ
    process.env.TZ = zone
  })

  afterEach(() => {
    if (original === undefined) delete process.env.TZ
    else process.env.TZ = original
  })

  it('el cambio de zona del proceso tiene efecto (si no, estos tests no prueban nada)', () => {
    expect(new Date('2026-12-01T03:00:00Z').getHours()).toBe(localHour)
  })

  it('formatQuotationDateTime da la fecha y la hora de Chile', () => {
    expect(formatQuotationDateTime('2026-12-01T03:00:00Z')).toBe('01-12-2026 00:00')
    expect(formatQuotationDateTime('2026-07-01T16:30:00Z')).toBe('01-07-2026 12:30')
    expect(formatQuotationDateTime('2025-03-15T02:00:00Z')).toBe('14-03-2025 23:00')
    expect(formatQuotationDateTime('2026-12-11T22:30:00+09:00')).toBe('11-12-2026 10:30')
    expect(formatQuotationDateTime('2025-03-15')).toBe('15-03-2025')
  })

  it('formatQuotationDate da el día de Chile', () => {
    expect(formatQuotationDate('2025-03-15T02:00:00Z')).toBe('14-03-2025')
    expect(formatQuotationDate('2026-07-01T03:59:00Z')).toBe('30-06-2026')
    expect(formatQuotationDate('2025-03-15')).toBe('15-03-2025')
  })

  it('formatQuotationTime da la hora de Chile', () => {
    expect(formatQuotationTime('2026-12-01T03:00:00Z')).toBe('00:00')
    expect(formatQuotationTime('2026-07-01T16:30:00Z')).toBe('12:30')
  })
})
