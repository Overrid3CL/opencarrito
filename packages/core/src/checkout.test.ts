import { describe, expect, it } from 'vitest'
import type { Config, OrderPreview } from './api-types'
import { addItem, type Cart } from './cart'
import type { Item } from './item'
import {
  applyCartProblems,
  applyPreview,
  buildOrderRequest,
  isOrderToken,
  requestItems,
  orderFingerprint,
  validateCheckout,
  type Customer,
  type Shipping,
} from './checkout'

const config: Config = {
  store: { name: 'Poleras Ñuñoa' },
  livemode: false,
  currency: 'CLP',
  shipping: {
    delivery: { enabled: true, mode: 'flat', cost: 3990 },
    pickup: { enabled: true, instructions: 'Retiro en tienda de 10 a 18 h' },
  },
  gateways: [{ id: 'fake', label: 'Pago simulado' }],
}

const cart: Cart = {
  lines: [{ id: 'polera-negra', name: 'Polera negra', price: 12990, quantity: 2, key: 'polera-negra', selected: {} }],
}

const customer: Customer = {
  email: 'ana@example.com',
  name: 'Ana Rojas',
  phone: '+56912345678',
  rut: '12.345.678-5',
}

const delivery: Shipping = {
  method: 'delivery',
  line1: 'Av. Siempre Viva 742',
  line2: 'Depto 12',
  comuna: 'Ñuñoa',
  region: 'RM',
}

describe('validateCheckout', () => {
  it('acepta datos válidos con despacho', () => {
    expect(validateCheckout(customer, delivery)).toEqual({})
  })

  it('Campos obligatorios vacíos', () => {
    const errors = validateCheckout(
      { email: '', name: '  ', phone: '', rut: '' },
      { method: 'pickup' },
    )
    expect(errors['customer.email']).toBeTruthy()
    expect(errors['customer.name']).toBeTruthy()
  })

  it('RUT inválido', () => {
    const errors = validateCheckout({ ...customer, rut: '12.345.678-9' }, { method: 'pickup' })
    expect(errors['customer.rut']).toBe('El RUT no es válido')
  })

  it('omite dirección con retiro', () => {
    expect(validateCheckout(customer, { method: 'pickup' })).toEqual({})
  })

  it('exige dirección con despacho', () => {
    const errors = validateCheckout(customer, {
      method: 'delivery',
      line1: '',
      line2: '',
      comuna: '',
      region: '',
    })
    expect(errors['shipping.address.line1']).toBeTruthy()
    expect(errors['shipping.address.comuna']).toBeTruthy()
    expect(errors['shipping.address.region']).toBeTruthy()
  })
})

describe('buildOrderRequest', () => {
  it('Compra normal sin precios en items', () => {
    const body = buildOrderRequest(cart, customer, delivery, 29970)
    expect(body).toEqual({
      items: [{ id: 'polera-negra', quantity: 2 }],
      customer: {
        email: 'ana@example.com',
        name: 'Ana Rojas',
        phone: '+56912345678',
        rut: '12345678-5',
      },
      shipping: {
        method: 'delivery',
        address: {
          line1: 'Av. Siempre Viva 742',
          line2: 'Depto 12',
          comuna: 'Ñuñoa',
          region: 'RM',
        },
      },
      expected_total: 29970,
    })
    for (const item of body.items) {
      expect(item).not.toHaveProperty('price')
      expect(item).not.toHaveProperty('unit_price')
      expect(item).not.toHaveProperty('total')
    }
  })

  it('omite phone, rut y line2 vacíos y address con retiro', () => {
    const body = buildOrderRequest(
      cart,
      { email: 'ana@example.com', name: 'Ana', phone: '', rut: '' },
      { method: 'pickup' },
      25980,
    )
    expect(body.customer.phone).toBeUndefined()
    expect(body.customer.rut).toBeUndefined()
    expect(body.shipping).toEqual({ method: 'pickup' })
  })
})

describe('orderFingerprint', () => {
  it('cambia si cambia el carrito o los datos', () => {
    const base = orderFingerprint(cart, customer, delivery)
    const otherCart = orderFingerprint(
      { lines: [{ ...cart.lines[0]!, quantity: 1 }] },
      customer,
      delivery,
    )
    const otherCustomer = orderFingerprint(cart, { ...customer, email: 'otra@example.com' }, delivery)
    expect(base).not.toBe(otherCart)
    expect(base).not.toBe(otherCustomer)
    expect(orderFingerprint(cart, customer, delivery)).toBe(base)
  })
})

