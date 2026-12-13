import type { Config } from '@opencarrito/core'
import { cleanup, fireEvent, render, screen } from '@testing-library/preact'
import { options } from 'preact'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createComunasLoader } from '../comunas'
import { DetailsView } from './DetailsView'
import { COMUNAS_FIXTURE } from './test-host'

options.debounceRendering = (callback) => callback()

const configBoth: Config = {
  store: { name: 'Tienda' },
  livemode: false,
  currency: 'CLP',
  shipping: {
    delivery: { enabled: true, mode: 'flat', cost: 3990 },
    pickup: { enabled: true, instructions: 'Retiro en calle 1' },
  },
  gateways: [{ id: 'fake', label: 'Fake' }],
}

const configDeliveryOnly: Config = {
  ...configBoth,
  shipping: {
    delivery: { enabled: true, mode: 'flat', cost: 3990 },
    pickup: { enabled: false, instructions: '' },
  },
}

const comunas = createComunasLoader(async () => ({ ok: true, status: 200, data: COMUNAS_FIXTURE }))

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
        comunas={comunas}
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
        comunas={comunas}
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
    const host = document.createElement('div')
    document.body.appendChild(host)
    const shadow = host.attachShadow({ mode: 'open' })
    const mount = document.createElement('div')
    shadow.appendChild(mount)

    const onContinue = vi.fn()
    const view = render(
      <DetailsView
        config={configBoth}
        customer={emptyCustomer}
        shipping={{ method: 'pickup' }}
        comunas={comunas}
        fieldErrors={{}}
        onCustomerChange={() => {}}
        onShippingChange={() => {}}
        onContinue={onContinue}
        onBack={() => {}}
      />,
      { container: mount },
    )
    fireEvent.click(view.getByRole('button', { name: 'Continuar' }))
    expect(onContinue).toHaveBeenCalled()
    view.rerender(
      <DetailsView
        config={configBoth}
        customer={emptyCustomer}
        shipping={{ method: 'pickup' }}
        comunas={comunas}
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
    expect(view.getByText('El correo es obligatorio')).toBeTruthy()
    expect(view.getByText('El nombre es obligatorio')).toBeTruthy()
    const email = shadow.querySelector('#customer-email') as HTMLInputElement
    expect(email.getAttribute('aria-invalid')).toBe('true')
    expect(shadow.activeElement).toBe(email)
    expect(document.activeElement).toBe(host)
  })

  it('Teléfono y RUT son opcionales en la etiqueta', () => {
    render(
      <DetailsView
        config={configBoth}
        customer={emptyCustomer}
        shipping={{ method: 'pickup' }}
        comunas={comunas}
        fieldErrors={{}}
        onCustomerChange={() => {}}
        onShippingChange={() => {}}
        onContinue={() => {}}
        onBack={() => {}}
      />,
    )
    expect(screen.getByLabelText('Teléfono (opcional)')).toBeTruthy()
    expect(screen.getByLabelText('RUT (opcional)')).toBeTruthy()
  })

  it('RUT inválido', () => {
    render(
      <DetailsView
        config={configBoth}
        customer={{ ...emptyCustomer, email: 'a@b.c', name: 'Ana', rut: '12.345.678-9' }}
        shipping={{ method: 'pickup' }}
        comunas={comunas}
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
        comunas={comunas}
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

  it('Etiqueta del método con despacho por zonas', () => {
    const zones: Config = {
      ...configBoth,
      shipping: {
        delivery: { enabled: true, mode: 'zones', cost: null },
        pickup: { enabled: true, instructions: '' },
      },
    }
    render(
      <DetailsView
        config={zones}
        customer={emptyCustomer}
        shipping={deliveryShipping}
        comunas={comunas}
        fieldErrors={{}}
        onCustomerChange={() => {}}
        onShippingChange={() => {}}
        onContinue={() => {}}
        onBack={() => {}}
      />,
    )
    expect(screen.getByText('Despacho a domicilio (se calcula según tu comuna)')).toBeTruthy()
    expect(screen.getByText('Retiro en tienda (gratis)')).toBeTruthy()
    expect(screen.queryByText(/\$3\.990/)).toBeNull()
  })

  it('Etiqueta del método con costo fijo no cambia', () => {
    render(
      <DetailsView
        config={configBoth}
        customer={emptyCustomer}
        shipping={deliveryShipping}
        comunas={comunas}
        fieldErrors={{}}
        onCustomerChange={() => {}}
        onShippingChange={() => {}}
        onContinue={() => {}}
        onBack={() => {}}
      />,
    )
    expect(screen.getByText('Despacho a domicilio ($3.990)')).toBeTruthy()
  })

  it('El motivo de una comuna sin despacho se ve bajo la comuna', () => {
    render(
      <DetailsView
        config={configBoth}
        customer={emptyCustomer}
        shipping={{ ...deliveryShipping, region: 'RM', comuna: 'Ñuñoa' }}
        comunas={comunas}
        fieldErrors={{ 'shipping.address.comuna': 'No hacemos despacho a esta comuna' }}
        onCustomerChange={() => {}}
        onShippingChange={() => {}}
        onContinue={() => {}}
        onBack={() => {}}
      />,
    )
    expect(screen.getByText('No hacemos despacho a esta comuna')).toBeTruthy()
  })
})
