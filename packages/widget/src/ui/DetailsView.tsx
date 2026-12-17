import {
  EMPTY_INVOICE,
  REGIONS,
  type Comunas,
  type Config,
  type Customer,
  type FieldErrors,
  type InvoiceForm,
  type Shipping,
} from '@opencarrito/core'
import { useEffect, useRef, useState } from 'preact/hooks'
import type { ComunasLoader } from '../comunas'
import { es } from '../texts'
import { Field, inputA11y } from './Field'
import { InvoiceFields } from './InvoiceFields'
import { Notice } from './Notice'

type Props = {
  config: Config
  customer: Customer
  shipping: Shipping
  fieldErrors: FieldErrors
  notice?: string | null
  titleRef?: { current: HTMLHeadingElement | null }
  comunas: ComunasLoader
  onCustomerChange: (customer: Customer) => void
  onShippingChange: (shipping: Shipping) => void
  /** Datos de factura; sin `onInvoiceChange` no se ofrece el selector «Tipo de documento». */
  invoice?: InvoiceForm
  onInvoiceChange?: (invoice: InvoiceForm) => void
  onContinue: () => void
  onBack: () => void
}

export type ComunasState = { status: 'idle' | 'loading' | 'error' } | { status: 'ready'; data: Comunas }

/** Pide la lista de comunas la primera vez que `enabled` es verdadero (hay campos de dirección). */
function useComunas(loader: ComunasLoader, enabled: boolean) {
  const [state, setState] = useState<ComunasState>(() => {
    const data = loader.loaded()
    return data ? { status: 'ready', data } : { status: 'idle' }
  })
  const [attempt, setAttempt] = useState(0)

  useEffect(() => {
    if (!enabled || (state.status === 'ready' && attempt === 0)) return
    let cancelled = false
    setState({ status: 'loading' })
    void loader.load().then((result) => {
      if (cancelled) return
      setState(result.ok ? { status: 'ready', data: result.data } : { status: 'error' })
    })
    return () => {
      cancelled = true
    }
    // `state` no entra en las dependencias: solo importa si ya había datos al montar.
  }, [loader, enabled, attempt])

  return { state, retry: () => setAttempt((n) => n + 1) }
}

