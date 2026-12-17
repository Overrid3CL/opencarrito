import type { InvoiceRequest, Region } from './api-types'
import { isRegionCode } from './regions'
import { normalizeRut } from './rut'

/**
 * Lo que el comprador escribe en los datos de factura. `requested` es «Factura» elegida (`false`
 * es «Boleta»): los demás campos se conservan al elegir «Boleta», pero solo viajan con «Factura».
 */
export type InvoiceForm = {
  requested: boolean
  businessName: string
  rut: string
  activity: string
  line1: string
  region: string
  comuna: string
}

export const EMPTY_INVOICE: InvoiceForm = {
  requested: false,
  businessName: '',
  rut: '',
  activity: '',
  line1: '',
  region: '',
  comuna: '',
}

/** Las mismas reglas que el servidor; las claves son las rutas de `error.fields`. Con «Boleta» elegida no hay errores. */
export function validateInvoice(invoice: InvoiceForm): Record<string, string> {
  const errors: Record<string, string> = {}
  if (!invoice.requested) return errors

  const name = invoice.businessName.trim()
  if (!name) errors['invoice.business_name'] = 'La razón social es obligatoria'
  else if (name.length > 200) errors['invoice.business_name'] = 'La razón social es demasiado larga'

  if (invoice.rut.trim() === '') errors['invoice.rut'] = 'El RUT de la empresa es obligatorio'
  else if (normalizeRut(invoice.rut) === null) errors['invoice.rut'] = 'El RUT no es válido'

  const activity = invoice.activity.trim()
  if (!activity) errors['invoice.activity'] = 'El giro es obligatorio'
  else if (activity.length > 100) errors['invoice.activity'] = 'El giro es demasiado largo'

  const line1 = invoice.line1.trim()
  if (!line1) errors['invoice.address.line1'] = 'La dirección es obligatoria'
  else if (line1.length > 200) errors['invoice.address.line1'] = 'La dirección es demasiado larga'

  if (!isRegionCode(invoice.region)) errors['invoice.address.region'] = 'La región no es válida'

  const comuna = invoice.comuna.trim()
  if (!comuna) errors['invoice.address.comuna'] = 'La comuna es obligatoria'
  else if (comuna.length > 80) errors['invoice.address.comuna'] = 'La comuna es demasiado larga'

  return errors
}

/** El objeto `invoice` de la petición, o `undefined` con «Boleta» elegida. */
export function invoiceRequest(invoice: InvoiceForm | undefined): InvoiceRequest | undefined {
  if (!invoice?.requested) return undefined
  return {
    business_name: invoice.businessName.trim(),
    rut: normalizeRut(invoice.rut) ?? invoice.rut.trim(),
    activity: invoice.activity.trim(),
    address: {
      line1: invoice.line1.trim(),
      comuna: invoice.comuna.trim(),
      region: invoice.region as Region,
    },
  }
}
