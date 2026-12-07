import { describe, expect, it } from 'vitest'
import {
  additionalContactSchema,
  applyPersonaPrimaryContact,
  bundleToQuickValues,
  clientBundleSchema,
  clientQuickSchema,
  emptyClientBundle,
  emptyClientQuick,
  locationSchema,
  primaryContactSchema,
  quickValuesToBundle,
  type ClientBundleValues,
  type ClientQuickValues,
} from '@/lib/schemas/client'

const baseBundle = (): ClientBundleValues => ({
  ...emptyClientBundle(),
  name: 'Juan Pérez',
  primary_contact_phone: '+56912345678',
})

const baseQuick = (): ClientQuickValues => ({
  ...emptyClientQuick(),
  name: 'Juan Pérez',
  primary_contact_phone: '+56912345678',
  primary_address: {
    street_1: '123 Main Street',
    country: 'US',
  },
})

describe('locationSchema', () => {
  it('passes with required fields', () => {
    const result = locationSchema.safeParse({
      name: 'Sucursal Norte',
      service_address: {},
      billing_same_as_service: true,
    })
    expect(result.success).toBe(true)
  })

  it('fails when name is empty', () => {
    const result = locationSchema.safeParse({
      name: '',
      service_address: {},
      billing_same_as_service: true,
    })
    expect(result.success).toBe(false)
  })

  it('fails with invalid country code (not 2 uppercase letters)', () => {
    const result = locationSchema.safeParse({
      name: 'Sucursal',
      service_address: { country: 'chile' },
      billing_same_as_service: true,
    })
    expect(result.success).toBe(false)
  })

  it('passes with valid ISO 2-letter country code', () => {
    const result = locationSchema.safeParse({
      name: 'Sucursal',
      service_address: { country: 'CL' },
      billing_same_as_service: false,
    })
    expect(result.success).toBe(true)
  })
})

describe('clientBundleSchema — persona_natural', () => {
  it('passes with minimum required fields and phone', () => {
    expect(clientBundleSchema.safeParse(baseBundle()).success).toBe(true)
  })

  it('passes with email instead of phone', () => {
    const data = { ...baseBundle(), primary_contact_phone: '', primary_contact_email: 'juan@mail.com' }
    expect(clientBundleSchema.safeParse(data).success).toBe(true)
  })

  it('fails when name is empty', () => {
    const result = clientBundleSchema.safeParse({ ...baseBundle(), name: '' })
    expect(result.success).toBe(false)
  })

  it('fails with no contact info at all', () => {
    const data = { ...baseBundle(), primary_contact_phone: '', primary_contact_email: '' }
    const result = clientBundleSchema.safeParse(data)
    expect(result.success).toBe(false)
  })

  it('does not require tax_id for persona_natural', () => {
    const data = { ...baseBundle(), tax_id: '' }
    expect(clientBundleSchema.safeParse(data).success).toBe(true)
  })
})

describe('clientBundleSchema — empresa', () => {
  const empresa = (): ClientBundleValues => ({
    ...baseBundle(),
    client_type: 'empresa',
    tax_id: '12345678-5',
  })

  it('passes with a tax id for empresa', () => {
    expect(clientBundleSchema.safeParse(empresa()).success).toBe(true)
  })

  it('fails when empresa has no tax_id', () => {
    const result = clientBundleSchema.safeParse({ ...empresa(), tax_id: '' })
    expect(result.success).toBe(false)
    const issues = result.success ? [] : result.error.issues
    expect(issues.some((i) => i.path.includes('tax_id'))).toBe(true)
  })

  it('fails when the tax id is too long', () => {
    const result = clientBundleSchema.safeParse({ ...empresa(), tax_id: 'x'.repeat(65) })
    expect(result.success).toBe(false)
  })
})

describe('clientBundleSchema — contacto de facturación único', () => {
  it('fails when two billing contacts are set', () => {
    const data: ClientBundleValues = {
      ...baseBundle(),
      primary_contact_is_billing: true,
      contacts: [
        {
          name: 'Contacto Extra',
          phone: '+56911111111',
          is_billing_contact: true,
        },
      ],
    }
    const result = clientBundleSchema.safeParse(data)
    expect(result.success).toBe(false)
    const issues = result.success ? [] : result.error.issues
    expect(issues.some((i) => i.path.includes('contacts'))).toBe(true)
  })

  it('passes with one billing contact on primary', () => {
    const data: ClientBundleValues = {
      ...baseBundle(),
      primary_contact_is_billing: true,
      contacts: [],
    }
    expect(clientBundleSchema.safeParse(data).success).toBe(true)
  })
})

