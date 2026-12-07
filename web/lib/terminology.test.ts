import { describe, expect, it } from 'vitest'
import { DEFAULT_TERMS, lowerTerm, term, type TermKey } from '@/lib/terminology'

describe('term', () => {
  it('usa el texto del servidor cuando existe', () => {
    expect(term({ clientPlural: 'Pacientes' }, 'clientPlural')).toBe('Pacientes')
  })

  it('cae al texto por defecto sin términos', () => {
    expect(term(undefined, 'clientPlural')).toBe('Clientes')
    expect(term(null, 'client')).toBe('Cliente')
    expect(term({}, 'client')).toBe('Cliente')
  })

  it('cae al texto por defecto si la clave viene vacía', () => {
    expect(term({ client: '' }, 'client')).toBe('Cliente')
  })

  it('resuelve cada clave de forma independiente', () => {
    const terms = { client: 'Paciente' }
    expect(term(terms, 'client')).toBe('Paciente')
    expect(term(terms, 'clientPlural')).toBe('Clientes')
  })

  it('los valores por defecto son exactamente los textos del rubro general', () => {
    // Los E2E (web/e2e) buscan estos textos: no deben cambiar sin querer.
    expect(DEFAULT_TERMS.client).toBe('Cliente')
    expect(DEFAULT_TERMS.clientPlural).toBe('Clientes')
    expect(DEFAULT_TERMS['action.create_client']).toBe('Nuevo cliente')
  })

  it('toda clave por defecto tiene un texto no vacío', () => {
    for (const key of Object.keys(DEFAULT_TERMS) as TermKey[]) {
      expect(DEFAULT_TERMS[key], key).not.toBe('')
    }
  })
})

describe('lowerTerm', () => {
  it('devuelve el término en minúsculas para usarlo en una frase', () => {
    expect(lowerTerm({ client: 'Paciente' }, 'client')).toBe('paciente')
    expect(lowerTerm(undefined, 'clientPlural')).toBe('clientes')
  })

  it('respeta las tildes del español', () => {
    expect(lowerTerm({ clientLocation: 'DIRECCIÓN' }, 'clientLocation')).toBe('dirección')
  })
})
