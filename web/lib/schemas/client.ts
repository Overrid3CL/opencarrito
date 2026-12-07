import { z } from 'zod'
import type { ClientDetailDTO } from '@/pages/Clients/client-mappers'

const optionalTaxIdSchema = z
  .string()
  .trim()
  .max(64, 'Máximo 64 caracteres')
  .optional()
  .or(z.literal(''))

const addressSchema = z.object({
  street_1: z.string().optional(),
  street_2: z.string().optional(),
  city: z.string().optional(),
  province: z.string().optional(),
  postal_code: z.string().optional(),
  country: z
    .string()
    .optional()
    .refine((v) => !v || /^[A-Z]{2}$/.test(v), 'Use código ISO de 2 letras (ej. US)'),
})

export const locationSchema = z.object({
  id: z.string().optional(),
  name: z.string().min(1, 'Nombre obligatorio'),
  service_address: addressSchema,
  tax_rate_id: z.string().optional(),
  billing_same_as_service: z.boolean(),
  billing_address: addressSchema.optional(),
  access_notes: z.string().optional(),
  internal_notes: z.string().optional(),
  custom_data: z.string().optional(),
})

const contactSchema = z.object({
  id: z.string().optional(),
  client_location_id: z.string().optional(),
  name: z.string().optional(),
  role: z.string().optional(),
  email: z.string().optional(),
  phone: z.string().optional(),
  is_billing_contact: z.boolean().optional(),
  custom_data: z.string().optional(),
})

function countBillingContacts(data: {
  primary_contact_is_billing?: boolean
  contacts: { is_billing_contact?: boolean }[]
}): number {
  let n = data.primary_contact_is_billing ? 1 : 0
  n += data.contacts.filter((c) => c.is_billing_contact).length
  return n
}

export const clientBundleSchema = z
  .object({
    client_type: z.enum(['persona_natural', 'empresa']),
    name: z.string().min(1, 'Nombre obligatorio'),
    legal_name: z.string().optional(),
    tax_id: optionalTaxIdSchema,
    primary_address: addressSchema,
    internal_notes: z.string().optional(),
    source_id: z.string().optional(),
    primary_contact_name: z.string().optional(),
    primary_contact_phone: z.string().optional(),
    primary_contact_email: z.union([z.literal(''), z.string().email('Correo inválido')]).optional(),
    primary_contact_role: z.string().optional(),
    primary_contact_is_billing: z.boolean().optional(),
    custom_data: z.string().optional(),
    locations: z.array(locationSchema),
    contacts: z.array(contactSchema),
  })
  .superRefine((data, ctx) => {
    if (data.client_type === 'empresa' && (data.tax_id?.trim() ?? '') === '') {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        message: 'El identificador fiscal es obligatorio para empresas',
        path: ['tax_id'],
      })
    }
    const hasPrimary =
      (data.primary_contact_phone?.trim() ?? '') !== '' ||
      (data.primary_contact_email?.trim() ?? '') !== ''
    const hasExtra = data.contacts.some(
      (c) =>
        (c.name?.trim() ?? '') !== '' &&
        ((c.phone?.trim() ?? '') !== '' || (c.email?.trim() ?? '') !== '')
    )
    if (!hasPrimary && !hasExtra) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        message: 'Indica teléfono o correo en el contacto principal o en un contacto adicional',
        path: ['primary_contact_phone'],
      })
    }
    if (countBillingContacts(data) > 1) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        message: 'Solo un contacto de facturación',
        path: ['contacts'],
      })
    }
  })

export type ClientBundleValues = z.infer<typeof clientBundleSchema>

/** Para persona natural, el contacto principal comparte el nombre del cliente. */
export function applyPersonaPrimaryContact(values: ClientBundleValues): ClientBundleValues {
  if (values.client_type !== 'persona_natural') return values
  return {
    ...values,
    primary_contact_name: values.name.trim(),
    primary_contact_role: '',
  }
}
export type LocationFormValues = z.infer<typeof locationSchema>
export type ContactFormValues = z.infer<typeof contactSchema>

export const primaryContactSchema = z
  .object({
    primary_contact_name: z.string().optional(),
    primary_contact_phone: z.string().optional(),
    primary_contact_email: z
      .union([z.literal(''), z.string().email('Correo inválido')])
      .optional(),
    primary_contact_role: z.string().optional(),
    primary_contact_is_billing: z.boolean().optional(),
  })
  .superRefine((data, ctx) => {
    const hasPrimary =
      (data.primary_contact_phone?.trim() ?? '') !== '' ||
      (data.primary_contact_email?.trim() ?? '') !== ''
    if (!hasPrimary) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        message: 'Indica al menos teléfono o correo',
        path: ['primary_contact_phone'],
      })
    }
  })

export type PrimaryContactFormValues = z.infer<typeof primaryContactSchema>

export const additionalContactSchema = z
  .object({
    id: z.string().optional(),
    client_location_id: z.string().optional(),
    name: z.string().min(1, 'Nombre obligatorio'),
    role: z.string().optional(),
    phone: z.string().optional(),
    email: z.union([z.literal(''), z.string().email('Correo inválido')]).optional(),
    is_billing_contact: z.boolean().optional(),
    custom_data: z.string().optional(),
  })
  .superRefine((data, ctx) => {
    const hasChannel =
      (data.phone?.trim() ?? '') !== '' || (data.email?.trim() ?? '') !== ''
    if (!hasChannel) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        message: 'Indica al menos teléfono o correo',
        path: ['phone'],
      })
    }
  })

export type AdditionalContactFormValues = z.infer<typeof additionalContactSchema>

