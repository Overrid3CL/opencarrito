import { describe, expect, it } from 'vitest'
import { addItem, subtotal } from './cart'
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
      lines: [{ id: 'ok', name: 'Ok', price: 1500, quantity: 2, key: 'ok', selected: {} }],
    })
  })

  it('Recarga: la línea conserva lo elegido, las opciones y la clave', () => {
    const options = [
      { name: 'Talla', values: [{ name: 'M', price_delta: 0 }, { name: 'XL', price_delta: 2000 }] },
    ]
    const cart = addItem(
      { lines: [] },
      { id: 'poleron-gris', name: 'Polerón gris', price: 24990, options, selected: { Talla: 'XL' } },
      2,
    ).cart
    const restored = deserialize(serialize(cart))
    expect(restored).toEqual(cart)
    expect(restored.lines[0]?.selected).toEqual({ Talla: 'XL' })
    expect(restored.lines[0]?.key).toBe('poleron-gris#["XL"]')
    expect(subtotal(restored)).toBe(53980)
  })

  it('una línea guardada con una elección inexistente se descarta', () => {
    const raw = JSON.stringify({
      version: 1,
      lines: [
        {
          id: 'a',
          name: 'A',
          price: 1000,
          quantity: 1,
          options: [{ name: 'Talla', values: [{ name: 'M', price_delta: 0 }] }],
          selected: { Talla: 'XXL' },
        },
        { id: 'b', name: 'B', price: 1000, quantity: 1 },
      ],
    })
    expect(deserialize(raw).lines.map((line) => line.id)).toEqual(['b'])
  })

  it('Carrito guardado antes de las opciones: se lee igual', () => {
    const raw = JSON.stringify({
      version: 1,
      lines: [{ id: 'polera-negra', name: 'Polera negra', price: 12990, quantity: 3 }],
    })
    expect(deserialize(raw).lines).toEqual([
      { id: 'polera-negra', name: 'Polera negra', price: 12990, quantity: 3, key: 'polera-negra', selected: {} },
    ])
  })
})
