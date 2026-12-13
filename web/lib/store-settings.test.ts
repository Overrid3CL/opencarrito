import { describe, expect, it } from 'vitest'
import { INVOICE_OPTION_LABEL, INVOICE_OPTION_NOTE, installSnippet } from '@/lib/store-settings'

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
describe('opción de factura', () => {
  it('usa los textos del diseño y avisa que Opencarrito no emite documentos', () => {
    expect(INVOICE_OPTION_LABEL).toBe('Ofrecer factura en el checkout')
    expect(INVOICE_OPTION_NOTE).toBe(
      'Opencarrito no emite documentos tributarios. Guarda los datos para que emitas la factura en tu sistema.',
    )
  })
})