export function emptyAdditionalContact(): AdditionalContactFormValues {
  return {
    name: '',
    role: '',
    phone: '',
    email: '',
    is_billing_contact: false,
    custom_data: '{}',
  }
}

export function emptyLocation(): LocationFormValues {
  return {
    name: '',
    service_address: { ...emptyAddress },
    billing_same_as_service: true,
    billing_address: { ...emptyAddress },
    custom_data: '{}',
  }
}

export const emptyAddress = {
  street_1: '',
  street_2: '',
  city: '',
  province: '',
  postal_code: '',
  country: 'US',
}

export function emptyClientBundle(): ClientBundleValues {
  return {
    client_type: 'persona_natural',
    name: '',
    legal_name: '',
    tax_id: '',
    primary_address: { ...emptyAddress },
    internal_notes: '',
    source_id: '',
    primary_contact_name: '',
    primary_contact_phone: '',
    primary_contact_email: '',
    primary_contact_role: '',
    primary_contact_is_billing: false,
    custom_data: '{}',
    locations: [],
    contacts: [],
  }
}

const streetRequiredSchema = addressSchema.superRefine((addr, ctx) => {
  if ((addr.street_1?.trim() ?? '') === '') {
    ctx.addIssue({ code: z.ZodIssueCode.custom, message: 'Calle obligatoria', path: ['street_1'] })
  }
})

export const clientQuickSchema = z
  .object({
    client_type: z.enum(['persona_natural', 'empresa']),
    name: z.string().min(1, 'Nombre obligatorio'),
    legal_name: z.string().optional(),
    tax_id: optionalTaxIdSchema,
    primary_address: streetRequiredSchema,
    primary_contact_name: z.string().optional(),
    primary_contact_phone: z.string().optional(),
    primary_contact_email: z.union([z.literal(''), z.string().email('Correo inválido')]).optional(),
    primary_contact_role: z.string().optional(),
  })
  .superRefine((data, ctx) => {
    if (data.client_type === 'empresa' && (data.tax_id?.trim() ?? '') === '') {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        message: 'El identificador fiscal es obligatorio para empresas',
        path: ['tax_id'],
      })
    }
    if (data.client_type === 'empresa' && (data.legal_name?.trim() ?? '') === '') {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        message: 'Razón social obligatoria para empresas',
        path: ['legal_name'],
      })
    }
    const hasContact =
      (data.primary_contact_phone?.trim() ?? '') !== '' ||
      (data.primary_contact_email?.trim() ?? '') !== ''
    if (!hasContact) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        message: 'Indica al menos teléfono o correo',
        path: ['primary_contact_phone'],
      })
    }
  })

export type ClientQuickValues = z.infer<typeof clientQuickSchema>

export function emptyClientQuick(): ClientQuickValues {
  return {
    client_type: 'persona_natural',
    name: '',
    legal_name: '',
    tax_id: '',
    primary_address: { ...emptyAddress },
    primary_contact_name: '',
    primary_contact_phone: '',
    primary_contact_email: '',
    primary_contact_role: '',
  }
}

export function bundleToQuickValues(bundle: ClientBundleValues): ClientQuickValues {
  return {
    client_type: bundle.client_type,
    name: bundle.name,
    legal_name: bundle.legal_name ?? '',
    tax_id: bundle.tax_id ?? '',
    primary_address: { ...emptyAddress, ...bundle.primary_address, country: 'CL' },
    primary_contact_name: bundle.primary_contact_name ?? '',
    primary_contact_phone: bundle.primary_contact_phone ?? '',
    primary_contact_email: bundle.primary_contact_email ?? '',
    primary_contact_role: bundle.primary_contact_role ?? '',
  }
}

export function detailToQuickValues(d: ClientDetailDTO): ClientQuickValues {
  return {
    client_type: (d.clientType === 'empresa' ? 'empresa' : 'persona_natural') as ClientQuickValues['client_type'],
    name: d.name,
    legal_name: d.legalName ?? '',
    tax_id: d.taxId ?? '',
    primary_address: { ...emptyAddress, ...d.primaryAddress, country: 'CL' },
    primary_contact_name: d.primaryContactName ?? '',
    primary_contact_phone: d.primaryContactPhone ?? '',
    primary_contact_email: d.primaryContactEmail ?? '',
    primary_contact_role: d.primaryContactRole ?? '',
  }
}

export function locationFromPrimaryAddress(
  address: ClientQuickValues['primary_address'],
  label = 'Principal',
): ClientBundleValues['locations'][number] {
  const serviceAddress = { ...emptyAddress, ...address, country: 'CL' }
  return {
    name: label,
    service_address: serviceAddress,
    billing_same_as_service: true,
    billing_address: { ...emptyAddress },
    custom_data: '{}',
  }
}

export function quickValuesToBundle(values: ClientQuickValues): ClientBundleValues {
  const primaryAddress = { ...emptyAddress, ...values.primary_address, country: 'CL' }
  const street = values.primary_address.street_1?.trim()
  const locationLabel = street && street.length <= 80 ? street : 'Principal'
  return applyPersonaPrimaryContact({
    ...emptyClientBundle(),
    client_type: values.client_type,
    name: values.name,
    legal_name: values.client_type === 'empresa' ? (values.legal_name ?? '') : '',
    tax_id: values.tax_id ?? '',
    primary_address: primaryAddress,
    primary_contact_name: values.primary_contact_name ?? '',
    primary_contact_phone: values.primary_contact_phone ?? '',
    primary_contact_email: values.primary_contact_email ?? '',
    primary_contact_role: values.primary_contact_role ?? '',
    locations: [locationFromPrimaryAddress(values.primary_address, locationLabel)],
  })
}
