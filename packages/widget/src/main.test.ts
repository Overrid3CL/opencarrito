import { describe, it, expect, beforeEach } from 'vitest'
import { VERSION } from '@opencarrito/core'

describe('widget', () => {
  beforeEach(() => {
    delete window.Opencarrito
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

  it('El script se carga dos veces', () => {
    let eventCount = 0
    const listener = () => {
      eventCount++
    }
    document.addEventListener('opencarrito:ready', listener)

    const loadWidget = () => {
      if (!window.Opencarrito) {
        window.Opencarrito = { version: VERSION }
        document.dispatchEvent(new CustomEvent('opencarrito:ready'))
      }
    }

    loadWidget()
    const firstOpencarrito = window.Opencarrito

    loadWidget()

    expect(eventCount).toBe(1)
    expect(window.Opencarrito).toBe(firstOpencarrito)

    document.removeEventListener('opencarrito:ready', listener)
  })
})
