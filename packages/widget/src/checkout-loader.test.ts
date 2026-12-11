import { afterEach, describe, expect, it } from 'vitest'
import { CHECKOUT_CONTRACT, type CheckoutModule } from './checkout-contract'
import { checkoutUrl, createCheckoutLoader } from './checkout-loader'

const module: CheckoutModule = {
  contract: CHECKOUT_CONTRACT,
  mount: () => ({ start() {}, loadResult() {}, focusTitle() {}, unmount() {} }),
}

function scripts(): HTMLScriptElement[] {
  return [...document.head.querySelectorAll('script')]
}

describe('Cargador del checkout', () => {
  afterEach(() => {
    for (const script of scripts()) script.remove()
    delete window.__opencarritoCheckout
  })

  it('La dirección sale de la dirección de la entrada', () => {
    expect(checkoutUrl('https://carrito.ejemplo.cl/static/widget/opencarrito.js', 'https://otra.cl', '')).toBe(
      'https://carrito.ejemplo.cl/static/widget/opencarrito-checkout.js',
    )
    expect(
      checkoutUrl('https://cdn.ejemplo.cl/a/b/opencarrito.js?v=3', 'https://otra.cl', 'abc'),
    ).toBe('https://cdn.ejemplo.cl/a/b/opencarrito-checkout.js?v=abc')
  })

  it('Sin dirección de la entrada usa la del servidor', () => {
    expect(checkoutUrl(null, 'https://api.ejemplo.cl', '')).toBe(
      'https://api.ejemplo.cl/static/widget/opencarrito-checkout.js',
    )
    expect(checkoutUrl(null, 'https://api.ejemplo.cl/', 'x')).toBe(
      'https://api.ejemplo.cl/static/widget/opencarrito-checkout.js?v=x',
    )
  })

  it('Una carga en curso se comparte y una lograda no se repite', async () => {
    const load = createCheckoutLoader('https://carrito.ejemplo.cl/static/widget/opencarrito-checkout.js')
    const first = load()
    const second = load()
    expect(first).toBe(second)
    expect(scripts()).toHaveLength(1)
    const script = scripts()[0] as HTMLScriptElement
    expect(script.src).toBe('https://carrito.ejemplo.cl/static/widget/opencarrito-checkout.js')
    expect(script.async).toBe(true)
    window.__opencarritoCheckout = module
    script.onload?.(new Event('load'))
    await expect(first).resolves.toBe(module)
    await expect(load()).resolves.toBe(module)
    expect(scripts()).toHaveLength(1)
  })

  it('Un fallo se puede reintentar con un script nuevo', async () => {
    const load = createCheckoutLoader('https://carrito.ejemplo.cl/static/widget/opencarrito-checkout.js')
    const failed = load()
    ;(scripts()[0] as HTMLScriptElement).onerror?.(new Event('error'))
    await expect(failed).rejects.toThrow()
    expect(scripts()).toHaveLength(0)

    const retry = load()
    expect(retry).not.toBe(failed)
    expect(scripts()).toHaveLength(1)
    window.__opencarritoCheckout = module
    ;(scripts()[0] as HTMLScriptElement).onload?.(new Event('load'))
    await expect(retry).resolves.toBe(module)
  })

  it('Un script que no se registra cuenta como fallo', async () => {
    const load = createCheckoutLoader('https://carrito.ejemplo.cl/static/widget/opencarrito-checkout.js')
    const loading = load()
    ;(scripts()[0] as HTMLScriptElement).onload?.(new Event('load'))
    await expect(loading).rejects.toThrow()
  })
})
