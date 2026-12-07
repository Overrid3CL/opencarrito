import { describe, expect, it } from 'vitest'
import {
  adminOrgRoleLabel,
  adminPlatformActionLabel,
  adminUserLabel,
  buildAdminListParams,
  impersonationRemaining,
  impersonationRemainingLabel,
} from '@/lib/admin'

describe('labels', () => {
  it('rol de organización', () => {
    expect(adminOrgRoleLabel('owner')).toBe('Propietario')
    expect(adminOrgRoleLabel('otro')).toBe('otro')
  })
  it('adminUserLabel prefiere el nombre', () => {
    expect(adminUserLabel({ displayName: ' Ana ', email: 'a@x.cl' })).toBe('Ana')
    expect(adminUserLabel({ displayName: '  ', email: 'a@x.cl' })).toBe('a@x.cl')
    expect(adminUserLabel({ email: 'a@x.cl' })).toBe('a@x.cl')
  })
})

describe('buildAdminListParams', () => {
  it('omite valores por defecto', () => {
    expect(buildAdminListParams({ query: '  ', page: 1, pageSize: 10 })).toEqual({})
  })
  it('incluye búsqueda, estado y paginación', () => {
    expect(buildAdminListParams({ query: ' acme ', status: 'active', page: 3, pageSize: 25 })).toEqual({
      q: 'acme',
      status: 'active',
      page: 3,
      page_size: 25,
    })
  })
  it('agrega el orden solo cuando no es el por defecto', () => {
    expect(buildAdminListParams({ sort: { by: '', dir: '' } })).toEqual({})
    expect(buildAdminListParams({ sort: { by: 'members', dir: 'asc' } })).toEqual({
      sort: 'members',
      dir: 'asc',
    })
  })
})

describe('impersonationRemaining', () => {
  const now = new Date('2026-01-01T10:00:00Z')
  it('redondea los minutos hacia arriba', () => {
    expect(impersonationRemaining('2026-01-01T10:30:01Z', now)).toEqual({ expired: false, minutes: 31 })
  })
  it('expirada cuando el fin ya pasó o es inválido', () => {
    expect(impersonationRemaining('2026-01-01T10:00:00Z', now).expired).toBe(true)
    expect(impersonationRemaining('2025-12-31T00:00:00Z', now).expired).toBe(true)
    expect(impersonationRemaining('nope', now)).toEqual({ expired: true, minutes: 0 })
  })
  it('etiqueta legible', () => {
    expect(impersonationRemainingLabel('2026-01-01T10:42:00Z', now)).toBe('Termina en 42 min')
    expect(impersonationRemainingLabel('2026-01-01T10:00:30Z', now)).toBe('Termina en menos de 1 minuto')
    expect(impersonationRemainingLabel('2026-01-01T09:00:00Z', now)).toBe('La sesión de soporte expiró')
  })
})

describe('acciones de operador', () => {
  it('etiqueta las acciones de plataforma y deja pasar las desconocidas', () => {
    expect(adminPlatformActionLabel('platform.outbound_message_retried')).toBe('Reintentó un mensaje saliente')
    expect(adminPlatformActionLabel('x.y')).toBe('x.y')
  })
})
