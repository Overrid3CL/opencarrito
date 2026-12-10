import type { Config } from '@opencarrito/core'
import { cleanup, fireEvent, render, screen } from '@testing-library/preact'
import { options } from 'preact'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { DetailsView } from './DetailsView'

options.debounceRendering = (callback) => callback()

const configBoth: Config = {
  store: { name: 'Tienda' },
  livemode: false,
  currency: 'CLP',
  shipping: {
    delivery: { enabled: true, cost: 3990 },
    pickup: { enabled: true, instructions: 'Retiro en calle 1' },
  },
  gateways: [{ id: 'fake', label: 'Fake' }],
}

const configDeliveryOnly: Config = {
  ...configBoth,
  shipping: {
    delivery: { enabled: true, cost: 3990 },
    pickup: { enabled: false, instructions: '' },
  },
}

const emptyCustomer = { email: '', name: '', phone: '', rut: '' }
const deliveryShipping = {
  method: 'delivery' as const,
  line1: '',
  line2: '',
  comuna: '',
  region: '',
}

describe('DetailsView', () => {
  afterEach(() => cleanup())

  it('Solo despacho', () => {
    render(
      <DetailsView
        config={configDeliveryOnly}
        customer={emptyCustomer}
        shipping={deliveryShipping}
        fieldErrors={{}}
        onCustomerChange={() => {}}
        onShippingChange={() => {}}
        onContinue={() => {}}
        onBack={() => {}}
      />,
    )
    expect(screen.queryByText(/Despacho a domicilio/)).toBeNull()
    expect(screen.queryByText(/Retiro en tienda/)).toBeNull()
    expect(screen.getByLabelText('Dirección')).toBeTruthy()
  })

  it('Despacho y retiro', () => {
    render(
      <DetailsView
        config={configBoth}
        customer={emptyCustomer}
        shipping={deliveryShipping}
        fieldErrors={{}}
        onCustomerChange={() => {}}
        onShippingChange={() => {}}
        onContinue={() => {}}
        onBack={() => {}}
      />,
    )
    expect(screen.getByText('Despacho a domicilio ($3.990)')).toBeTruthy()
    expect(screen.getByText('Retiro en tienda (gratis)')).toBeTruthy()
  })

  it('Campos obligatorios vacíos', () => {
    const onContinue = vi.fn()
    const { rerender } = render(
      <DetailsView
        config={configBoth}
        customer={emptyCustomer}
        shipping={{ method: 'pickup' }}
        fieldErrors={{}}
        onCustomerChange={() => {}}
        onShippingChange={() => {}}
        onContinue={onContinue}
        onBack={() => {}}
      />,
    )
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    expect(onContinue).toHaveBeenCalled()
    rerender(
      <DetailsView
        config={configBoth}
        customer={emptyCustomer}
        shipping={{ method: 'pickup' }}
        fieldErrors={{
          'customer.email': 'El correo es obligatorio',
          'customer.name': 'El nombre es obligatorio',
        }}
        onCustomerChange={() => {}}
        onShippingChange={() => {}}
        onContinue={onContinue}
        onBack={() => {}}
      />,
    )
    expect(screen.getByText('El correo es obligatorio')).toBeTruthy()
    expect(screen.getByText('El nombre es obligatorio')).toBeTruthy()
  })

  it('RUT inválido', () => {
    render(
      <DetailsView
        config={configBoth}
        customer={{ ...emptyCustomer, email: 'a@b.c', name: 'Ana', rut: '12.345.678-9' }}
        shipping={{ method: 'pickup' }}
        fieldErrors={{ 'customer.rut': 'El RUT no es válido' }}
        onCustomerChange={() => {}}
        onShippingChange={() => {}}
        onContinue={() => {}}
        onBack={() => {}}
      />,
    )
    expect(screen.getByText('El RUT no es válido')).toBeTruthy()
  })

  it('Retiro en tienda', () => {
    render(
      <DetailsView
        config={configBoth}
        customer={emptyCustomer}
        shipping={{ method: 'pickup' }}
        fieldErrors={{}}
        onCustomerChange={() => {}}
        onShippingChange={() => {}}
        onContinue={() => {}}
        onBack={() => {}}
      />,
    )
    expect(screen.queryByLabelText('Dirección')).toBeNull()
    expect(screen.getByText('Retiro en calle 1')).toBeTruthy()
  })
})
