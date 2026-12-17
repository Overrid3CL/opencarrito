import { REGIONS, type FieldErrors, type InvoiceForm } from '@opencarrito/core'
import { useEffect } from 'preact/hooks'
import { es } from '../texts'
import type { ComunasState } from './DetailsView'
import { Field, inputA11y } from './Field'
import { Notice } from './Notice'

type Props = {
  invoice: InvoiceForm
  fieldErrors: FieldErrors
  /** Estado de la lista de comunas que comparte el paso Datos. */
  comunaList: ComunasState
  onRetryComunas: () => void
  onChange: (invoice: InvoiceForm) => void
}

/** El grupo «Tipo de documento» (Boleta o Factura) y, con «Factura», los seis campos de la empresa. */
export function InvoiceFields({ invoice, fieldErrors, comunaList, onRetryComunas, onChange }: Props) {
  const regionComunas =
    comunaList.status === 'ready'
      ? (comunaList.data.regions.find((item) => item.code === invoice.region)?.comunas ?? [])
      : []

  // Una comuna guardada de una visita anterior que no está en la lista de su región se descarta.
  useEffect(() => {
    if (!invoice.requested || comunaList.status !== 'ready' || !invoice.comuna) return
    if (!regionComunas.some((item) => item.name === invoice.comuna)) {
      onChange({ ...invoice, comuna: '' })
    }
  }, [comunaList.status, invoice.requested, invoice.region, invoice.comuna])

  const set = (patch: Partial<InvoiceForm>) => onChange({ ...invoice, ...patch })
  const text = (key: 'businessName' | 'rut' | 'activity' | 'line1') => (event: Event) =>
    set({ [key]: (event.target as HTMLInputElement).value })

  return (
    <>
      <fieldset class="oc-fieldset">
        <legend class="oc-label">{es.documentType}</legend>
        <label class="oc-radio">
          <input
            type="radio"
            name="document-type"
            value="receipt"
            checked={!invoice.requested}
            onChange={() => set({ requested: false })}
          />
          {es.receiptOption}
        </label>
        <label class="oc-radio">
          <input
            type="radio"
            name="document-type"
            value="invoice"
            checked={invoice.requested}
            onChange={() => set({ requested: true })}
          />
          {es.invoiceOption}
        </label>
      </fieldset>

      {invoice.requested ? (
        <fieldset class="oc-fieldset">
          <legend class="oc-label">{es.invoiceTitle}</legend>
          <Field id="invoice-business-name" label={es.businessName} error={fieldErrors['invoice.business_name']}>
            <input
              {...inputA11y('invoice-business-name', fieldErrors['invoice.business_name'])}
              class="oc-input"
              type="text"
              autocomplete="organization"
              value={invoice.businessName}
              onInput={text('businessName')}
            />
          </Field>
          <Field id="invoice-rut" label={es.invoiceRut} error={fieldErrors['invoice.rut']}>
            <input
              {...inputA11y('invoice-rut', fieldErrors['invoice.rut'])}
              class="oc-input"
              type="text"
              value={invoice.rut}
              onInput={text('rut')}
            />
          </Field>
          <Field id="invoice-activity" label={es.activity} error={fieldErrors['invoice.activity']}>
            <input
              {...inputA11y('invoice-activity', fieldErrors['invoice.activity'])}
              class="oc-input"
              type="text"
              value={invoice.activity}
              onInput={text('activity')}
            />
          </Field>
          <Field id="invoice-address-line1" label={es.addressLine1} error={fieldErrors['invoice.address.line1']}>
            <input
              {...inputA11y('invoice-address-line1', fieldErrors['invoice.address.line1'])}
              class="oc-input"
              type="text"
              value={invoice.line1}
              onInput={text('line1')}
            />
          </Field>
          <Field id="invoice-address-region" label={es.region} error={fieldErrors['invoice.address.region']}>
            <select
              {...inputA11y('invoice-address-region', fieldErrors['invoice.address.region'])}
              class="oc-input"
              value={invoice.region}
              // Cambiar la región vacía la comuna.
              onChange={(event) => set({ region: (event.target as HTMLSelectElement).value, comuna: '' })}
            >
              <option value="">{es.selectRegion}</option>
              {REGIONS.map((region) => (
                <option key={region.code} value={region.code}>
                  {region.name}
                </option>
              ))}
            </select>
          </Field>
          <Field id="invoice-address-comuna" label={es.comuna} error={fieldErrors['invoice.address.comuna']}>
            <select
              {...inputA11y('invoice-address-comuna', fieldErrors['invoice.address.comuna'])}
              class="oc-input"
              disabled={comunaList.status !== 'ready' || !invoice.region}
              value={invoice.comuna}
              onChange={(event) => set({ comuna: (event.target as HTMLSelectElement).value })}
            >
              <option value="">
                {comunaList.status === 'ready'
                  ? invoice.region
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
                <button type="button" class="oc-secondary" onClick={onRetryComunas}>
                  {es.retryComunas}
                </button>
              </>
            ) : null}
          </Field>
        </fieldset>
      ) : null}
    </>
  )
}
