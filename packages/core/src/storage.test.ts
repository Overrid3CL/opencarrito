import { describe, expect, it } from 'vitest'
import { addItem } from './cart'
import { deserialize, serialize, storageKey, STORAGE_VERSION } from './storage'

describe('storage', () => {
  it('ida y vuelta', () => {
    const cart = addItem(
      { lines: [] },
      {
        id: 'polera-negra',
        name: 'Polera negra',
        price: 12990,
        url: 'https://ejemplo.cl/polera',
        image: 'https://ejemplo.cl/polera.jpg',
        description: 'Algodón',
        maxQuantity: 5,
      },
      2,
    ).cart

    expect(deserialize(serialize(cart))).toEqual(cart)
    expect(STORAGE_VERSION).toBe(1)
  })

  it('la clave incluye la versión y la clave publicable', () => {
    expect(storageKey('pk_test_abcdefghijklmnopqrstuvwx')).toBe(
      'opencarrito:cart:v1:pk_test_abcdefghijklmnopqrstuvwx',
    )
  })

  it('Contenido corrupto', () => {
    expect(() => deserialize('{no es json')).not.toThrow()
    expect(deserialize('{no es json')).toEqual({ lines: [] })
    expect(deserialize(null)).toEqual({ lines: [] })
  })

  it('versión desconocida', () => {
    const raw = JSON.stringify({
      version: 2,
      lines: [{ id: 'polera-negra', name: 'Polera negra', price: 12990, quantity: 1 }],
    })
    expect(deserialize(raw)).toEqual({ lines: [] })
  })

  it('líneas inválidas descartadas', () => {
    const raw = JSON.stringify({
      version: 1,
      lines: [
        { id: 'ok', name: 'Ok', price: 1500, quantity: 2 },
        { id: 'mal', name: '', price: 1500, quantity: 1 },
        { id: 'cero', name: 'Cero', price: 0, quantity: 1 },
        { id: 'no-cantidad', name: 'Sin', price: 1000, quantity: 0 },
        'basura',
      ],
    })
    expect(deserialize(raw)).toEqual({
      lines: [{ id: 'ok', name: 'Ok', price: 1500, quantity: 2 }],
    })
  })
})