export function DetailsView({
  config,
  customer,
  shipping,
  fieldErrors,
  notice,
  titleRef,
  comunas,
  onCustomerChange,
  onShippingChange,
  invoice = EMPTY_INVOICE,
  onInvoiceChange,
  onContinue,
  onBack,
}: Props) {
  const delivery = config.shipping.delivery.enabled
  const pickup = config.shipping.pickup.enabled
  const both = delivery && pickup
  const showAddress = shipping.method === 'delivery'
  const formRef = useRef<HTMLFormElement>(null)
  const showInvoice = config.invoice?.enabled === true && onInvoiceChange !== undefined
  // Con retiro la lista se pide al elegir «Factura».
  const { state: comunaList, retry: retryComunas } = useComunas(
    comunas,
    showAddress || (showInvoice && invoice.requested),
  )
  const region = shipping.method === 'delivery' ? shipping.region : ''
  const regionComunas =
    comunaList.status === 'ready'
      ? (comunaList.data.regions.find((item) => item.code === region)?.comunas ?? [])
      : []
  const savedComuna = shipping.method === 'delivery' ? shipping.comuna : ''

  // Una comuna guardada de una visita anterior que no está en la lista de su región se descarta.
  useEffect(() => {
    if (shipping.method !== 'delivery' || comunaList.status !== 'ready' || !shipping.comuna) return
    if (!regionComunas.some((item) => item.name === shipping.comuna)) {
      onShippingChange({ ...shipping, comuna: '' })
    }
  }, [comunaList.status, region, savedComuna])

  useEffect(() => {
    if (Object.keys(fieldErrors).length === 0) return
    const invalid = formRef.current?.querySelector<HTMLElement>('[aria-invalid="true"]')
    invalid?.focus()
  }, [fieldErrors])

  return (
    <div class="oc-view">
      <h2 class="oc-step-title" tabindex={-1} ref={titleRef}>
        {es.detailsTitle}
      </h2>
      {notice ? <Notice>{notice}</Notice> : null}

      <form
        ref={formRef}
        class="oc-form"
        noValidate
        onSubmit={(event) => {
          event.preventDefault()
          // Con despacho no se avanza sin la lista de comunas: sin ella la comuna no se puede elegir.
          if ((showAddress || (showInvoice && invoice.requested)) && comunaList.status !== 'ready') return
          onContinue()
        }}
      >
        <Field id="customer-email" label={es.email} error={fieldErrors['customer.email']}>
          <input
            {...inputA11y('customer-email', fieldErrors['customer.email'])}
            class="oc-input"
            type="email"
            name="email"
            autocomplete="email"
            inputMode="email"
            value={customer.email}
            onInput={(event) =>
              onCustomerChange({ ...customer, email: (event.target as HTMLInputElement).value })
            }
          />
        </Field>

        <Field id="customer-name" label={es.name} error={fieldErrors['customer.name']}>
          <input
            {...inputA11y('customer-name', fieldErrors['customer.name'])}
            class="oc-input"
            type="text"
            name="name"
            autocomplete="name"
            value={customer.name}
            onInput={(event) =>
              onCustomerChange({ ...customer, name: (event.target as HTMLInputElement).value })
            }
          />
        </Field>

        <Field id="customer-phone" label={es.phone} error={fieldErrors['customer.phone']}>
          <input
            {...inputA11y('customer-phone', fieldErrors['customer.phone'])}
            class="oc-input"
            type="tel"
            name="tel"
            autocomplete="tel"
            inputMode="tel"
            value={customer.phone}
            onInput={(event) =>
              onCustomerChange({ ...customer, phone: (event.target as HTMLInputElement).value })
            }
          />
        </Field>

        <Field id="customer-rut" label={es.rut} error={fieldErrors['customer.rut']}>
          <input
            {...inputA11y('customer-rut', fieldErrors['customer.rut'])}
            class="oc-input"
            type="text"
            name="rut"
            value={customer.rut}
            onInput={(event) =>
              onCustomerChange({ ...customer, rut: (event.target as HTMLInputElement).value })
            }
          />
        </Field>

        {both ? (
          <fieldset class="oc-fieldset">
            <legend class="oc-label">{es.shippingMethod}</legend>
            <label class="oc-radio">
              <input
                type="radio"
                name="shipping-method"
                checked={shipping.method === 'delivery'}
                onChange={() =>
                  onShippingChange({
                    method: 'delivery',
                    line1: shipping.method === 'delivery' ? shipping.line1 : '',
                    line2: shipping.method === 'delivery' ? shipping.line2 : '',
                    comuna: shipping.method === 'delivery' ? shipping.comuna : '',
                    region: shipping.method === 'delivery' ? shipping.region : '',
                  })
                }
              />
              {config.shipping.delivery.mode === 'zones' || config.shipping.delivery.cost === null
                ? es.deliveryByZone
                : es.deliveryOption(config.shipping.delivery.cost)}
            </label>
            <label class="oc-radio">
              <input
                type="radio"
                name="shipping-method"
                checked={shipping.method === 'pickup'}
                onChange={() => onShippingChange({ method: 'pickup' })}
              />
              {es.pickupOption}
            </label>
          </fieldset>
        ) : null}

        {showAddress ? (
          <>
            <Field
              id="shipping-address-line1"
              label={es.addressLine1}
              error={fieldErrors['shipping.address.line1']}
            >
              <input
                {...inputA11y('shipping-address-line1', fieldErrors['shipping.address.line1'])}
                class="oc-input"
                type="text"
                autocomplete="address-line1"
                value={shipping.method === 'delivery' ? shipping.line1 : ''}
                onInput={(event) => {
                  if (shipping.method !== 'delivery') return
                  onShippingChange({
                    ...shipping,
                    line1: (event.target as HTMLInputElement).value,
                  })
                }}
              />
            </Field>

            <Field
              id="shipping-address-line2"
              label={es.addressLine2}
              error={fieldErrors['shipping.address.line2']}
            >
              <input
                {...inputA11y('shipping-address-line2', fieldErrors['shipping.address.line2'])}
                class="oc-input"
                type="text"
                autocomplete="address-line2"
                value={shipping.method === 'delivery' ? shipping.line2 : ''}
                onInput={(event) => {
                  if (shipping.method !== 'delivery') return
                  onShippingChange({
                    ...shipping,
                    line2: (event.target as HTMLInputElement).value,
                  })
                }}
              />
            </Field>

            <Field
              id="shipping-address-region"
              label={es.region}
              error={fieldErrors['shipping.address.region']}
            >
              <select
                {...inputA11y('shipping-address-region', fieldErrors['shipping.address.region'])}
                class="oc-input"
                value={shipping.method === 'delivery' ? shipping.region : ''}
                onChange={(event) => {
                  if (shipping.method !== 'delivery') return
                  // Cambiar la región vacía la comuna.
                  onShippingChange({
                    ...shipping,
                    region: (event.target as HTMLSelectElement).value,
                    comuna: '',
                  })
                }}
              >
                <option value="">{es.selectRegion}</option>
                {REGIONS.map((region) => (
                  <option key={region.code} value={region.code}>
                    {region.name}
                  </option>
                ))}
              </select>
            </Field>
            <Field
              id="shipping-address-comuna"
              label={es.comuna}
              error={fieldErrors['shipping.address.comuna']}
            >
              <select
                {...inputA11y('shipping-address-comuna', fieldErrors['shipping.address.comuna'])}
                class="oc-input"
                autocomplete="address-level2"
                disabled={comunaList.status !== 'ready' || !region}
                value={savedComuna}
                onChange={(event) => {
                  if (shipping.method !== 'delivery') return
                  onShippingChange({
                    ...shipping,
                    comuna: (event.target as HTMLSelectElement).value,
                  })
                }}
              >
                <option value="">
                  {comunaList.status === 'ready'
                    ? region
                      ? es.selectComuna
                      : es.selectRegion
                    : comunaList.status === 'error'
                      ? es.selectComuna
                      : es.loadingComunas}
                </option>
                {regionComunas.map((item) => (
                  <option key={item.code} value={item.name}>
                    {item.name}
                  </option>
                ))}
              </select>
              {comunaList.status === 'error' ? (
                <>
                  <Notice>{es.comunasFailed}</Notice>
                  <button type="button" class="oc-secondary" onClick={retryComunas}>
                    {es.retryComunas}
                  </button>
                </>
              ) : null}
            </Field>
          </>
        ) : null}

        {shipping.method === 'pickup' && pickup ? (
          <p class="oc-pickup-instructions">
            <strong>{es.pickupInstructions}</strong>
            <br />
            {config.shipping.pickup.instructions}
          </p>
        ) : null}

        {showInvoice ? (
          <InvoiceFields
            invoice={invoice}
            fieldErrors={fieldErrors}
            comunaList={comunaList}
            onRetryComunas={retryComunas}
            onChange={onInvoiceChange}
          />
        ) : null}

        <div class="oc-actions">
          <button type="button" class="oc-secondary" onClick={onBack}>
            {es.back}
          </button>
          <button type="submit" class="oc-continue">
            {es.continue}
          </button>
        </div>
      </form>
    </div>
  )
}
