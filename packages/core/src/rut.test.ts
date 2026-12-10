import { describe, expect, it } from 'vitest'
import { normalizeRut } from './rut'

describe('normalizeRut', () => {
  it('RUT válidos', () => {
    for (const value of ['12345678-5', '11111111-1', '76086428-5', '10000013-K', '10000004-0', '1-9']) {
      expect(normalizeRut(value)).toBe(value)
    }
  })

  it('Dígito verificador incorrecto', () => {
    for (const value of ['12345678-9', '11111111-2', '10000013-0']) {
      expect(normalizeRut(value)).toBeNull()
    }
  })

  it('Formatos de entrada equivalentes', () => {
    for (const value of ['12.345.678-5', '123456785', ' 12345678-5 ', '12 345 678-5']) {
      expect(normalizeRut(value)).toBe('12345678-5')
    }
  })

  it('Dígito verificador en minúscula', () => {
    expect(normalizeRut('10.000.013-k')).toBe('10000013-K')
  })

  it('Ceros a la izquierda', () => {
    expect(normalizeRut('012345678-5')).toBe('12345678-5')
  })

  it('Entradas rechazadas', () => {
    for (const value of ['', 'abc', '1234K678-5', '123456789-2', '0-0', 'K']) {
      expect(normalizeRut(value)).toBeNull()
    }
  })
})
