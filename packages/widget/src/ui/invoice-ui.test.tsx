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

function documentType() {
  return within(screen.getByRole('group', { name: 'Tipo de documento' }))
}

function choose(option: 'Boleta' | 'Factura') {
  fireEvent.click(documentType().getByRole('radio', { name: option }))
}

describe('Boleta o factura en el paso Datos', () => {
  afterEach(() => cleanup())

  // Escenario «Tienda sin factura».
  it('Tienda sin factura: no aparece «Tipo de documento», «Boleta» ni «Factura»', () => {
    render(<Harness invoiceEnabled={false} />)
    expect(screen.queryByRole('group', { name: 'Tipo de documento' })).toBeNull()
    expect(screen.queryByText('Tipo de documento')).toBeNull()
    expect(screen.queryByText('Boleta')).toBeNull()
    expect(screen.queryByText('Factura')).toBeNull()
    expect(screen.queryByRole('radio', { name: 'Boleta' })).toBeNull()
    expect(screen.queryByRole('radio', { name: 'Factura' })).toBeNull()
  })

  // Escenario «Boleta por defecto».
  it('Boleta por defecto: «Boleta» elegida y sin campos de factura', () => {
    render(<Harness />)
    expect((documentType().getByRole('radio', { name: 'Boleta' }) as HTMLInputElement).checked).toBe(true)
    expect((documentType().getByRole('radio', { name: 'Factura' }) as HTMLInputElement).checked).toBe(false)
    expect(screen.queryByRole('group', { name: 'Datos de factura' })).toBeNull()
    expect(screen.queryByLabelText('Razón social')).toBeNull()
  })

  // Escenario «Grupo con nombre».
  it('Grupo con nombre: grupo «Tipo de documento» con dos botones de opción y uno solo elegido', () => {
    render(<Harness />)
    const radios = documentType().getAllByRole('radio') as HTMLInputElement[]
    expect(radios.map((radio) => radio.labels?.[0]?.textContent?.trim())).toEqual(['Boleta', 'Factura'])
    expect(radios.filter((radio) => radio.checked)).toHaveLength(1)
    expect(new Set(radios.map((radio) => radio.name)).size).toBe(1)
    choose('Factura')
    expect(radios.filter((radio) => radio.checked).map((radio) => radio.value)).toEqual(['invoice'])
  })

  // Escenario «Elegir Factura».
  it('Elegir Factura muestra los seis campos con su etiqueta; volver a Boleta los oculta', () => {
    render(<Harness />)
    expect(screen.queryByRole('group', { name: 'Datos de factura' })).toBeNull()
    choose('Factura')
    const group = invoiceGroup()
    for (const label of ['Razón social', 'RUT de la empresa', 'Giro', 'Dirección', 'Región', 'Comuna']) {
      expect(group.getByLabelText(label)).toBeTruthy()
    }
    choose('Boleta')
    expect(screen.queryByRole('group', { name: 'Datos de factura' })).toBeNull()
  })

  // Escenario «Campos incompletos»: error en cada campo y foco en el primero inválido.
  it('Campos incompletos: no continúa, marca los campos y enfoca el primero', async () => {
    let continued = false
    render(
      <Harness
        initialInvoice={{ ...EMPTY_INVOICE, businessName: 'Andes SpA', line1: 'Av. 1', region: 'RM', comuna: 'Providencia' }}
        onContinue={() => {
          continued = true
        }}
      />,
    )
    choose('Factura')
    await waitFor(() => expect((invoiceGroup().getByLabelText('Comuna') as HTMLSelectElement).disabled).toBe(false))
    fireEvent.input(invoiceGroup().getByLabelText('RUT de la empresa'), { target: { value: '76.543.210-0' } })
    fireEvent.submit(screen.getByRole('button', { name: /continuar/i }).closest('form') as HTMLFormElement)
    expect(continued).toBe(false)
    // El RUT va antes que el Giro en el formulario: el foco cae en el RUT.
    await waitFor(() => expect(document.activeElement).toBe(invoiceGroup().getByLabelText('RUT de la empresa')))
    expect(invoiceGroup().getByLabelText('RUT de la empresa').getAttribute('aria-invalid')).toBe('true')
    expect(invoiceGroup().getByLabelText('Giro').getAttribute('aria-invalid')).toBe('true')
  })

  // Escenarios «Enviar con factura» y «Con retiro en tienda»: pide la lista de comunas al elegir «Factura».
  it('Con retiro en tienda, elegir Factura carga las comunas y permite continuar con datos completos', async () => {
    let sent: InvoiceForm | null = null
    let loads = 0
    const loader = createComunasLoader(async () => {
      loads += 1
      return okResult
    })
    render(<Harness loader={loader} onContinue={(invoice) => (sent = invoice)} />)
    expect(loads).toBe(0)
    choose('Factura')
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

  // Escenario «Volver a Factura conserva lo escrito».
  it('Volver a Factura conserva lo escrito en los seis campos', async () => {
    render(<Harness />)
    choose('Factura')
    await waitFor(() => expect((invoiceGroup().getByLabelText('Región') as HTMLSelectElement).disabled).toBe(false))
    const group = invoiceGroup()
    fireEvent.input(group.getByLabelText('Razón social'), { target: { value: 'Andes SpA' } })
    fireEvent.input(group.getByLabelText('RUT de la empresa'), { target: { value: '76.543.210-3' } })
    fireEvent.input(group.getByLabelText('Giro'), { target: { value: 'Comercio' } })
    fireEvent.input(group.getByLabelText('Dirección'), { target: { value: 'Av. 1' } })
    fireEvent.change(group.getByLabelText('Región'), { target: { value: 'RM' } })
    await waitFor(() => expect((invoiceGroup().getByLabelText('Comuna') as HTMLSelectElement).disabled).toBe(false))
    fireEvent.change(invoiceGroup().getByLabelText('Comuna'), { target: { value: 'Providencia' } })

    choose('Boleta')
    expect(screen.queryByRole('group', { name: 'Datos de factura' })).toBeNull()
    choose('Factura')

    const again = invoiceGroup()
    const value = (label: string) => (again.getByLabelText(label) as HTMLInputElement | HTMLSelectElement).value
    expect(value('Razón social')).toBe('Andes SpA')
    expect(value('RUT de la empresa')).toBe('76.543.210-3')
    expect(value('Giro')).toBe('Comercio')
    expect(value('Dirección')).toBe('Av. 1')
    expect(value('Región')).toBe('RM')
    await waitFor(() => expect(value('Comuna')).toBe('Providencia'))
  })

  // Escenario «Volver a Boleta»: lo que continúa no pide factura aunque haya datos escritos.
  it('Volver a Boleta: continúa sin pedir factura aunque los datos estén escritos', () => {
    let sent: InvoiceForm | null = null
    const filled: InvoiceForm = {
      requested: true,
      businessName: 'Andes SpA',
      rut: '76.543.210-3',
      activity: 'Comercio',
      line1: 'Av. 1',
      region: 'RM',
      comuna: 'Providencia',
    }
    render(<Harness initialInvoice={filled} onContinue={(invoice) => (sent = invoice)} />)
    expect((documentType().getByRole('radio', { name: 'Factura' }) as HTMLInputElement).checked).toBe(true)
    choose('Boleta')
    fireEvent.submit(screen.getByRole('button', { name: /continuar/i }).closest('form') as HTMLFormElement)
    expect(sent).toEqual({ ...filled, requested: false })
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