describe('applyPreview', () => {
  it('Precio manipulado o desactualizado', () => {
    const local: Cart = {
      lines: [{ id: 'polera-negra', name: 'Polera negra', price: 1, quantity: 2, key: 'polera-negra', selected: {} }],
    }
    const preview: OrderPreview = {
      currency: 'CLP',
      subtotal: 25980,
      discount_total: 0,
      shipping_total: 3990,
      total: 29970,
      tax_included: 4786,
      items: [
        {
          id: 'polera-negra',
          name: 'Polera negra',
          unit_price: 12990,
          quantity: 2,
          options: [],
          total: 25980,
        },
      ],
    }
    expect(applyPreview(local, preview).lines[0]).toMatchObject({
      id: 'polera-negra',
      name: 'Polera negra',
      price: 12990,
      quantity: 2,
    })
  })
})

describe('applyCartProblems', () => {
  it('Producto retirado y cantidad excedida', () => {
    const input: Cart = {
      lines: [
        { id: 'gone', name: 'Agotado', price: 1000, quantity: 1, key: 'gone', selected: {} },
        { id: 'limited', name: 'Limitado', price: 2000, quantity: 9, key: 'limited', selected: {} },
      ],
    }
    const next = applyCartProblems(input, [
      { id: 'gone', code: 'not_found', index: 0 },
      { id: 'limited', code: 'max_quantity_exceeded', max_quantity: 5, index: 1 },
    ])
    expect(next.lines).toEqual([
      { id: 'limited', name: 'Limitado', price: 2000, quantity: 5, maxQuantity: 5, key: 'limited', selected: {} },
    ])
  })
})

describe('isOrderToken', () => {
  it('Token desconocido o mal formado', () => {
    expect(isOrderToken('abc')).toBe(false)
    expect(isOrderToken('a'.repeat(43))).toBe(true)
    expect(isOrderToken(`${'a'.repeat(42)}_`)).toBe(true)
    expect(isOrderToken('a'.repeat(42))).toBe(false)
  })
})

// Variantes
const poleron: Item = {
  id: 'poleron-gris',
  name: 'Polerón gris',
  price: 24990,
  options: [
    { name: 'Talla', values: [{ name: 'M', price_delta: 0 }, { name: 'XL', price_delta: 2000 }] },
    {
      name: 'Estampado',
      values: [
        { name: 'Sin estampado', price_delta: 0 },
        { name: 'Con estampado', price_delta: 3000 },
      ],
    },
  ],
}

function withPoleron(selected: Record<string, string>, quantity = 1, base: Cart = cart): Cart {
  return addItem(base, { ...poleron, selected }, quantity).cart
}

describe('opciones en la petición', () => {
  it('requestItems envía lo elegido en el orden del producto y nada de precios', () => {
    const mixed = withPoleron({ Estampado: 'Con estampado', Talla: 'XL' }, 2)
    expect(requestItems(mixed)).toEqual([
      { id: 'polera-negra', quantity: 2 },
      { id: 'poleron-gris', quantity: 2, options: { Talla: 'XL', Estampado: 'Con estampado' } },
    ])
    expect(Object.keys(requestItems(mixed)[1]?.options ?? {})).toEqual(['Talla', 'Estampado'])
  })

  it('un producto sin opciones no lleva el campo options', () => {
    expect(requestItems(cart)[0]).not.toHaveProperty('options')
  })

  it('buildOrderRequest incluye options por línea', () => {
    const body = buildOrderRequest(withPoleron({ Talla: 'M', Estampado: 'Sin estampado' }), customer, delivery, 1)
    expect(body.items[1]).toEqual({
      id: 'poleron-gris',
      quantity: 1,
      options: { Talla: 'M', Estampado: 'Sin estampado' },
    })
  })

  it('nombres con comillas y & viajan tal cual', () => {
    const odd: Item = {
      id: 'x',
      name: 'X',
      price: 1000,
      options: [{ name: 'Talla "L" & más', values: [{ name: 'a&b', price_delta: 0 }] }],
      selected: { 'Talla "L" & más': 'a&b' },
    }
    const body = buildOrderRequest(addItem({ lines: [] }, odd, 1).cart, customer, { method: 'pickup' }, 1000)
    expect(JSON.parse(JSON.stringify(body)).items[0].options).toEqual({ 'Talla "L" & más': 'a&b' })
  })

  it('la huella cambia si cambia lo elegido, no el orden en que se eligió', () => {
    const xl = orderFingerprint(withPoleron({ Talla: 'XL', Estampado: 'Sin estampado' }), customer, delivery)
    const m = orderFingerprint(withPoleron({ Talla: 'M', Estampado: 'Sin estampado' }), customer, delivery)
    const reordered = orderFingerprint(withPoleron({ Estampado: 'Sin estampado', Talla: 'XL' }), customer, delivery)
    expect(xl).not.toBe(m)
    expect(xl).toBe(reordered)
  })
})

