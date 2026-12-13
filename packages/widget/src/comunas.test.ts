import type { Comunas } from '@opencarrito/core'
import { describe, expect, it, vi } from 'vitest'
import { createComunasLoader } from './comunas'
import type { ApiResult } from './http'

const data: Comunas = { regions: [{ code: 'AP', comunas: [{ code: '15101', name: 'Arica' }] }] }
const okResult: ApiResult<Comunas> = { ok: true, status: 200, data }
const failure: ApiResult<Comunas> = { ok: false, error: { kind: 'network' } }

describe('Carga de comunas', () => {
  it('Una sola carga: las llamadas siguientes reutilizan la lista', async () => {
    const fetchComunas = vi.fn(async () => okResult)
    const loader = createComunasLoader(fetchComunas)
    expect(loader.loaded()).toBeNull()
    const [a, b] = await Promise.all([loader.load(), loader.load()])
    expect(a).toBe(b)
    await loader.load()
    expect(fetchComunas).toHaveBeenCalledTimes(1)
    expect(loader.loaded()).toEqual(data)
  })

  it('Un fallo no se guarda: reintentar pide de nuevo', async () => {
    const fetchComunas = vi
      .fn<() => Promise<ApiResult<Comunas>>>()
      .mockResolvedValueOnce(failure)
      .mockResolvedValueOnce(okResult)
    const loader = createComunasLoader(fetchComunas)
    expect((await loader.load()).ok).toBe(false)
    expect(loader.loaded()).toBeNull()
    expect((await loader.load()).ok).toBe(true)
    expect(fetchComunas).toHaveBeenCalledTimes(2)
    expect(loader.loaded()).toEqual(data)
  })
})
