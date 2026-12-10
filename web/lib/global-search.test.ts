import { describe, expect, it } from 'vitest'
import {
  EMPTY_RESULTS,
  buildQuickLinks,
  filterByTerm,
  hasHits,
  isInternalHref,
  isSearchable,
  normalizeTerm,
  parseResults,
  toQuery,
} from '@/lib/global-search'
import type { NavProps } from '@/types'

function nav(partial: Partial<NavProps> = {}): NavProps {
  return {
    permissions: [],
    terms: {},
    ...partial,
  } as NavProps
}

describe('parseResults', () => {
  it('acepta un payload válido', () => {
    const got = parseResults({
      query: 'ana',
      groups: [
        {
          key: 'orders',
          label: 'Pedidos',
          hits: [{ id: '1', title: 'Pedido 12', subtitle: 'Pagado', href: '/orders/1' }],
        },
      ],
      failed: [],
    })
    expect(got.query).toBe('ana')
    expect(got.groups).toHaveLength(1)
    expect(got.groups[0].hits[0]).toMatchObject({ id: '1', title: 'Pedido 12', href: '/orders/1' })
  })

  it('tolera basura y omite hits inválidos', () => {
    const got = parseResults({
      groups: [
        { key: 'x', label: 'X', hits: [{ id: '1', title: 'ok', href: '/ok' }, { title: 'sin id' }] },
        null,
        { key: 'y', label: 'Y', hits: 'nope' },
      ],
      failed: ['a', 2, 'b'],
    })
    expect(got.groups).toHaveLength(1)
    expect(got.groups[0].hits).toHaveLength(1)
    expect(got.failed).toEqual(['a', 'b'])
  })

  it('devuelve vacío ante null', () => {
    expect(parseResults(null)).toEqual(EMPTY_RESULTS)
  })
})

describe('isSearchable / toQuery / hasHits', () => {
  it('exige el mínimo de caracteres', () => {
    expect(isSearchable('a')).toBe(false)
    expect(isSearchable('ab')).toBe(true)
    expect(isSearchable('  ab  ')).toBe(true)
  })

  it('recorta y topa la consulta', () => {
    expect(toQuery('  hola  ')).toBe('hola')
    expect(toQuery('x'.repeat(200)).length).toBe(100)
  })

  it('hasHits', () => {
    expect(hasHits(EMPTY_RESULTS)).toBe(false)
    expect(hasHits({ query: '', groups: [{ key: 'a', label: 'A', hits: [] }], failed: [] })).toBe(
      false,
    )
    expect(
      hasHits({
        query: '',
        groups: [{ key: 'a', label: 'A', hits: [{ id: '1', title: 't', href: '/t' }] }],
        failed: [],
      }),
    ).toBe(true)
  })
})

describe('isInternalHref / normalizeTerm / filterByTerm', () => {
  it('solo acepta rutas internas', () => {
    expect(isInternalHref('/orders/1')).toBe(true)
    expect(isInternalHref('https://evil')).toBe(false)
    expect(isInternalHref('//evil')).toBe(false)
  })

  it('normaliza sin acentos', () => {
    expect(normalizeTerm('Configuración')).toBe('configuracion')
  })

  const items = [{ t: 'Pedidos' }, { t: 'Catálogo' }, { t: 'Tienda' }]
  it('filtra por término', () => {
    expect(filterByTerm(items, 'ped', (i) => i.t).map((i) => i.t)).toEqual(['Pedidos'])
  })
  it('término vacío no filtra', () => {
    expect(filterByTerm(items, '  ', (i) => i.t)).toHaveLength(3)
  })
  it('sin coincidencias devuelve vacío', () => {
    expect(filterByTerm(items, 'zzz', (i) => i.t)).toEqual([])
  })
})

describe('buildQuickLinks', () => {
  it('anónimo no tiene accesos', () => {
    expect(buildQuickLinks(nav(), false)).toEqual([])
  })

  it('un miembro con order.view ve Inicio y Pedidos pero no Configuración', () => {
    const links = buildQuickLinks(nav({ permissions: ['order.view'] }), true)
    expect(links.map((l) => l.url)).toEqual(['/', '/orders'])
  })

  it('quien tiene settings.manage ve además Configuración', () => {
    expect(
      buildQuickLinks(nav({ permissions: ['settings.manage'] }), true).map((l) => l.url),
    ).toContain('/settings')
  })

  it('un rol personalizado sin settings.manage no ve Configuración aunque sea admin de base', () => {
    const links = buildQuickLinks(nav({ viewerRole: 'admin', permissions: ['order.view'] }), true)
    expect(links.map((l) => l.url)).not.toContain('/settings')
  })

  it('incluye Catálogo y Tienda cuando hay permiso', () => {
    const links = buildQuickLinks(nav({ permissions: ['catalog.view', 'store.manage'] }), true)
    expect(links.map((l) => l.url)).toEqual(['/', '/catalog', '/settings/store'])
  })
})
