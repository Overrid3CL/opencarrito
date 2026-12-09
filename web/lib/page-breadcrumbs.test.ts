import { describe, expect, it } from 'vitest'
import { resolvePageBreadcrumbs, type BreadcrumbContext } from '@/lib/page-breadcrumbs'
import type { NavProps } from '@/types'

const nav: NavProps = {
  currentPath: '/',
  multitenant: false,
}

const TEST_UUID = '00000000-0000-1000-8000-000000000000'

function crumbs(path: string, ctx?: BreadcrumbContext, customNav?: NavProps, search?: URLSearchParams) {
  return resolvePageBreadcrumbs(path, customNav ?? nav, ctx, search)
}

function labels(path: string, ctx?: BreadcrumbContext, customNav?: NavProps) {
  return crumbs(path, ctx, customNav).map((c) => c.label)
}

describe('resolvePageBreadcrumbs — raíz', () => {
  it('returns Inicio for /', () => {
    expect(labels('/')).toEqual(['Inicio'])
  })

  it('trailing slash is normalized', () => {
    expect(labels('/clients/')).toEqual(labels('/clients'))
  })

  it('returns empty for unknown area', () => {
    expect(crumbs('/unknown-area')).toEqual([])
  })
})

describe('resolvePageBreadcrumbs — /clients', () => {
  it('index: Operación + Clientes (sin link)', () => {
    const result = crumbs('/clients')
    expect(result[0].label).toBe('Operación')
    expect(result[1].label).toBe('Clientes')
    expect(result[1].href).toBeUndefined()
  })

  it('create: termina en Nuevo', () => {
    expect(labels('/clients/create')).toContain('Nuevo')
  })

  it('create: terminalLabel override', () => {
    const result = crumbs('/clients/create', { terminalLabel: 'Cliente rápido' })
    expect(result[result.length - 1].label).toBe('Cliente rápido')
  })

  it('show: nombre del cliente desde ctx', () => {
    const ctx: BreadcrumbContext = { client: { id: TEST_UUID, name: 'Empresa ABC' } }
    expect(labels(`/clients/${TEST_UUID}`, ctx)).toContain('Empresa ABC')
  })

  it('show: fallback "Cliente" cuando no hay ctx', () => {
    expect(labels(`/clients/${TEST_UUID}`)).toContain('Cliente')
  })

  it('edit: incluye Editar al final', () => {
    expect(labels(`/clients/${TEST_UUID}/edit`)).toContain('Editar')
  })

  it('usa el vocabulario del rubro en la raíz y en el fallback del detalle', () => {
    const salud: NavProps = { ...nav, terms: { clientPlural: 'Pacientes', client: 'Paciente' } }
    expect(labels('/clients', undefined, salud)).toEqual(['Operación', 'Pacientes'])
    expect(labels(`/clients/${TEST_UUID}`, undefined, salud)).toEqual(['Operación', 'Pacientes', 'Paciente'])
  })
})

describe('resolvePageBreadcrumbs — /orders', () => {
  it('Pedidos en la raíz del listado', () => {
    const result = crumbs('/orders')
    expect(result.map((c) => c.label)).toEqual(['Operación', 'Pedidos'])
    expect(result[1].href).toBeUndefined()
  })

  it('Pedidos → Pedido 12', () => {
    const result = crumbs(`/orders/${TEST_UUID}`, { orderNumber: 12 })
    expect(result.map((c) => c.label)).toEqual(['Operación', 'Pedidos', 'Pedido 12'])
    expect(result[1].href).toBe('/orders')
    expect(result[2].href).toBeUndefined()
  })
})

describe('resolvePageBreadcrumbs — /settings', () => {
  it('raíz: Configuración sin "Inicio"', () => {
    expect(labels('/settings')).toEqual(['Configuración'])
  })

  it('general: Configuración + General (sin "Inicio")', () => {
    expect(labels('/settings/general')).toEqual(['Configuración', 'General'])
  })

  it('taxes: anidado bajo General', () => {
    expect(labels('/settings/taxes')).toEqual(['Configuración', 'General', 'Impuestos'])
  })

  it('members: anidado bajo Equipo', () => {
    expect(labels('/settings/members')).toEqual(['Configuración', 'Equipo', 'Miembros'])
  })

  it('roles: anidado bajo Equipo', () => {
    expect(labels('/settings/roles')).toEqual(['Configuración', 'Equipo', 'Roles'])
  })

  it('detalle de un rol: Roles enlaza a la lista', () => {
    expect(labels('/settings/roles/abc-123')).toEqual([
      'Configuración',
      'Equipo',
      'Roles',
      'Detalle del rol',
    ])
  })

})

describe('resolvePageBreadcrumbs — /account', () => {
  it('index sin tab: Inicio + Mi cuenta (sin link)', () => {
    const result = crumbs('/account')
    expect(result[0].label).toBe('Inicio')
    expect(result[1].label).toBe('Mi cuenta')
    expect(result[1].href).toBeUndefined()
  })

  it('tab=profile: Inicio + Mi cuenta (link) + Perfil', () => {
    const sp = new URLSearchParams('tab=profile')
    const result = crumbs('/account', undefined, undefined, sp)
    expect(result[result.length - 1].label).toBe('Perfil')
  })

  it('tab=security: Inicio + Mi cuenta + Seguridad', () => {
    const sp = new URLSearchParams('tab=security')
    const result = crumbs('/account', undefined, undefined, sp)
    expect(result.map((c) => c.label)).toContain('Seguridad')
  })

  it('2fa/setup: incluye Autenticación en dos pasos', () => {
    expect(labels('/account/2fa/setup')).toContain('Autenticación en dos pasos')
  })

  it('2fa/enable: incluye Códigos de respaldo', () => {
    expect(labels('/account/2fa/enable')).toContain('Códigos de respaldo')
  })
})
