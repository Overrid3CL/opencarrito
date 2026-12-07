import type { ClientBundleValues } from '@/lib/schemas/client'

/** Al marcar facturación en el contacto principal, desmarca adicionales. */
export function withPrimaryBilling(
  bundle: ClientBundleValues,
  isBilling: boolean,
): ClientBundleValues {
  return {
    ...bundle,
    primary_contact_is_billing: isBilling,
    contacts: isBilling
      ? bundle.contacts.map((c) => ({ ...c, is_billing_contact: false }))
      : bundle.contacts,
  }
}

/**
 * Al marcar facturación en un adicional, desmarca principal y otros adicionales.
 * Identifica el contacto por índice para soportar también contactos nuevos sin id
 * (LIB-07: la versión por `id` no marcaba contactos sin identificador todavía).
 */
export function withAdditionalBilling(
  bundle: ClientBundleValues,
  contactIndex: number,
  isBilling: boolean,
): ClientBundleValues {
  return {
    ...bundle,
    primary_contact_is_billing: isBilling ? false : bundle.primary_contact_is_billing,
    contacts: bundle.contacts.map((c, i) => ({
      ...c,
      is_billing_contact: isBilling && i === contactIndex,
    })),
  }
}
