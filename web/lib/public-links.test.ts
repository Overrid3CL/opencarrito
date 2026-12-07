import { describe, expect, it, vi } from 'vitest'
import {
  addressLines,
  createPublicLink,
  describeExpiry,
  describeUsage,
  listPublicLinks,
  PublicLinkApiError,
  publicLinkErrorMessage,
  revokePublicLink,
} from '@/lib/public-links'

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })

describe('describeExpiry', () => {
  const now = new Date('2026-01-10T12:00:00Z')
  it.each([
    ['2026-01-10T11:59:00Z', 'Vencido'],
    ['2026-01-10T12:00:00Z', 'Vencido'],
    ['2026-01-10T12:30:00Z', 'Vence en menos de 1 hora'],
    ['2026-01-10T17:00:00Z', 'Vence en 5 horas'],
    ['2026-01-11T12:00:00Z', 'Vence en 24 horas'],
    ['2026-01-11T18:00:00Z', 'Vence en 2 días'],
    ['2026-01-17T12:00:00Z', 'Vence en 7 días'],
    ['not-a-date', ''],
  ])('%s -> %s', (iso, want) => {
    expect(describeExpiry(iso, now)).toBe(want)
  })
})

describe('describeUsage', () => {
  it('pluraliza', () => {
    expect(describeUsage({ useCount: 0 })).toBe('Sin visitas')
    expect(describeUsage({ useCount: 1 })).toBe('1 visita')
    expect(describeUsage({ useCount: 4 })).toBe('4 visitas')
  })
})

describe('API', () => {
  it('lista con tipo e id codificados en la query', async () => {
    const f = vi.fn().mockResolvedValue(json({ links: [], durations: [], defaultDuration: '7d' }))
    const out = await listPublicLinks('client', 'a b', {}, f as unknown as typeof fetch)
    expect(out.defaultDuration).toBe('7d')
    expect(f.mock.calls[0][0]).toBe('/public-links/?type=client&id=a+b')
  })

  it('crea con el token CSRF y devuelve la URL', async () => {
    const f = vi.fn().mockResolvedValue(json({ link: { id: 'l1' }, url: 'https://x/p/tok' }, 201))
    const out = await createPublicLink(
      { resourceType: 'client', resourceId: 'c1', duration: '7d', csrfToken: 'csrf' },
      f as unknown as typeof fetch,
    )
    expect(out.url).toBe('https://x/p/tok')
    const [path, init] = f.mock.calls[0]
    expect(path).toBe('/public-links/')
    expect(init.method).toBe('POST')
    expect(init.headers['X-CSRF-Token']).toBe('csrf')
    // El token CSRF no viaja en el cuerpo.
    expect(JSON.parse(init.body)).toEqual({ resourceType: 'client', resourceId: 'c1', duration: '7d' })
  })

  it('revoca por id', async () => {
    const f = vi.fn().mockResolvedValue(json({ ok: true }))
    await revokePublicLink('a/b', 'csrf', f as unknown as typeof fetch)
    expect(f.mock.calls[0][0]).toBe('/public-links/a%2Fb/revoke')
  })

  it('propaga el código y el mensaje del backend', async () => {
    const f = vi.fn().mockResolvedValue(json({ error: 'too_many_links', message: 'Demasiados.' }, 409))
    const err = await createPublicLink(
      { resourceType: 'client', resourceId: 'c1', duration: '7d', csrfToken: 't' },
      f as unknown as typeof fetch,
    ).catch((e) => e)
    expect(err).toBeInstanceOf(PublicLinkApiError)
    expect(err.code).toBe('too_many_links')
    expect(err.status).toBe(409)
    expect(publicLinkErrorMessage(err)).toBe('Demasiados.')
  })

  it('una respuesta que no es JSON cae al mensaje genérico', async () => {
    const f = vi.fn().mockResolvedValue(new Response('<html>', { status: 502 }))
    const err = await listPublicLinks('client', 'c1', {}, f as unknown as typeof fetch).catch((e) => e)
    expect(err.code).toBe('http_502')
    expect(publicLinkErrorMessage(err)).toContain('No pudimos')
  })

  it('un fallo de red se reporta como network', async () => {
    const f = vi.fn().mockRejectedValue(new TypeError('failed'))
    const err = await listPublicLinks('client', 'c1', {}, f as unknown as typeof fetch).catch((e) => e)
    expect(err.code).toBe('network')
    expect(publicLinkErrorMessage(new Error('x'))).toContain('No pudimos')
  })
})

describe('addressLines', () => {
  it('une ciudad y provincia y omite lo vacío', () => {
    expect(
      addressLines({
        street1: 'Av. Providencia 123',
        street2: ' ',
        city: 'Santiago',
        province: 'Santiago',
        postalCode: '',
        country: 'CL',
      }),
    ).toEqual(['Av. Providencia 123', 'Santiago, Santiago'])
  })

  it('una dirección vacía no produce líneas', () => {
    expect(
      addressLines({ street1: '', street2: '', city: '', province: '', postalCode: '', country: '' }),
    ).toEqual([])
  })
})
