import { afterEach, describe, expect, it, vi } from 'vitest'
import { createClient } from './http'

describe('createClient', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
    vi.useRealTimers()
  })

  it('envía cabeceras X-Opencarrito-Key y Content-Type', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      status: 200,
      text: async () =>
        JSON.stringify({
          store: { name: 'Tienda' },
          livemode: false,
          currency: 'CLP',
          shipping: {
            delivery: { enabled: true, mode: 'flat', cost: 0 },
            pickup: { enabled: false, instructions: '' },
          },
          gateways: [],
        }),
    })
    vi.stubGlobal('fetch', fetchMock)
    const client = createClient('https://api.example.com/', 'pk_test_abcdefghijklmnopqrstuvwx')
    const result = await client.getConfig()
    expect(result.ok).toBe(true)
    expect(fetchMock).toHaveBeenCalledWith(
      'https://api.example.com/api/public/v1/config',
      expect.objectContaining({
        mode: 'cors',
        credentials: 'omit',
        headers: expect.objectContaining({
          'X-Opencarrito-Key': 'pk_test_abcdefghijklmnopqrstuvwx',
        }),
      }),
    )
  })

  it('getComunas pide /comunas con la clave y rechaza lo que no es la lista', async () => {
    const list = { regions: [{ code: 'AP', comunas: [{ code: '15101', name: 'Arica' }] }] }
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce({ ok: true, status: 200, text: async () => JSON.stringify(list) })
      .mockResolvedValueOnce({ ok: true, status: 200, text: async () => JSON.stringify({ store: {} }) })
    vi.stubGlobal('fetch', fetchMock)
    const client = createClient('https://api.example.com', 'pk_test_abcdefghijklmnopqrstuvwx')
    const good = await client.getComunas()
    expect(good.ok && good.data).toEqual(list)
    expect(fetchMock).toHaveBeenCalledWith(
      'https://api.example.com/api/public/v1/comunas',
      expect.objectContaining({
        headers: expect.objectContaining({ 'X-Opencarrito-Key': 'pk_test_abcdefghijklmnopqrstuvwx' }),
      }),
    )
    expect((await client.getComunas()).ok).toBe(false)
  })

  it('incluye Content-Type con cuerpo', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      status: 201,
      text: async () =>
        JSON.stringify({
          token: 'a'.repeat(43),
          number: 1,
          status: 'pending_payment',
          livemode: false,
          currency: 'CLP',
          subtotal: 1000,
          discount_total: 0, shipping_total: 0,
          total: 1000,
          tax_included: 0,
          items: [],
          shipping_method: 'pickup',
          created_at: '2026-01-01T00:00:00Z',
          expires_at: '2026-01-01T01:00:00Z',
        }),
    })
    vi.stubGlobal('fetch', fetchMock)
    const client = createClient('https://api.example.com', 'pk_test_abcdefghijklmnopqrstuvwx')
    await client.createOrder({
      items: [{ id: 'a', quantity: 1 }],
      customer: { email: 'a@b.c', name: 'Ana' },
      shipping: { method: 'pickup' },
      expected_total: 1000,
    })
    expect(fetchMock.mock.calls[0]?.[1]?.headers['Content-Type']).toBe('application/json')
  })

  it('convierte cuerpo de error inesperado en code unknown', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue({
        ok: false,
        status: 500,
        text: async () => 'boom',
      }),
    )
    const client = createClient('https://api.example.com', 'pk_test_abcdefghijklmnopqrstuvwx')
    const result = await client.getConfig()
    expect(result.ok).toBe(false)
    if (!result.ok) {
      expect(result.error).toEqual({
        kind: 'api',
        status: 500,
        code: 'unknown',
        message: '',
        body: { code: 'unknown' },
      })
    }
  })

  it('tiempo agotado', async () => {
    vi.useFakeTimers()
    vi.stubGlobal(
      'fetch',
      vi.fn((_url: string, init?: RequestInit) => {
        return new Promise((_resolve, reject) => {
          init?.signal?.addEventListener('abort', () => {
            reject(new DOMException('Aborted', 'AbortError'))
          })
        })
      }),
    )
    const client = createClient('https://api.example.com', 'pk_test_abcdefghijklmnopqrstuvwx')
    const pending = client.getConfig()
    await vi.advanceTimersByTimeAsync(20_000)
    const result = await pending
    expect(result).toEqual({ ok: false, error: { kind: 'timeout' } })
  })

  it('fallo de red', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockRejectedValue(new TypeError('Failed to fetch')),
    )
    const client = createClient('https://api.example.com', 'pk_test_abcdefghijklmnopqrstuvwx')
    const result = await client.getConfig()
    expect(result).toEqual({ ok: false, error: { kind: 'network' } })
  })

  it('parsea error del contrato', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue({
        ok: false,
        status: 403,
        text: async () =>
          JSON.stringify({
            error: { code: 'origin_not_allowed', message: 'Origen no permitido' },
          }),
      }),
    )
    const client = createClient('https://api.example.com', 'pk_test_abcdefghijklmnopqrstuvwx')
    const result = await client.getConfig()
    expect(result.ok).toBe(false)
    if (!result.ok && result.error.kind === 'api') {
      expect(result.error.code).toBe('origin_not_allowed')
      expect(result.error.message).toBe('Origen no permitido')
    }
  })
})
