import { describe, expect, it } from 'vitest'
import { readSettings } from './settings'

const TEST_KEY = 'pk_test_abcdefghijklmnopqrstuvwx'

describe('readSettings', () => {
  it('Configuración válida', () => {
    const result = readSettings({
      configured: { publicKey: TEST_KEY },
      scriptSrc: null,
      pageOrigin: 'http://localhost:3000',
    })
    expect(result.ok).toBe(true)
    if (result.ok) {
      expect(result.settings.publicKey).toBe(TEST_KEY)
      expect(result.settings.testMode).toBe(true)
    }
  })

  it('Sin clave', () => {
    const result = readSettings({
      configured: undefined,
      scriptSrc: 'https://carrito.ejemplo.cl/static/widget/opencarrito.js',
      pageOrigin: 'https://tienda.ejemplo.cl',
    })
    expect(result.ok).toBe(false)
    if (!result.ok) expect(result.error.startsWith('[opencarrito]')).toBe(true)
  })

  it('rechaza una clave que no tiene la forma publicable', () => {
    const result = readSettings({
      configured: { publicKey: 'pk_test_corta' },
      scriptSrc: null,
      pageOrigin: 'http://localhost:3000',
    })
    expect(result.ok).toBe(false)
    if (!result.ok) expect(result.error.startsWith('[opencarrito]')).toBe(true)
  })

  it('apiUrl por defecto', () => {
    const result = readSettings({
      configured: { publicKey: TEST_KEY },
      scriptSrc: 'https://carrito.ejemplo.cl/static/widget/opencarrito.js',
      pageOrigin: 'https://tienda.ejemplo.cl',
    })
    expect(result.ok).toBe(true)
    if (result.ok) expect(result.settings.apiUrl).toBe('https://carrito.ejemplo.cl')
  })

  it('usa apiUrl cuando la página la define', () => {
    const result = readSettings({
      configured: { publicKey: TEST_KEY, apiUrl: 'https://api.ejemplo.cl' },
      scriptSrc: 'https://carrito.ejemplo.cl/static/widget/opencarrito.js',
      pageOrigin: 'https://tienda.ejemplo.cl',
    })
    expect(result.ok).toBe(true)
    if (result.ok) expect(result.settings.apiUrl).toBe('https://api.ejemplo.cl')
  })
})