describe('primaryContactSchema', () => {
  it('passes with phone', () => {
    expect(primaryContactSchema.safeParse({ primary_contact_phone: '+56912345678' }).success).toBe(true)
  })

  it('passes with email', () => {
    expect(primaryContactSchema.safeParse({ primary_contact_email: 'a@b.com' }).success).toBe(true)
  })

  it('fails with neither phone nor email', () => {
    const result = primaryContactSchema.safeParse({})
    expect(result.success).toBe(false)
  })
})

describe('additionalContactSchema', () => {
  it('passes with name and phone', () => {
    const result = additionalContactSchema.safeParse({ name: 'María', phone: '+56911111111' })
    expect(result.success).toBe(true)
  })

  it('fails with empty name', () => {
    const result = additionalContactSchema.safeParse({ name: '', phone: '+56911111111' })
    expect(result.success).toBe(false)
  })

  it('fails with name but no phone/email', () => {
    const result = additionalContactSchema.safeParse({ name: 'María' })
    expect(result.success).toBe(false)
  })

  it('fails with invalid email format', () => {
    const result = additionalContactSchema.safeParse({ name: 'María', email: 'bad-email' })
    expect(result.success).toBe(false)
  })
})

describe('clientQuickSchema', () => {
  it('passes with all required fields', () => {
    expect(clientQuickSchema.safeParse(baseQuick()).success).toBe(true)
  })

  it('fails when empresa has no tax_id', () => {
    const result = clientQuickSchema.safeParse({
      ...baseQuick(),
      client_type: 'empresa',
      legal_name: 'Empresa S.A.',
    })
    expect(result.success).toBe(false)
  })

  it('fails when empresa has no legal_name', () => {
    const result = clientQuickSchema.safeParse({
      ...baseQuick(),
      client_type: 'empresa',
      tax_id: '12345678-5',
      legal_name: '',
    })
    expect(result.success).toBe(false)
  })

  it('fails when address has no street', () => {
    const result = clientQuickSchema.safeParse({
      ...baseQuick(),
      primary_address: { country: 'US' },
    })
    expect(result.success).toBe(false)
  })

  it('fails when no contact channel provided', () => {
    const result = clientQuickSchema.safeParse({
      ...baseQuick(),
      primary_contact_phone: '',
      primary_contact_email: '',
    })
    expect(result.success).toBe(false)
  })
})

describe('applyPersonaPrimaryContact', () => {
  it('copies name to primary_contact_name for persona_natural', () => {
    const values = { ...baseBundle(), name: 'Ana Soto', primary_contact_role: 'propietaria' }
    const result = applyPersonaPrimaryContact(values)
    expect(result.primary_contact_name).toBe('Ana Soto')
    expect(result.primary_contact_role).toBe('')
  })

  it('does not modify empresa bundle', () => {
    const values: ClientBundleValues = {
      ...baseBundle(),
      client_type: 'empresa',
      name: 'Mi Empresa',
      primary_contact_name: 'Gerente',
    }
    const result = applyPersonaPrimaryContact(values)
    expect(result.primary_contact_name).toBe('Gerente')
  })
})

describe('quickValuesToBundle', () => {
  it('converts quick values to bundle with one location', () => {
    const result = quickValuesToBundle(baseQuick())
    expect(result.locations).toHaveLength(1)
    expect(result.name).toBe('Juan Pérez')
  })

  it('uses street as location name when it fits', () => {
    const result = quickValuesToBundle(baseQuick())
    expect(result.locations[0].name).toBe('123 Main Street')
  })

  it('applies persona_natural contact name from client name', () => {
    const result = quickValuesToBundle(baseQuick())
    expect(result.primary_contact_name).toBe('Juan Pérez')
  })

  it('includes legal_name for empresa', () => {
    const quick: ClientQuickValues = {
      ...baseQuick(),
      client_type: 'empresa',
      legal_name: 'Mi Empresa Ltda',
    }
    const result = quickValuesToBundle(quick)
    expect(result.legal_name).toBe('Mi Empresa Ltda')
  })
})

describe('bundleToQuickValues', () => {
  it('maps bundle fields to quick values', () => {
    const bundle = baseBundle()
    const result = bundleToQuickValues(bundle)
    expect(result.name).toBe('Juan Pérez')
    expect(result.client_type).toBe('persona_natural')
  })
})
