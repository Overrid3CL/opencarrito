import { describe, it, expect } from 'vitest'
import {
  ITEM_ID_PATTERN,
  MAX_LINES,
  MAX_PRICE,
  MAX_QUANTITY,
  STORAGE_VERSION,
  VERSION,
  addItem,
  count,
  deserialize,
  emptyCart,
  formatCLP,
  parseItemAttributes,
  removeItem,
  serialize,
  setQuantity,
  storageKey,
  subtotal,
  validateItem,
} from './index'

describe('core', () => {
  it('VERSION es un texto no vacío', () => {
    expect(VERSION).toBeTruthy()
    expect(typeof VERSION).toBe('string')
    expect(VERSION.length).toBeGreaterThan(0)
  })

  it('reexporta las reglas del carrito sin depender del DOM', () => {
    expect(formatCLP(12990)).toBe('$12.990')
    expect(ITEM_ID_PATTERN.test('polera-negra')).toBe(true)
    expect(MAX_QUANTITY).toBe(999)
    expect(MAX_PRICE).toBe(999_999_999_999)
    expect(MAX_LINES).toBe(100)
    expect(STORAGE_VERSION).toBe(1)
    expect(storageKey('pk')).toBe('opencarrito:cart:v1:pk')
    expect(emptyCart.lines).toEqual([])
    expect(typeof parseItemAttributes).toBe('function')
    expect(typeof validateItem).toBe('function')
    expect(typeof addItem).toBe('function')
    expect(typeof setQuantity).toBe('function')
    expect(typeof removeItem).toBe('function')
    expect(typeof count).toBe('function')
    expect(typeof subtotal).toBe('function')
    expect(typeof serialize).toBe('function')
    expect(typeof deserialize).toBe('function')
  })
})
