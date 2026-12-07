import { describe, expect, it } from 'vitest'
import { detailToBundle, locationDtoToFormValues, type ClientDetailDTO } from '@/pages/Clients/client-mappers'

const emptyAddress = {
  street_1: 'Av. Principal 123',
  street_2: '',
  city: 'Santiago',
  province: '',
  postal_code: '',
  country: 'US',
}

function makeLocation(overrides?: Partial<ClientDetailDTO['locations'][number]>): ClientDetailDTO['locations'][number] {
  return {
    id: 'loc-1',
    name: 'Sucursal Norte',
    serviceAddress: emptyAddress,
    taxRateId: 'rate-iva',
    billingSameAsService: true,
    billingAddress: emptyAddress,
    accessNotes: 'Tocar timbre',
    internalNotes: 'Notas internas',
    customData: '{"key":"value"}',
    ...overrides,
  }
}

function makeContact(overrides?: Partial<ClientDetailDTO['contacts'][number]>): ClientDetailDTO['contacts'][number] {
  return {
    id: 'con-1',
    clientLocationId: 'loc-1',
    name: 'María López',
    role: 'Administradora',
    email: 'maria@empresa.cl',
    phone: '+56912345678',
    isBillingContact: false,
    customData: '{}',
    ...overrides,
  }
}

function makeClientDTO(overrides?: Partial<ClientDetailDTO>): ClientDetailDTO {
  return {
    id: 'cli-1',
    clientType: 'empresa',
    name: 'Empresa Demo S.A.',
    legalName: 'Empresa Demo Sociedad Anónima',
    taxId: '76354771-K',
    primaryAddress: emptyAddress,
    internalNotes: 'Cliente VIP',
    sourceId: 'source-1',
    status: 'active',
    primaryContactName: 'Juan Pérez',
    primaryContactPhone: '+56911111111',
    primaryContactEmail: 'juan@empresa.cl',
    primaryContactRole: 'Gerente',
    primaryContactIsBilling: true,
    customData: '{"industry":"construction"}',
    locations: [makeLocation()],
    contacts: [makeContact()],
    ...overrides,
  }
}

describe('locationDtoToFormValues', () => {
  it('maps camelCase DTO fields to snake_case form fields', () => {
    const loc = makeLocation()
    const result = locationDtoToFormValues(loc)

    expect(result.id).toBe('loc-1')
    expect(result.name).toBe('Sucursal Norte')
    expect(result.service_address).toEqual(emptyAddress)
    expect(result.tax_rate_id).toBe('rate-iva')
    expect(result.billing_same_as_service).toBe(true)
    expect(result.billing_address).toEqual(emptyAddress)
    expect(result.access_notes).toBe('Tocar timbre')
    expect(result.internal_notes).toBe('Notas internas')
    expect(result.custom_data).toBe('{"key":"value"}')
  })

  it('defaults custom_data to "{}" when empty', () => {
    const result = locationDtoToFormValues(makeLocation({ customData: '' }))
    expect(result.custom_data).toBe('{}')
  })

  it('preserves billing_same_as_service false', () => {
    const result = locationDtoToFormValues(makeLocation({ billingSameAsService: false }))
    expect(result.billing_same_as_service).toBe(false)
  })
})

describe('detailToBundle', () => {
  it('maps top-level client fields', () => {
    const dto = makeClientDTO()
    const result = detailToBundle(dto)

    expect(result.client_type).toBe('empresa')
    expect(result.name).toBe('Empresa Demo S.A.')
    expect(result.legal_name).toBe('Empresa Demo Sociedad Anónima')
    expect(result.tax_id).toBe('76354771-K')
    expect(result.internal_notes).toBe('Cliente VIP')
    expect(result.source_id).toBe('source-1')
  })

  it('maps primary contact fields', () => {
    const result = detailToBundle(makeClientDTO())
    expect(result.primary_contact_name).toBe('Juan Pérez')
    expect(result.primary_contact_phone).toBe('+56911111111')
    expect(result.primary_contact_email).toBe('juan@empresa.cl')
    expect(result.primary_contact_role).toBe('Gerente')
    expect(result.primary_contact_is_billing).toBe(true)
  })

  it('maps primary_address', () => {
    const result = detailToBundle(makeClientDTO())
    expect(result.primary_address).toEqual(emptyAddress)
  })

  it('defaults custom_data to "{}" when empty', () => {
    const result = detailToBundle(makeClientDTO({ customData: '' }))
    expect(result.custom_data).toBe('{}')
  })

  it('maps locations array using locationDtoToFormValues logic', () => {
    const result = detailToBundle(makeClientDTO())
    expect(result.locations).toHaveLength(1)
    expect(result.locations[0].name).toBe('Sucursal Norte')
    expect(result.locations[0].service_address).toEqual(emptyAddress)
    expect(result.locations[0].billing_same_as_service).toBe(true)
  })

  it('maps contacts array to snake_case', () => {
    const result = detailToBundle(makeClientDTO())
    expect(result.contacts).toHaveLength(1)
    const c = result.contacts[0]
    expect(c.id).toBe('con-1')
    expect(c.client_location_id).toBe('loc-1')
    expect(c.name).toBe('María López')
    expect(c.role).toBe('Administradora')
    expect(c.email).toBe('maria@empresa.cl')
    expect(c.phone).toBe('+56912345678')
    expect(c.is_billing_contact).toBe(false)
  })

  it('defaults contact custom_data to "{}" when empty', () => {
    const dto = makeClientDTO({ contacts: [makeContact({ customData: '' })] })
    const result = detailToBundle(dto)
    expect(result.contacts[0].custom_data).toBe('{}')
  })

  it('maps persona_natural client_type', () => {
    const result = detailToBundle(makeClientDTO({ clientType: 'persona_natural' }))
    expect(result.client_type).toBe('persona_natural')
  })

  it('handles empty locations and contacts', () => {
    const result = detailToBundle(makeClientDTO({ locations: [], contacts: [] }))
    expect(result.locations).toHaveLength(0)
    expect(result.contacts).toHaveLength(0)
  })

  it('defaults primary_contact_is_billing to false when null', () => {
    const dto = makeClientDTO({ primaryContactIsBilling: false })
    const result = detailToBundle(dto)
    expect(result.primary_contact_is_billing).toBe(false)
  })
})
