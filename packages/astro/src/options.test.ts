import { describe, expect, it } from 'vitest'
import { validateOptions } from './options'

describe('validateOptions', () => {
  it('acepta opciones válidas', () => {
    const got = validateOptions({
      publicKey: 'pk_test_abc123',
      apiUrl: 'https://carrito.ejemplo.cl/',
    })
    expect(got).toEqual({
      publicKey: 'pk_test_abc123',
      apiUrl: 'https://carrito.ejemplo.cl',
      sync: 'auto',
      secretKeyEnv: 'OPENCARRITO_SECRET_KEY',
    })
  })

  it('Clave mal formada: publicKey sk_algo o vacía falla nombrando publicKey', () => {
    for (const publicKey of ['sk_algo', '', 'pk_demo_x', '   ']) {
      expect(() =>
        validateOptions({ publicKey, apiUrl: 'https://carrito.ejemplo.cl' }),
      ).toThrow(/publicKey/)
    }
  })

  it('URL inválida: apiUrl no absoluta http/https falla nombrando apiUrl', () => {
    for (const apiUrl of ['carrito.ejemplo.cl', 'ftp://x', '//relative', '']) {
      expect(() => validateOptions({ publicKey: 'pk_test_abc', apiUrl })).toThrow(/apiUrl/)
    }
  })
})
