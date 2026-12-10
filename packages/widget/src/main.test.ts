import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { VERSION } from '@opencarrito/core'

const TEST_KEY = 'pk_test_abcdefghijklmnopqrstuvwx'
const HANDLE = Symbol.for('opencarrito.handle')

describe('widget', () => {
  afterEach(() => {
    const marked = document as Document & { [HANDLE]?: { destroy(): void } }
    marked[HANDLE]?.destroy()
    delete marked[HANDLE]
  })

  beforeEach(() => {
    document.body.innerHTML = ''
    localStorage.clear()
    sessionStorage.clear()
    window.history.replaceState({}, '', '/')
    delete window.Opencarrito
    delete window.OpencarritoSettings
    vi.restoreAllMocks()
    vi.spyOn(console, 'error').mockImplementation(() => {})
    vi.resetModules()
  })

  it('Carga en una página', async () => {
    let eventCount = 0
    const listener = () => {
      eventCount++
    }
    document.addEventListener('opencarrito:ready', listener)

    await import('./main')

    expect(window.Opencarrito).toBeDefined()
    expect(window.Opencarrito?.version).toBeTruthy()
    expect(typeof window.Opencarrito?.version).toBe('string')
    expect(window.Opencarrito?.version.length).toBeGreaterThan(0)
    expect(window.Opencarrito?.version).toBe(VERSION)
    expect(eventCount).toBe(1)

    document.removeEventListener('opencarrito:ready', listener)
  })

  it('El script se carga dos veces', async () => {
    let eventCount = 0
    const listener = () => {
      eventCount++
    }
    document.addEventListener('opencarrito:ready', listener)

    await import('./main')
    const firstOpencarrito = window.Opencarrito

    vi.resetModules()
    await import('./main')

    expect(eventCount).toBe(1)
    expect(window.Opencarrito).toBe(firstOpencarrito)

    document.removeEventListener('opencarrito:ready', listener)
  })

  it('Configuración válida', async () => {
    window.OpencarritoSettings = { publicKey: TEST_KEY }
    await import('./main')
    expect(window.Opencarrito?.ready).toBe(true)
  })

  it('Sin clave', async () => {
    document.body.innerHTML =
      '<button class="opencarrito-add-item" data-item-id="polera-negra" data-item-name="Polera negra" data-item-price="12990">Comprar</button>'
    await import('./main')
    const error = vi.mocked(console.error)
    expect(error).toHaveBeenCalled()
    expect(String(error.mock.calls[0]?.[0]).startsWith('[opencarrito]')).toBe(true)
    expect(window.Opencarrito?.ready).toBe(false)
    document.querySelector('button')?.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    expect(window.Opencarrito && 'cart' in window.Opencarrito).toBe(false)
  })

  it('Doble carga', async () => {
    window.OpencarritoSettings = { publicKey: TEST_KEY }
    document.body.innerHTML =
      '<button class="opencarrito-add-item" data-item-id="polera-negra" data-item-name="Polera negra" data-item-price="12990">Comprar</button>'
    await import('./main')
    vi.resetModules()
    await import('./main')
    document.querySelector('button')?.click()
    const api = window.Opencarrito
    expect(api && 'cart' in api && api.cart.count()).toBe(1)
  })

  it('Un solo contenedor', async () => {
    window.OpencarritoSettings = { publicKey: TEST_KEY }
    await import('./main')
    vi.resetModules()
    await import('./main')
    expect(document.querySelectorAll('#opencarrito-root')).toHaveLength(1)
  })

  it('Sin peticiones al cargar', async () => {
    const fetchSpy = vi.fn()
    vi.stubGlobal('fetch', fetchSpy)
    const open = vi.spyOn(XMLHttpRequest.prototype, 'open').mockImplementation(() => {})
    window.OpencarritoSettings = { publicKey: TEST_KEY }
    document.body.innerHTML =
      '<button class="opencarrito-add-item" data-item-id="polera-negra" data-item-name="Polera negra" data-item-price="12990">Comprar</button>'
    await import('./main')
    document.querySelector('button')?.click()
    const api = window.Opencarrito
    if (api && 'cart' in api) api.cart.open()
    expect(fetchSpy).not.toHaveBeenCalled()
    expect(open).not.toHaveBeenCalled()
  })

  it('Token desconocido o mal formado', async () => {
    window.OpencarritoSettings = { publicKey: TEST_KEY }
    window.history.replaceState({}, '', '/?opencarrito_order=abc&keep=1')
    const fetchSpy = vi.fn()
    vi.stubGlobal('fetch', fetchSpy)
    await import('./main')
    expect(window.location.search).toBe('?keep=1')
    expect(document.querySelector('#opencarrito-root')?.shadowRoot?.querySelector('.oc-overlay')).toBeNull()
    expect(fetchSpy).not.toHaveBeenCalled()
  })

  it('Recarga de la página de resultado', async () => {
    const token = 'b'.repeat(43)
    window.OpencarritoSettings = { publicKey: TEST_KEY }
    sessionStorage.setItem(
      `opencarrito:checkout:v1:${TEST_KEY}`,
      JSON.stringify({
        customer: { email: '', name: '', phone: '', rut: '' },
        shipping: { method: 'pickup' },
        seen: [token],
      }),
    )
    window.history.replaceState({}, '', `/?opencarrito_order=${token}`)
    const paid = vi.fn()
    const fetchSpy = vi.fn()
    vi.stubGlobal('fetch', fetchSpy)
    await import('./main')
    const api = window.Opencarrito
    if (api && 'cart' in api) api.events.on('order.paid', paid)
    expect(window.location.search).toBe('')
    expect(fetchSpy).not.toHaveBeenCalled()
    expect(paid).not.toHaveBeenCalled()
    expect(document.querySelector('#opencarrito-root')?.shadowRoot?.querySelector('.oc-overlay')).toBeNull()
  })

  it('Arranque con document.body nulo (script en head)', async () => {
    const token = 'd'.repeat(43)
    window.OpencarritoSettings = { publicKey: TEST_KEY }
    window.history.replaceState({}, '', `/?opencarrito_order=${token}&keep=1`)
    const body = document.body
    Object.defineProperty(document, 'body', { configurable: true, get: () => null })

    let ready = 0
    const onReady = () => {
      ready++
    }
    document.addEventListener('opencarrito:ready', onReady)

    await expect(import('./main')).resolves.toBeTruthy()
    expect(window.location.search).toBe('?keep=1')
    expect(window.Opencarrito).toBeUndefined()
    expect(ready).toBe(0)

    Object.defineProperty(document, 'body', { configurable: true, get: () => body })
    document.dispatchEvent(new Event('DOMContentLoaded'))
    await Promise.resolve()
    await Promise.resolve()

    expect(ready).toBe(1)
    expect(window.Opencarrito?.ready).toBe(true)
    expect(document.getElementById('opencarrito-root')).toBeTruthy()
    document.removeEventListener('opencarrito:ready', onReady)
  })
})
