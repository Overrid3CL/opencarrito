import { describe, it, expect, beforeEach } from 'vitest'

describe('widget', () => {
  beforeEach(() => {
    delete window.Opencarrito
  })

  it('Carga en una página', () => {
    let eventCount = 0
    const listener = () => {
      eventCount++
    }
    document.addEventListener('opencarrito:ready', listener)

    import('./main')

    expect(window.Opencarrito).toBeDefined()
    expect(window.Opencarrito?.version).toBeTruthy()
    expect(typeof window.Opencarrito?.version).toBe('string')
    expect(window.Opencarrito?.version.length).toBeGreaterThan(0)
    expect(eventCount).toBe(1)

    document.removeEventListener('opencarrito:ready', listener)
  })

  it('El script se carga dos veces', () => {
    let eventCount = 0
    const listener = () => {
      eventCount++
    }
    document.addEventListener('opencarrito:ready', listener)

    import('./main')
    const firstOpencarrito = window.Opencarrito

    import('./main')

    expect(eventCount).toBe(1)
    expect(window.Opencarrito).toBe(firstOpencarrito)

    document.removeEventListener('opencarrito:ready', listener)
  })
})
