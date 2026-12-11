import { describe, expect, it } from 'vitest'
import type { Config, OrderPreview } from './api-types'
import type { Cart } from './cart'
import {
  applyCartProblems,
  applyPreview,
  buildOrderRequest,
  expectedTotal,
  isOrderToken,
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
    delivery: { enabled: true, cost: 3990 },
    pickup: { enabled: true, instructions: 'Retiro en tienda de 10 a 18 h' },
  },
  gateways: [{ id: 'fake', label: 'Pago simulado' }],
}

const cart: Cart = {
  lines: [{ id: 'polera-negra', name: 'Polera negra', price: 12990, quantity: 2 }],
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

describe('expectedTotal', () => {
  it('Total con despacho', () => {
    expect(expectedTotal(cart, config, 'delivery')).toBe(29970)
  })

  it('Total con retiro', () => {
    expect(expectedTotal(cart, config, 'pickup')).toBe(25980)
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
      lines: [{ id: 'polera-negra', name: 'Polera negra', price: 1, quantity: 2 }],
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
        { id: 'gone', name: 'Agotado', price: 1000, quantity: 1 },
        { id: 'limited', name: 'Limitado', price: 2000, quantity: 9 },
      ],
    }
    const next = applyCartProblems(input, [
      { id: 'gone', code: 'not_found' },
      { id: 'limited', code: 'max_quantity_exceeded', max_quantity: 5 },
    ])
    expect(next.lines).toEqual([{ id: 'limited', name: 'Limitado', price: 2000, quantity: 5, maxQuantity: 5 }])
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
