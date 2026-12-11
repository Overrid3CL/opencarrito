import { describe, expect, it } from 'vitest'
import {
  addItem,
  count,
  emptyCart,
  isComplete,
  lineKey,
  removeItem,
  selectOption,
  setQuantity,
  subtotal,
  unitPrice,
  type Cart,
  type Line,
} from './cart'
import type { Item } from './item'

const polera: Item = { id: 'polera-negra', name: 'Polera negra', price: 12990 }
// Una línea sin opciones: su clave es el id y no tiene nada elegido.
const plain = { key: 'polera-negra', selected: {} }

function freezeCart(cart: Cart): Cart {
  for (const line of cart.lines) Object.freeze(line)
  Object.freeze(cart.lines)
  return Object.freeze(cart)
}

describe('operaciones del carrito', () => {
  it('Mismo producto dos veces', () => {
    const first = addItem(emptyCart, polera, 1)
    const second = addItem(freezeCart(first.cart), Object.freeze({ ...polera }), 1)
    expect(second.cart.lines).toEqual([{ ...polera, ...plain, quantity: 2 }])
    expect(first.cart.lines).toEqual([{ ...polera, ...plain, quantity: 1 }])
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
        ...plain,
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
    const line: Line = { ...polera, ...plain, quantity: 1, maxQuantity: 4 }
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

// Variantes: un producto con dos opciones, una con modificador.
const poleron: Item = {
  id: 'poleron-gris',
  name: 'Polerón gris',
  price: 24990,
  maxQuantity: 5,
  options: [
    {
      name: 'Talla',
      values: [
        { name: 'S', price_delta: 0 },
        { name: 'M', price_delta: 0 },
        { name: 'XL', price_delta: 2000 },
      ],
    },
    {
      name: 'Estampado',
      values: [
        { name: 'Sin estampado', price_delta: 0 },
        { name: 'Con estampado', price_delta: 3000 },
      ],
    },
  ],
}

describe('líneas con opciones', () => {
  it('lineKey: el id si no hay opciones; con opciones, el id y lo elegido en el orden del producto', () => {
    expect(lineKey('polera-negra', undefined, {})).toBe('polera-negra')
    expect(lineKey('polera-negra', [], {})).toBe('polera-negra')
    expect(lineKey('poleron-gris', poleron.options, { Talla: 'XL' })).toBe('poleron-gris#["XL",null]')
    expect(lineKey('poleron-gris', poleron.options, { Estampado: 'Con estampado', Talla: 'M' })).toBe(
      'poleron-gris#["M","Con estampado"]',
    )
    expect(lineKey('poleron-gris', poleron.options, {})).toBe('poleron-gris#[null,null]')
  })

  it('la clave aguanta nombres con comillas, & y # sin confundirse', () => {
    const options = [{ name: 'Tamaño "L" & más', values: [{ name: 'a#b', price_delta: 0 }, { name: 'c"d', price_delta: 0 }] }]
    const item: Item = { id: 'x', name: 'X', price: 1000, options }
    const one = addItem(emptyCart, { ...item, selected: { 'Tamaño "L" & más': 'a#b' } }, 1).cart
    const two = addItem(one, { ...item, selected: { 'Tamaño "L" & más': 'c"d' } }, 1).cart
    expect(two.lines.map((line) => line.key)).toEqual(['x#["a#b"]', 'x#["c\\"d"]'])
  })

  it('Botón con opciones: una línea con la opción sin elegir', () => {
    const cart = addItem(emptyCart, poleron, 1).cart
    expect(cart.lines).toHaveLength(1)
    expect(cart.lines[0]?.selected).toEqual({})
    expect(cart.lines[0]?.key).toBe('poleron-gris#[null,null]')
    expect(isComplete(cart)).toBe(false)
  })

  it('Opción ya elegida en la página: precio unitario con el modificador', () => {
    const cart = addItem(emptyCart, { ...poleron, selected: { Talla: 'XL', Estampado: 'Sin estampado' } }, 1).cart
    expect(unitPrice(cart.lines[0] as Line)).toBe(26990)
    expect(subtotal(cart)).toBe(26990)
    expect(isComplete(cart)).toBe(true)
  })

  it('Dos tallas: líneas distintas', () => {
    let cart = addItem(emptyCart, { ...poleron, selected: { Talla: 'M', Estampado: 'Sin estampado' } }, 1).cart
    cart = addItem(cart, { ...poleron, selected: { Talla: 'XL', Estampado: 'Sin estampado' } }, 1).cart
    expect(cart.lines.map((line) => line.selected.Talla)).toEqual(['M', 'XL'])
  })

  it('La misma talla dos veces: una línea con cantidad 2', () => {
    const item = { ...poleron, selected: { Talla: 'XL', Estampado: 'Sin estampado' } }
    const cart = addItem(addItem(emptyCart, item, 1).cart, item, 1).cart
    expect(cart.lines).toHaveLength(1)
    expect(cart.lines[0]?.quantity).toBe(2)
  })

  it('Elegir cambia el precio de la línea y el subtotal', () => {
    let cart = addItem(emptyCart, { ...poleron, selected: { Estampado: 'Sin estampado' } }, 2).cart
    const key = cart.lines[0]?.key as string
    cart = selectOption(freezeCart(cart), key, 'Talla', 'XL').cart
    expect(unitPrice(cart.lines[0] as Line)).toBe(26990)
    expect(unitPrice(cart.lines[0] as Line) * (cart.lines[0]?.quantity ?? 0)).toBe(53980)
    expect(subtotal(cart)).toBe(53980)
    expect(cart.lines[0]?.key).toBe('poleron-gris#["XL","Sin estampado"]')
  })

  it('Cambiar a una combinación que ya está: se funden y suman cantidades', () => {
    let cart = addItem(emptyCart, { ...poleron, selected: { Talla: 'M', Estampado: 'Sin estampado' } }, 1).cart
    cart = addItem(cart, { ...poleron, selected: { Talla: 'XL', Estampado: 'Sin estampado' } }, 2).cart
    const result = selectOption(freezeCart(cart), cart.lines[0]?.key as string, 'Talla', 'XL')
    expect(result.cart.lines).toHaveLength(1)
    expect(result.cart.lines[0]?.selected.Talla).toBe('XL')
    expect(result.cart.lines[0]?.quantity).toBe(3)
    expect(cart.lines).toHaveLength(2)
  })

  it('selectOption ignora una opción o un valor que no existen y una clave desconocida', () => {
    const cart = addItem(emptyCart, poleron, 1).cart
    const key = cart.lines[0]?.key as string
    expect(selectOption(cart, key, 'Talla', 'XXL').cart).toEqual(cart)
    expect(selectOption(cart, key, 'Color', 'Rojo').cart).toEqual(cart)
    expect(selectOption(cart, 'otra', 'Talla', 'S').cart).toEqual(cart)
  })

  it('Máximo por producto: se cuenta sumando todas las líneas', () => {
    let cart = addItem(emptyCart, { ...poleron, selected: { Talla: 'M', Estampado: 'Sin estampado' } }, 3).cart
    const result = addItem(cart, { ...poleron, selected: { Talla: 'XL', Estampado: 'Sin estampado' } }, 4)
    cart = result.cart
    expect(cart.lines.map((line) => line.quantity)).toEqual([3, 2])
    expect(result.capped).toEqual({ id: 'poleron-gris', max: 5 })

    const xl = cart.lines[1]?.key as string
    const more = setQuantity(cart, xl, 4)
    expect(more.cart.lines[1]?.quantity).toBe(2)
    expect(more.capped).toEqual({ id: 'poleron-gris', max: 5 })
  })

  it('con el máximo ya lleno entre otras líneas no se agrega una línea nueva', () => {
    let cart = addItem(emptyCart, { ...poleron, selected: { Talla: 'M', Estampado: 'Sin estampado' } }, 5).cart
    const result = addItem(cart, { ...poleron, selected: { Talla: 'S', Estampado: 'Sin estampado' } }, 1)
    cart = result.cart
    expect(cart.lines).toHaveLength(1)
    expect(result.capped).toEqual({ id: 'poleron-gris', max: 5 })
  })

  it('setQuantity y removeItem trabajan por clave', () => {
    let cart = addItem(emptyCart, { ...poleron, selected: { Talla: 'M', Estampado: 'Sin estampado' } }, 1).cart
    cart = addItem(cart, { ...poleron, selected: { Talla: 'XL', Estampado: 'Sin estampado' } }, 1).cart
    const [m, xl] = cart.lines.map((line) => line.key) as [string, string]
    expect(setQuantity(cart, xl, 2).cart.lines.map((line) => line.quantity)).toEqual([1, 2])
    expect(removeItem(cart, m).lines.map((line) => line.key)).toEqual([xl])
    // el id solo no identifica una línea con opciones
    expect(removeItem(cart, 'poleron-gris').lines).toHaveLength(2)
    expect(setQuantity(cart, 'poleron-gris', 3).cart.lines.map((line) => line.quantity)).toEqual([1, 1])
  })

  it('Producto sin opciones: la clave es el id y setQuantity(id) sigue funcionando', () => {
    const cart = addItem(emptyCart, polera, 1).cart
    expect(setQuantity(cart, 'polera-negra', 3).cart.lines[0]?.quantity).toBe(3)
  })

  it('un botón con las opciones cambiadas pone al día las líneas y funde las que quedan iguales', () => {
    let cart = addItem(emptyCart, { ...poleron, selected: { Talla: 'M', Estampado: 'Sin estampado' } }, 1).cart
    cart = addItem(cart, { ...poleron, selected: { Talla: 'XL', Estampado: 'Sin estampado' } }, 1).cart
    // El sitio quitó XL y subió el modificador de M.
    const updated: Item = {
      ...poleron,
      options: [
        { name: 'Talla', values: [{ name: 'M', price_delta: 500 }, { name: 'L', price_delta: 0 }] },
        poleron.options?.[1] as NonNullable<Item['options']>[number],
      ],
      selected: { Talla: 'L', Estampado: 'Sin estampado' },
    }
    const next = addItem(freezeCart(cart), updated, 1).cart
    expect(next.lines.map((line) => [line.selected.Talla, line.quantity])).toEqual([
      ['M', 1],
      [undefined, 1],
      ['L', 1],
    ])
    expect(unitPrice(next.lines[0] as Line)).toBe(25490)
    expect(isComplete(next)).toBe(false)
  })

  it('isComplete: sin opciones o con todo elegido', () => {
    expect(isComplete(emptyCart)).toBe(true)
    expect(isComplete(addItem(emptyCart, polera, 1).cart)).toBe(true)
    expect(
      isComplete(addItem(emptyCart, { ...poleron, selected: { Talla: 'M', Estampado: 'Sin estampado' } }, 1).cart),
    ).toBe(true)
  })

  it('nombres de opción como constructor no cuentan como elegidos', () => {
    const item: Item = {
      id: 'x',
      name: 'X',
      price: 1000,
      options: [{ name: 'constructor', values: [{ name: 'a', price_delta: 0 }] }],
    }
    const cart = addItem(emptyCart, item, 1).cart
    expect(isComplete(cart)).toBe(false)
    expect(cart.lines[0]?.key).toBe('x#[null]')
  })

  it('Carrito guardado antes de las opciones: líneas sin opciones', () => {
    const legacy = { id: 'a', name: 'A', price: 1000, quantity: 2 }
    const cart = addItem(emptyCart, legacy, legacy.quantity).cart
    expect(cart.lines[0]).toMatchObject({ key: 'a', selected: {}, quantity: 2 })
  })
})
