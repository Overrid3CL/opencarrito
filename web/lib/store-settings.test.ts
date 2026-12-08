import { describe, expect, it } from 'vitest'
import { installSnippet } from '@/lib/store-settings'

describe('installSnippet', () => {
  it('arma el fragmento de instalación con la clave y las dos URLs', () => {
    const html = installSnippet('pk_test_abc', 'https://ejemplo.cl')
    expect(html).toContain('window.OpencarritoSettings')
    expect(html).toContain('publicKey: "pk_test_abc"')
    expect(html).toContain('apiUrl: "https://ejemplo.cl"')
    expect(html).toContain('src="https://ejemplo.cl/static/widget/opencarrito.js"')
    expect(html).toContain('async')
  })

  it('no duplica la barra al unir la URL del widget', () => {
    const html = installSnippet('pk_live_abc', 'https://ejemplo.cl/')
    expect(html).toContain('src="https://ejemplo.cl/static/widget/opencarrito.js"')
    expect(html).toContain('apiUrl: "https://ejemplo.cl/"')
  })
})