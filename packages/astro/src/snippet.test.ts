import { describe, expect, it } from 'vitest'
import { buildSnippet } from './snippet'

describe('buildSnippet', () => {
  it('inserta publicKey y apiUrl con JSON.stringify', () => {
    const code = buildSnippet('pk_test_abc', 'https://carrito.ejemplo.cl')
    expect(code).toContain(
      'window.OpencarritoSettings = {"publicKey":"pk_test_abc","apiUrl":"https://carrito.ejemplo.cl"};',
    )
    expect(code).toContain(
      's.src = "https://carrito.ejemplo.cl/static/widget/opencarrito.js";',
    )
  })

  it('una apiUrl con comillas no rompe el script', () => {
    const tricky = 'https://carrito.ejemplo.cl/path"evil'
    const code = buildSnippet('pk_test_abc', tricky)
    expect(code).toContain(JSON.stringify({ publicKey: 'pk_test_abc', apiUrl: tricky }))
    expect(code).toContain(JSON.stringify(`${tricky}/static/widget/opencarrito.js`))
    // El valor no se concatena crudo: las comillas van escapadas.
    expect(code).not.toContain(`apiUrl: "${tricky}"`)
  })
})
