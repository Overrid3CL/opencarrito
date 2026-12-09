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
})
