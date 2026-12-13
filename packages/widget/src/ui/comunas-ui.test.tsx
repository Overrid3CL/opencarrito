import type { Comunas, Shipping } from '@opencarrito/core'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/preact'
import { options } from 'preact'
import { useState } from 'preact/hooks'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createComunasLoader } from '../comunas'
import type { ApiResult } from '../http'
import { DetailsView } from './DetailsView'
import { chooseAddress, COMUNAS_FIXTURE } from './test-host'

options.debounceRendering = (callback) => callback()

const config = {
  store: { name: 'Tienda' },
  livemode: false,
  currency: 'CLP' as const,
  shipping: {
    delivery: { enabled: true, mode: 'flat', cost: 3990 },
    pickup: { enabled: false, instructions: '' },
  },
  gateways: [],
}

const okResult: ApiResult<Comunas> = { ok: true, status: 200, data: COMUNAS_FIXTURE }
const failure: ApiResult<Comunas> = { ok: false, error: { kind: 'network' } }

function Harness(props: {
  loader: ReturnType<typeof createComunasLoader>
  initial?: Partial<Extract<Shipping, { method: 'delivery' }>>
  onContinue?: () => void
}) {
  const [shipping, setShipping] = useState<Shipping>({
    method: 'delivery',
    line1: 'Av. 1',
    line2: '',
    comuna: '',
    region: '',
    ...props.initial,
  })
  return (
    <DetailsView
      config={config}
      customer={{ email: '', name: '', phone: '', rut: '' }}
      shipping={shipping}
      fieldErrors={{}}
      comunas={props.loader}
      onCustomerChange={() => {}}
      onShippingChange={setShipping}
      onContinue={props.onContinue ?? (() => {})}
      onBack={() => {}}
    />
  )
}

function optionNames(label: string): string[] {
  return [...(screen.getByLabelText(label) as HTMLSelectElement).options].map((o) => o.text)
}

describe('Selector de comuna en el checkout', () => {
  afterEach(() => cleanup())

  // Escenario «Elegir región y comuna».
  it('Elegir región y comuna', async () => {
    render(<Harness loader={createComunasLoader(async () => okResult)} />)
    await waitFor(() => expect(optionNames('Comuna')).toEqual(['Selecciona una región']))
    await chooseAddress('RM', 'Providencia')
    expect(optionNames('Comuna')).toEqual(['Selecciona una comuna', 'Ñuñoa', 'Providencia', 'Santiago'])
    expect((screen.getByLabelText('Comuna') as HTMLSelectElement).value).toBe('Providencia')
  })

  it('Mientras carga: selector deshabilitado con «Cargando comunas…»', async () => {
    let release!: (value: ApiResult<Comunas>) => void
    const pending = new Promise<ApiResult<Comunas>>((resolve) => {
      release = resolve
    })
    render(<Harness loader={createComunasLoader(() => pending)} />)
    const select = screen.getByLabelText('Comuna') as HTMLSelectElement
    expect(select.disabled).toBe(true)
    expect(optionNames('Comuna')).toEqual(['Cargando comunas…'])
    release(okResult)
    await waitFor(() => expect((screen.getByLabelText('Comuna') as HTMLSelectElement).disabled).toBe(true))
    fireEvent.change(screen.getByLabelText('Región'), { target: { value: 'VS' } })
    await waitFor(() => expect((screen.getByLabelText('Comuna') as HTMLSelectElement).disabled).toBe(false))
  })

  // Escenario «Cambiar de región».
  it('Cambiar de región vacía la comuna y ofrece las de la nueva región', async () => {
    render(<Harness loader={createComunasLoader(async () => okResult)} />)
    await chooseAddress('RM', 'Providencia')
    fireEvent.change(screen.getByLabelText('Región'), { target: { value: 'VS' } })
    await waitFor(() =>
      expect(optionNames('Comuna')).toEqual(['Selecciona una comuna', 'Valparaíso', 'Viña del Mar']),
    )
    expect((screen.getByLabelText('Comuna') as HTMLSelectElement).value).toBe('')
  })

  // Escenario «La lista no carga».
  it('La lista no carga: aviso, Reintentar y Continuar no avanza', async () => {
    const fetchComunas = vi
      .fn<() => Promise<ApiResult<Comunas>>>()
      .mockResolvedValueOnce(failure)
      .mockResolvedValueOnce(okResult)
    const onContinue = vi.fn()
    render(<Harness loader={createComunasLoader(fetchComunas)} onContinue={onContinue} />)
    await waitFor(() => screen.getByText('No pudimos cargar las comunas'))
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    expect(onContinue).not.toHaveBeenCalled()

    fireEvent.click(screen.getByRole('button', { name: 'Reintentar' }))
    await waitFor(() => expect(screen.queryByText('No pudimos cargar las comunas')).toBeNull())
    expect(fetchComunas).toHaveBeenCalledTimes(2)
    await chooseAddress('RM', 'Ñuñoa')
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    expect(onContinue).toHaveBeenCalledTimes(1)
  })

  it('Una comuna guardada que no está en la lista de su región se descarta', async () => {
    render(
      <Harness
        loader={createComunasLoader(async () => okResult)}
        initial={{ region: 'RM', comuna: 'Stgo Centro' }}
      />,
    )
    await waitFor(() => expect(optionNames('Comuna')).toContain('Providencia'))
    expect((screen.getByLabelText('Comuna') as HTMLSelectElement).value).toBe('')
  })

  it('Una comuna guardada válida se conserva', async () => {
    render(
      <Harness
        loader={createComunasLoader(async () => okResult)}
        initial={{ region: 'RM', comuna: 'Providencia' }}
      />,
    )
    await waitFor(() => expect(optionNames('Comuna')).toContain('Providencia'))
    expect((screen.getByLabelText('Comuna') as HTMLSelectElement).value).toBe('Providencia')
  })
})
