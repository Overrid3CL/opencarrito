import { describe, expect, it } from 'vitest'
import { withAdditionalBilling, withPrimaryBilling } from '@/lib/client-contact-bundle'
import { emptyAdditionalContact, emptyClientBundle } from '@/lib/schemas/client'
import type { ClientBundleValues } from '@/lib/schemas/client'

function bundleWithContacts(): ClientBundleValues {
  return {
    ...emptyClientBundle(),
    primary_contact_is_billing: true,
    contacts: [
      { ...emptyAdditionalContact(), name: 'Contacto A' },
      { ...emptyAdditionalContact(), name: 'Contacto B' },
    ],
  }
}

describe('withPrimaryBilling', () => {
  it('marks primary and clears additional contacts when enabling', () => {
    const bundle = {
      ...bundleWithContacts(),
      contacts: [
        { ...emptyAdditionalContact(), is_billing_contact: true },
        { ...emptyAdditionalContact() },
      ],
    }
    const result = withPrimaryBilling(bundle, true)
    expect(result.primary_contact_is_billing).toBe(true)
    expect(result.contacts.every((c) => !c.is_billing_contact)).toBe(true)
  })

  it('leaves additional contacts untouched when disabling primary', () => {
    const bundle = {
      ...bundleWithContacts(),
      contacts: [{ ...emptyAdditionalContact(), is_billing_contact: true }],
    }
    const result = withPrimaryBilling(bundle, false)
    expect(result.primary_contact_is_billing).toBe(false)
    expect(result.contacts[0].is_billing_contact).toBe(true)
  })
})

describe('withAdditionalBilling', () => {
  it('marks the contact at the given index and unmarks the rest', () => {
    const result = withAdditionalBilling(bundleWithContacts(), 1, true)
    expect(result.primary_contact_is_billing).toBe(false)
    expect(result.contacts[0].is_billing_contact).toBe(false)
    expect(result.contacts[1].is_billing_contact).toBe(true)
  })

  // LIB-07: contactos nuevos (sin id) deben poder marcarse por índice.
  it('marks a brand-new contact without id', () => {
    const bundle: ClientBundleValues = {
      ...emptyClientBundle(),
      contacts: [{ ...emptyAdditionalContact(), name: 'Nuevo' }],
    }
    const result = withAdditionalBilling(bundle, 0, true)
    expect(result.contacts[0].is_billing_contact).toBe(true)
  })

  it('clears all when disabling', () => {
    const bundle = {
      ...bundleWithContacts(),
      contacts: [
        { ...emptyAdditionalContact(), is_billing_contact: true },
        { ...emptyAdditionalContact() },
      ],
    }
    const result = withAdditionalBilling(bundle, 0, false)
    expect(result.contacts.every((c) => !c.is_billing_contact)).toBe(true)
  })
})
