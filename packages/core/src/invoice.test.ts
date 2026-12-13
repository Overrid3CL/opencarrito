import { describe, expect, it } from 'vitest'
import type { Cart } from './cart'
import { buildOrderRequest, orderFingerprint, validateCheckout } from './checkout'
import { EMPTY_INVOICE, invoiceRequest, validateInvoice, type InvoiceForm } from './invoice'

const cart: Cart = {
  lines: [{ id: 'polera-negra', name: 'Polera negra', price: 12990, quantity: 2, key: 'polera-negra', selected: {} }],
}
const customer = { email: 'ana@example.com', name: 'Ana Rojas', phone: '', rut: '' }
const pickup = { method: 'pickup' as const }

const filled: InvoiceForm = {
  requested: true,
  businessName: '  Comercial Los Aromos SpA ',
  rut: '77.777.777-7',
  activity: 'Venta al por menor de prendas de vestir',
  line1: 'Av. Providencia 1234, of. 56',
  region: 'RM',
  comuna: 'Providencia',
}

describe('validateInvoice', () => {
  it('sin la casilla marcada no valida nada', () => {
    expect(validateInvoice({ ...EMPTY_INVOICE })).toEqual({})
    expect(validateInvoice({ ...EMPTY_INVOICE, rut: 'basura' })).toEqual({})
  })

  it('acepta datos completos', () => {
    expect(validateInvoice(filled)).toEqual({})
  })

  // Escenario «Campos incompletos» del widget: el giro vacío y un RUT inválido.
  it('marca cada campo con la ruta que usa el servidor', () => {
    const errors = validateInvoice({ ...EMPTY_INVOICE, requested: true, rut: '77.777.777-8', activity: ' ' })
    expect(Object.keys(errors).sort()).toEqual([
      'invoice.activity',
      'invoice.address.comuna',
      'invoice.address.line1',
      'invoice.address.region',
      'invoice.business_name',
      'invoice.rut',
    ])
    expect(errors['invoice.rut']).toBe('El RUT no es válido')
    expect(validateInvoice({ ...filled, rut: '' })['invoice.rut']).toBe('El RUT de la empresa es obligatorio')
  })

  it('respeta los largos máximos del servidor', () => {
    expect(validateInvoice({ ...filled, businessName: 'a'.repeat(200) })).toEqual({})
    expect(validateInvoice({ ...filled, businessName: 'a'.repeat(201) })['invoice.business_name']).toBeTruthy()
    expect(validateInvoice({ ...filled, activity: 'a'.repeat(101) })['invoice.activity']).toBeTruthy()
    expect(validateInvoice({ ...filled, line1: 'a'.repeat(201) })['invoice.address.line1']).toBeTruthy()
    expect(validateInvoice({ ...filled, region: 'XX' })['invoice.address.region']).toBeTruthy()
  })
})

describe('validateCheckout con factura', () => {
  it('suma los errores de factura a los del comprador', () => {
    const errors = validateCheckout({ ...customer, email: '' }, pickup, { ...filled, activity: '' })
    expect(Object.keys(errors).sort()).toEqual(['customer.email', 'invoice.activity'])
  })

  it('sin el tercer argumento se comporta como siempre', () => {
    expect(validateCheckout(customer, pickup)).toEqual({})
  })
})

describe('invoiceRequest', () => {
  it('Enviar con factura: los seis datos, recortados y con el RUT normalizado', () => {
    expect(invoiceRequest(filled)).toEqual({
      business_name: 'Comercial Los Aromos SpA',
      rut: '77777777-7',
      activity: 'Venta al por menor de prendas de vestir',
      address: { line1: 'Av. Providencia 1234, of. 56', comuna: 'Providencia', region: 'RM' },
    })
  })

  it('Desmarcar: sin la casilla no hay invoice aunque los datos estén escritos', () => {
    expect(invoiceRequest({ ...filled, requested: false })).toBeUndefined()
    expect(invoiceRequest(undefined)).toBeUndefined()
  })
})

describe('buildOrderRequest y huella con factura', () => {
  it('buildOrderRequest agrega invoice solo con la casilla marcada', () => {
    expect(buildOrderRequest(cart, customer, pickup, 25980, '', filled).invoice?.rut).toBe('77777777-7')
    expect('invoice' in buildOrderRequest(cart, customer, pickup, 25980, '', { ...filled, requested: false })).toBe(false)
    expect('invoice' in buildOrderRequest(cart, customer, pickup, 25980)).toBe(false)
  })

  it('la huella no cambia sin factura y cambia con ella', () => {
    const plain = orderFingerprint(cart, customer, pickup)
    expect(orderFingerprint(cart, customer, pickup, '', undefined)).toBe(plain)
    expect(orderFingerprint(cart, customer, pickup, '', { ...filled, requested: false })).toBe(plain)
    const withInvoice = orderFingerprint(cart, customer, pickup, '', filled)
    expect(withInvoice).not.toBe(plain)
    // Cambiar un dato de factura después de un pedido fallido crea un pedido nuevo.
    expect(orderFingerprint(cart, customer, pickup, '', { ...filled, activity: 'Otro giro' })).not.toBe(withInvoice)
    // Escribir el RUT con otro formato no cambia el pedido.
    expect(orderFingerprint(cart, customer, pickup, '', { ...filled, rut: '77777777-7' })).toBe(withInvoice)
  })
})
