import { afterEach, describe, expect, it } from 'vitest'
import { createEventBus } from '../events'
import { createStore, type Store } from '../store'
import { mountWidget } from './mount'
import styles from './styles.css?inline'

const TEST_KEY = 'pk_test_abcdefghijklmnopqrstuvwx'
const css = styles
const variables = [
  '--oc-color-primary',
  '--oc-color-text',
  '--oc-color-background',
  '--oc-font-family',
  '--oc-radius',
  '--oc-z-index',
]

describe('styles', () => {
  const stores: Store[] = []

  afterEach(() => {
    for (const store of stores) store.destroy()
    stores.length = 0
    document.getElementById('opencarrito-root')?.remove()
  })

  it('Estilos agresivos del sitio', () => {
    const rules = css
      .split('}')
      .map((rule) => rule.trim())
      .filter((rule) => rule.length > 0)
    expect(rules[0]?.startsWith(':host { all: initial')).toBe(true)
    expect(rules[1]?.startsWith('.oc-root { all: initial')).toBe(true)
    expect(rules[1]).toContain('direction: ltr')
    expect(css).not.toMatch(/\brem\b/)

    const store = createStore({ publicKey: TEST_KEY, events: createEventBus(), storage: emptyStorage() })
    stores.push(store)
    mountWidget(store, { testMode: false })
    const host = document.getElementById('opencarrito-root')
    const shadow = host?.shadowRoot
    const style = shadow?.querySelector('style')
    expect(style?.textContent?.trimStart().startsWith(':host { all: initial')).toBe(true)
    expect(shadow?.querySelector('.oc-root')).toBeTruthy()
    expect(host?.style.getPropertyValue('all')).toBe('initial')
    expect(host?.style.getPropertyPriority('all')).toBe('important')
  })

  it('Color de marca', () => {
    for (const name of variables) expect(css).toContain(`var(${name}`)
    expect(css).toContain('var(--oc-color-primary, #111827)')
  })
})

function emptyStorage(): Storage {
  const data = new Map<string, string>()
  return {
    get length() {
      return data.size
    },
    clear() {
      data.clear()
    },
    getItem(key) {
      return data.get(key) ?? null
    },
    key(index) {
      return [...data.keys()][index] ?? null
    },
    removeItem(key) {
      data.delete(key)
    },
    setItem(key, value) {
      data.set(key, value)
    },
  }
}
