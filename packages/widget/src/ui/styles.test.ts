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
    expect(css.trimStart().startsWith(':host { all: initial')).toBe(true)
    const store = createStore({ publicKey: TEST_KEY, events: createEventBus(), storage: emptyStorage() })
    stores.push(store)
    mountWidget(store, { testMode: false })
    const style = document.getElementById('opencarrito-root')?.shadowRoot?.querySelector('style')
    expect(style?.textContent?.trimStart().startsWith(':host { all: initial')).toBe(true)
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
