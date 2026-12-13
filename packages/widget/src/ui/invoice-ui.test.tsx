import { EMPTY_INVOICE, validateCheckout, type Comunas, type FieldErrors, type InvoiceForm, type Shipping } from '@opencarrito/core'
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/preact'
import { options } from 'preact'
import { useState } from 'preact/hooks'
import { afterEach, describe, expect, it } from 'vitest'
import { createComunasLoader } from '../comunas'
import type { ApiResult } from '../http'
import { DetailsView } from './DetailsView'
import { COMUNAS_FIXTURE } from './test-host'

options.debounceRendering = (callback) => callback()

const baseConfig = {
  store: { name: 'Tienda' },
  livemode: false,
  currency: 'CLP' as const,
  shipping: {
    delivery: { enabled: true, mode: 'flat', cost: 3990 },
    pickup: { enabled: true, instructions: 'Retiro en tienda' },
  },
  gateways: [],
}
const okResult: ApiResult<Comunas> = { ok: true, status: 200, data: COMUNAS_FIXTURE }

function Harness(props: {
  invoiceEnabled?: boolean
  shipping?: Shipping
  initialInvoice?: InvoiceForm
  onContinue?: (invoice: InvoiceForm) => void
  loader?: ReturnType<typeof createComunasLoader>
}) {
  const [invoice, setInvoice] = useState<InvoiceForm>(props.initialInvoice ?? EMPTY_INVOICE)
  const [errors, setErrors] = useState<FieldErrors>({})
  const shipping: Shipping = props.shipping ?? { method: 'pickup' }
  const customer = { email: 'a@b.cl', name: 'Ana', phone: '', rut: '' }
  return (
    <DetailsView
      config={{ ...baseConfig, ...(props.invoiceEnabled === false ? {} : { invoice: { enabled: true } }) }}
      customer={customer}
      shipping={shipping}
      fieldErrors={errors}
      comunas={props.loader ?? createComunasLoader(async () => okResult)}
      onCustomerChange={() => {}}
      onShippingChange={() => {}}
      invoice={invoice}
      onInvoiceChange={setInvoice}
      onContinue={() => {
        const found = validateCheckout(customer, shipping, invoice)
        setErrors(found)
        if (Object.keys(found).length === 0) props.onContinue?.(invoice)
      }}
      onBack={() => {}}
    />
  )
}

function invoiceGroup() {
  return within(screen.getByRole('group', { name: 'Datos de factura' }))
}

describe('Factura en el paso Datos', () => {
  afterEach(() => cleanup())

  // Escenario «Tienda sin factura».
  it('Tienda sin factura: no aparece la casilla', () => {
    render(<Harness invoiceEnabled={false} />)
    expect(screen.queryByLabelText('Necesito factura')).toBeNull()
  })

  // Escenario «Marcar la casilla».
  it('Marcar la casilla muestra los seis campos; desmarcar los oculta', () => {
    render(<Harness />)
    expect(screen.queryByRole('group', { name: 'Datos de factura' })).toBeNull()
    fireEvent.click(screen.getByLabelText('Necesito factura'))
    const group = invoiceGroup()
    for (const label of ['Razón social', 'RUT de la empresa', 'Giro', 'Dirección', 'Región', 'Comuna']) {
      expect(group.getByLabelText(label)).toBeTruthy()
    }
    fireEvent.click(screen.getByLabelText('Necesito factura'))
    expect(screen.queryByRole('group', { name: 'Datos de factura' })).toBeNull()
  })

  // Escenario «Campos incompletos»: error en cada campo y foco en el primero inválido.
  it('Campos incompletos: no continúa, marca los campos y enfoca el primero', async () => {
    let continued = false
    render(
      <Harness
        initialInvoice={{ ...EMPTY_INVOICE, requested: true, businessName: 'Andes SpA', line1: 'Av. 1', region: 'RM', comuna: 'Providencia' }}
        onContinue={() => {
          continued = true
        }}
      />,
    )
    await waitFor(() => expect((invoiceGroup().getByLabelText('Comuna') as HTMLSelectElement).disabled).toBe(false))
    fireEvent.submit(screen.getByRole('button', { name: /continuar/i }).closest('form') as HTMLFormElement)
    expect(continued).toBe(false)
    // El RUT va antes que el Giro en el formulario: el foco cae en el RUT.
    await waitFor(() => expect(document.activeElement).toBe(invoiceGroup().getByLabelText('RUT de la empresa')))
    expect(invoiceGroup().getByLabelText('RUT de la empresa').getAttribute('aria-invalid')).toBe('true')
    expect(invoiceGroup().getByLabelText('Giro').getAttribute('aria-invalid')).toBe('true')
  })

  // Escenario «Enviar con factura», con retiro en tienda: pide la lista de comunas al marcar.
  it('Con retiro en tienda, marcar la casilla carga las comunas y permite continuar con datos completos', async () => {
    let sent: InvoiceForm | null = null
    let loads = 0
    const loader = createComunasLoader(async () => {
      loads += 1
      return okResult
    })
    render(<Harness loader={loader} onContinue={(invoice) => (sent = invoice)} />)
    expect(loads).toBe(0)
    fireEvent.click(screen.getByLabelText('Necesito factura'))
    await waitFor(() => expect(loads).toBe(1))
    const group = invoiceGroup()
    fireEvent.input(group.getByLabelText('Razón social'), { target: { value: 'Andes SpA' } })
    fireEvent.input(group.getByLabelText('RUT de la empresa'), { target: { value: '76.543.210-3' } })
    fireEvent.input(group.getByLabelText('Giro'), { target: { value: 'Comercio' } })
    fireEvent.input(group.getByLabelText('Dirección'), { target: { value: 'Av. 1' } })
    fireEvent.change(group.getByLabelText('Región'), { target: { value: 'RM' } })
    await waitFor(() => {
      const comuna = group.getByLabelText('Comuna') as HTMLSelectElement
      if (comuna.disabled || comuna.options.length < 2) throw new Error('aún no')
    })
    fireEvent.change(group.getByLabelText('Comuna'), { target: { value: 'Providencia' } })
    fireEvent.submit(screen.getByRole('button', { name: /continuar/i }).closest('form') as HTMLFormElement)
    expect(sent).toMatchObject({ requested: true, businessName: 'Andes SpA', comuna: 'Providencia', region: 'RM' })
  })

  it('Cambiar la región vacía la comuna elegida', async () => {
    render(<Harness initialInvoice={{ ...EMPTY_INVOICE, requested: true, region: 'RM', comuna: 'Providencia' }} />)
    await waitFor(() => expect((invoiceGroup().getByLabelText('Comuna') as HTMLSelectElement).value).toBe('Providencia'))
    fireEvent.change(invoiceGroup().getByLabelText('Región'), { target: { value: 'VS' } })
    expect((invoiceGroup().getByLabelText('Comuna') as HTMLSelectElement).value).toBe('')
  })

  it('Una comuna guardada que ya no está en la lista de su región se descarta', async () => {
    render(<Harness initialInvoice={{ ...EMPTY_INVOICE, requested: true, region: 'RM', comuna: 'Villa Fantasma' }} />)
    await waitFor(() => expect((invoiceGroup().getByLabelText('Comuna') as HTMLSelectElement).disabled).toBe(false))
    expect((invoiceGroup().getByLabelText('Comuna') as HTMLSelectElement).value).toBe('')
  })
})
