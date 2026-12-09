import { describe, expect, it } from 'vitest'
import { addItem, count, emptyCart, removeItem, setQuantity, subtotal, type Cart, type Line } from './cart'
import type { Item } from './item'

const polera: Item = { id: 'polera-negra', name: 'Polera negra', price: 12990 }

function freezeCart(cart: Cart): Cart {
  for (const line of cart.lines) Object.freeze(line)
  Object.freeze(cart.lines)
  return Object.freeze(cart)
}

describe('operaciones del carrito', () => {
  it('Mismo producto dos veces', () => {
    const first = addItem(emptyCart, polera, 1)
    const second = addItem(freezeCart(first.cart), Object.freeze({ ...polera }), 1)
    expect(second.cart.lines).toEqual([{ ...polera, quantity: 2 }])
    expect(first.cart.lines).toEqual([{ ...polera, quantity: 1 }])
  })

  it('actualiza nombre, precio, URL e imagen con los valores más recientes', () => {
    const first = addItem(emptyCart, {
      ...polera,
      price: 10000,
      url: 'https://ejemplo.cl/vieja',
      image: 'https://ejemplo.cl/vieja.jpg',
    }, 1)
    const second = addItem(first.cart, {
      id: 'polera-negra',
      name: 'Polera azul',
      price: 12990,
      url: 'https://ejemplo.cl/nueva',
      image: 'https://ejemplo.cl/nueva.jpg',
    }, 1)
    expect(second.cart.lines).toEqual([
      {
        id: 'polera-negra',
        name: 'Polera azul',
        price: 12990,
        url: 'https://ejemplo.cl/nueva',
        image: 'https://ejemplo.cl/nueva.jpg',
        quantity: 2,
      },
    ])
  })

  it('Tope por producto', () => {
    const item: Item = { ...polera, maxQuantity: 5 }
    const current = addItem(emptyCart, item, 4)
    const result = addItem(freezeCart(current.cart), item, 3)
    expect(result.cart.lines).toHaveLength(1)
    expect(result.cart.lines[0]?.quantity).toBe(5)
    expect(result.capped).toEqual({ id: 'polera-negra', max: 5 })
    expect(current.cart.lines[0]?.quantity).toBe(4)
  })

  it('la cantidad queda entre 1 y el menor entre 999 y el máximo del producto', () => {
    const withMax = addItem(emptyCart, { ...polera, maxQuantity: 5 }, 1)
    const capped = setQuantity(freezeCart(withMax.cart), 'polera-negra', 9)
    expect(capped.cart.lines[0]?.quantity).toBe(5)
    expect(capped.capped).toEqual({ id: 'polera-negra', max: 5 })

    const withoutMax = addItem(emptyCart, polera, 1)
    const atCeiling = setQuantity(withoutMax.cart, 'polera-negra', 1000)
    expect(atCeiling.cart.lines[0]?.quantity).toBe(999)
    expect(atCeiling.capped).toEqual({ id: 'polera-negra', max: 999 })
  })

  it('Cantidad en cero', () => {
    const current = addItem(emptyCart, polera, 2)
    const result = setQuantity(freezeCart(current.cart), 'polera-negra', 0)
    expect(result.cart.lines).toEqual([])
    expect(current.cart.lines).toHaveLength(1)
  })

  it('Carrito lleno', () => {
    let cart: Cart = emptyCart
    for (let index = 0; index < 100; index++) {
      cart = addItem(cart, { id: `p${index}`, name: `Producto ${index}`, price: 1000 }, 1).cart
    }
    const frozen = freezeCart(cart)
    const result = addItem(frozen, { id: 'extra', name: 'Extra', price: 1000 }, 1)
    expect(result.full).toBe(true)
    expect(result.cart.lines).toHaveLength(100)
    expect(result.cart.lines.some((line) => line.id === 'extra')).toBe(false)
    expect(frozen.lines).toHaveLength(100)
    expect(frozen.lines[0]?.quantity).toBe(1)
  })

  it('Subtotal', () => {
    let cart = addItem(emptyCart, { id: 'a', name: 'A', price: 12990 }, 2).cart
    cart = addItem(cart, { id: 'b', name: 'B', price: 11990 }, 1).cart
    expect(subtotal(cart)).toBe(37970)
    expect(count(cart)).toBe(3)
  })

  it('ninguna función muta su entrada', () => {
    const line: Line = { ...polera, quantity: 1, maxQuantity: 4 }
    const cart = freezeCart({ lines: [line] })
    const item = Object.freeze({ ...polera, maxQuantity: 4 })

    addItem(cart, item, 3)
    setQuantity(cart, 'polera-negra', 0)
    setQuantity(cart, 'polera-negra', 8)
    removeItem(cart, 'polera-negra')
    count(cart)
    subtotal(cart)

    expect(cart.lines).toHaveLength(1)
    expect(cart.lines[0]).toBe(line)
    expect(line.quantity).toBe(1)
  })

  it('quitar una línea devuelve un carrito nuevo sin esa línea', () => {
    const cart = addItem(emptyCart, polera, 1).cart
    const next = removeItem(freezeCart(cart), 'polera-negra')
    expect(next.lines).toEqual([])
    expect(cart.lines).toHaveLength(1)
  })
})
