import type { ClientBundleValues, LocationFormValues } from '@/lib/schemas/client'

export type ClientDetailDTO = {
  id?: string
  clientType: string
  name: string
  legalName: string
  taxId: string
  primaryAddress: {
    street_1: string
    street_2: string
    city: string
    province: string
    postal_code: string
    country: string
  }
  internalNotes: string
  sourceId: string
  status?: string
  primaryContactName: string
  primaryContactPhone: string
  primaryContactEmail: string
  primaryContactRole: string
  primaryContactIsBilling: boolean
  customData: string
  locations: {
    id: string
    name: string
    serviceAddress: ClientDetailDTO['primaryAddress']
    taxRateId: string
    billingSameAsService: boolean
    billingAddress: ClientDetailDTO['primaryAddress']
    accessNotes: string
    internalNotes: string
    customData: string
  }[]
  contacts: {
    id: string
    clientLocationId: string
    name: string
    role: string
    email: string
    phone: string
    isBillingContact: boolean
    customData: string
  }[]
}

export function locationDtoToFormValues(
  loc: ClientDetailDTO['locations'][number],
): LocationFormValues {
  return {
    id: loc.id,
    name: loc.name,
    service_address: loc.serviceAddress,
    tax_rate_id: loc.taxRateId,
    billing_same_as_service: loc.billingSameAsService,
    billing_address: loc.billingAddress,
    access_notes: loc.accessNotes,
    internal_notes: loc.internalNotes,
    custom_data: loc.customData || '{}',
  }
}

export function detailToBundle(d: ClientDetailDTO): ClientBundleValues {
  return {
    client_type: d.clientType as 'persona_natural' | 'empresa',
    name: d.name,
    legal_name: d.legalName,
    tax_id: d.taxId,
    primary_address: d.primaryAddress,
    internal_notes: d.internalNotes,
    source_id: d.sourceId,
    primary_contact_name: d.primaryContactName,
    primary_contact_phone: d.primaryContactPhone,
    primary_contact_email: d.primaryContactEmail,
    primary_contact_role: d.primaryContactRole,
    primary_contact_is_billing: d.primaryContactIsBilling ?? false,
    custom_data: d.customData || '{}',
    locations: d.locations.map((l) => ({
      id: l.id,
      name: l.name,
      service_address: l.serviceAddress,
      tax_rate_id: l.taxRateId,
      billing_same_as_service: l.billingSameAsService,
      billing_address: l.billingAddress,
      access_notes: l.accessNotes,
      internal_notes: l.internalNotes,
      custom_data: l.customData || '{}',
    })),
    contacts: d.contacts.map((c) => ({
      id: c.id,
      client_location_id: c.clientLocationId,
      name: c.name,
      role: c.role,
      email: c.email,
      phone: c.phone,
      is_billing_contact: c.isBillingContact,
      custom_data: c.customData || '{}',
    })),
  }
}
