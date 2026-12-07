import { describe, expect, it } from 'vitest'
import {
  buildQuickLinks,
  EMPTY_RESULTS,
  filterByTerm,
  GLOBAL_SEARCH_MAX_LEN,
  hasHits,
  isInternalHref,
  isSearchable,
  normalizeTerm,
  parseResults,
  toQuery,
} from '@/lib/global-search'
import type { NavProps } from '@/types'

const nav = (over: Partial<NavProps> = {}): NavProps => ({
  currentPath: '/',
  multitenant: true,
  ...over,
})

describe('parseResults', () => {
  it('lee los grupos del servidor', () => {
    const got = parseResults({
      query: 'ana',
      groups: [
        {
          key: 'clients',
          label: 'Clientes',
          hits: [{ id: '1', title: 'Ana', subtitle: '76-5', href: '/clients/1' }],
        },
      ],
      failed: ['otra'],
    })
    expect(got.query).toBe('ana')
    expect(got.failed).toEqual(['otra'])
    expect(got.groups).toHaveLength(1)
    expect(got.groups[0].hits[0]).toMatchObject({ id: '1', title: 'Ana', href: '/clients/1' })
    expect(hasHits(got)).toBe(true)
  })

  it('tolera null, basura y campos que faltan', () => {
    expect(parseResults(null)).toEqual(EMPTY_RESULTS)
    expect(parseResults('x')).toEqual(EMPTY_RESULTS)
    expect(parseResults({ groups: 'no', failed: 3 })).toEqual(EMPTY_RESULTS)
    expect(hasHits(parseResults({ groups: [null, { key: 'a' }, { key: 'a', label: 'A' }] }))).toBe(
      false,
    )
  })

  it('descarta filas sin id, título o con destino externo', () => {
    const got = parseResults({
      groups: [
        {
          key: 'c',
          label: 'C',
          hits: [
            { id: '1', title: 'ok', href: '/ok' },
            { id: '2', title: '', href: '/x' },
            { title: 'sin id', href: '/x' },
            { id: '3', title: 'externo', href: 'https://evil.test' },
            { id: '4', title: 'relativo al protocolo', href: '//evil.test' },
            'texto',
          ],
        },
      ],
    })
    expect(got.groups[0].hits.map((h) => h.id)).toEqual(['1'])
  })

  it('omite un grupo cuyas filas son todas inválidas', () => {
    const got = parseResults({
      groups: [{ key: 'c', label: 'C', hits: [{ id: '1', title: 'x', href: 'javascript:1' }] }],
    })
    expect(got.groups).toEqual([])
  })
})

describe('isInternalHref', () => {
  it('solo acepta rutas internas', () => {
    expect(isInternalHref('/clients/1')).toBe(true)
    expect(isInternalHref('//x.test')).toBe(false)
    expect(isInternalHref('https://x.test')).toBe(false)
    expect(isInternalHref('javascript:alert(1)')).toBe(false)
    expect(isInternalHref(undefined)).toBe(false)
  })
})

describe('isSearchable / toQuery', () => {
  it('exige el mínimo de caracteres sin contar espacios de los bordes', () => {
    expect(isSearchable('a')).toBe(false)
    expect(isSearchable('  a ')).toBe(false)
    expect(isSearchable('ab')).toBe(true)
  })

  it('recorta y topa el largo por caracteres, no por unidades UTF-16', () => {
    expect(toQuery('  hola  ')).toBe('hola')
    const long = '😀'.repeat(GLOBAL_SEARCH_MAX_LEN + 20)
    expect(Array.from(toQuery(long))).toHaveLength(GLOBAL_SEARCH_MAX_LEN)
  })
})

describe('filterByTerm', () => {
  const items = [{ t: 'Configuración' }, { t: 'Clientes' }, { t: 'Inicio' }]
  it('ignora acentos y mayúsculas', () => {
    expect(filterByTerm(items, 'CONFIGURACION', (i) => i.t)).toEqual([{ t: 'Configuración' }])
    expect(normalizeTerm('  Ñandú ')).toBe('nandu')
  })
  it('sin término devuelve todo', () => {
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

  it('un miembro ve Inicio y Clientes pero no Configuración', () => {
    const links = buildQuickLinks(nav({ permissions: ['client.create'] }), true)
    expect(links.map((l) => l.url)).toEqual(['/', '/clients'])
  })

  it('quien tiene settings.manage ve además Configuración', () => {
    expect(
      buildQuickLinks(nav({ permissions: ['settings.manage'] }), true).map((l) => l.url),
    ).toContain('/settings')
  })

  it('un rol personalizado sin settings.manage no ve Configuración aunque sea admin de base', () => {
    const links = buildQuickLinks(nav({ viewerRole: 'admin', permissions: ['client.edit'] }), true)
    expect(links.map((l) => l.url)).not.toContain('/settings')
  })

  it('respeta el vocabulario del rubro para clientes', () => {
    const links = buildQuickLinks(nav({ terms: { clientPlural: 'Pacientes' } }), true)
    expect(links.find((l) => l.url === '/clients')?.title).toBe('Pacientes')
  })

  it('sin términos del servidor usa el texto por defecto', () => {
    const links = buildQuickLinks(nav(), true)
    expect(links.find((l) => l.url === '/clients')?.title).toBe('Clientes')
  })
})
