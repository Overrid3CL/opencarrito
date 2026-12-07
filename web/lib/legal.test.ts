import { describe, expect, it } from 'vitest'
import { entityRows, formatLegalDate } from '@/lib/legal'

describe('formatLegalDate', () => {
  it('formatea una fecha ISO en español sin desfase de zona horaria', () => {
    const out = formatLegalDate('2026-11-13')
    expect(out).toContain('2026')
    expect(out).toContain('13')
    expect(out.toLowerCase()).toContain('noviembre')
  })

  it('devuelve el texto original si no es una fecha válida', () => {
    expect(formatLegalDate('pronto')).toBe('pronto')
    expect(formatLegalDate('')).toBe('')
  })
})

describe('entityRows', () => {
  it('omite los datos vacíos', () => {
    expect(
      entityRows({ legalName: 'Ejemplo SpA', address: '', email: 'legal@ejemplo.cl' }),
    ).toEqual([
      ['Razón social', 'Ejemplo SpA'],
      ['Contacto', 'legal@ejemplo.cl'],
    ])
  })

  it('sin datos no hay filas', () => {
    expect(entityRows({ legalName: '', address: '', email: '' })).toEqual([])
  })
})