describe('applyPreview con opciones', () => {
  const preview = (unit: number, deltas: number[]): OrderPreview => ({
    currency: 'CLP',
    subtotal: unit,
    discount_total: 0,
    shipping_total: 0,
    total: unit,
    tax_included: 0,
    items: [
      { id: 'polera-negra', name: 'Polera negra', unit_price: 12990, quantity: 2, options: [], total: 25980 },
      {
        id: 'poleron-gris',
        name: 'Polerón gris',
        unit_price: unit,
        quantity: 1,
        options: deltas.map((price_delta, index) => ({ name: `O${index}`, value: 'v', price_delta })),
        total: unit,
      },
    ],
  })

  it('ubica la línea por posición y devuelve el precio base sin los modificadores', () => {
    const local = withPoleron({ Talla: 'XL', Estampado: 'Con estampado' })
    const next = applyPreview(local, preview(30990, [2000, 3000]))
    expect(next.lines[1]?.price).toBe(25990)
    expect(next.lines[0]?.price).toBe(12990)
  })

  it('con dos líneas del mismo producto cada una toma la suya', () => {
    const two = withPoleron({ Talla: 'XL', Estampado: 'Sin estampado' }, 1, withPoleron({ Talla: 'M', Estampado: 'Sin estampado' }, 1, { lines: [] }))
    const body: OrderPreview = {
      ...preview(0, []),
      items: [
        { id: 'poleron-gris', name: 'A', unit_price: 24990, quantity: 1, options: [{ name: 'Talla', value: 'M', price_delta: 0 }], total: 24990 },
        { id: 'poleron-gris', name: 'A', unit_price: 26990, quantity: 1, options: [{ name: 'Talla', value: 'XL', price_delta: 2000 }], total: 26990 },
      ],
    }
    expect(applyPreview(two, body).lines.map((line) => line.price)).toEqual([24990, 24990])
  })
})

describe('applyCartProblems con opciones', () => {
  const two = (): Cart =>
    withPoleron(
      { Talla: 'XL', Estampado: 'Sin estampado' },
      3,
      withPoleron({ Talla: 'M', Estampado: 'Sin estampado' }, 3, { lines: [] }),
    )

  it('options_invalid quita solo la línea de esa posición', () => {
    const next = applyCartProblems(two(), [{ id: 'poleron-gris', code: 'options_invalid', index: 1 }])
    expect(next.lines.map((line) => line.selected.Talla)).toEqual(['M'])
  })

  it('not_found quita todas las líneas del producto', () => {
    const input = withPoleron({ Talla: 'M', Estampado: 'Sin estampado' }, 1, two())
    const next = applyCartProblems(input, [{ id: 'poleron-gris', code: 'not_found', index: 0 }])
    expect(next.lines).toEqual([])
  })

  it('max_quantity_exceeded reparte lo que cabe entre las líneas del producto, en orden', () => {
    const next = applyCartProblems(two(), [
      { id: 'poleron-gris', code: 'max_quantity_exceeded', max_quantity: 4, index: 0 },
    ])
    expect(next.lines.map((line) => [line.selected.Talla, line.quantity, line.maxQuantity])).toEqual([
      ['M', 3, 4],
      ['XL', 1, 4],
    ])
    const tight = applyCartProblems(two(), [
      { id: 'poleron-gris', code: 'max_quantity_exceeded', max_quantity: 3, index: 0 },
    ])
    expect(tight.lines.map((line) => line.quantity)).toEqual([3])
  })

  it('ignora un problema cuya posición no corresponde a ese producto', () => {
    const input = two()
    const next = applyCartProblems(input, [{ id: 'otro', code: 'options_invalid', index: 0 }])
    expect(next.lines).toHaveLength(2)
    expect(applyCartProblems(input, [{ id: 'poleron-gris', code: 'options_invalid', index: 9 }]).lines).toHaveLength(2)
  })
})

describe('cupón en la petición', () => {
  const ship: Shipping = { method: 'pickup' }

  it('buildOrderRequest lleva coupon solo si hay código', () => {
    expect(buildOrderRequest(cart, customer, ship, 25980)).not.toHaveProperty('coupon')
    expect(buildOrderRequest(cart, customer, ship, 23382, 'VERANO10')).toMatchObject({
      coupon: 'VERANO10',
      expected_total: 23382,
    })
  })

  it('orderFingerprint no cambia sin cupón y cambia con él', () => {
    const plain = orderFingerprint(cart, customer, ship)
    expect(orderFingerprint(cart, customer, ship, '')).toBe(plain)
    expect(orderFingerprint(cart, customer, ship, 'VERANO10')).not.toBe(plain)
    expect(orderFingerprint(cart, customer, ship, 'VERANO10')).not.toBe(
      orderFingerprint(cart, customer, ship, 'OTRO10'),
    )
  })
})
