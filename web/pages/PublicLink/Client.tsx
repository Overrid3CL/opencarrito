import { Head } from '@inertiajs/react'
import { Building2, Mail, MapPin, Phone, User } from 'lucide-react'
import PublicLayout from '@/layouts/PublicLayout'
import { addressLines, type PublicAddress } from '@/lib/public-links'

type PublicContact = { name: string; role: string; phone: string; email: string }

type PublicClient = {
  name: string
  legalName: string
  typeLabel: string
  contact: PublicContact | null
  address: PublicAddress
  contacts: PublicContact[]
  locations: { name: string; address: PublicAddress }[]
}

function ContactRow({ contact }: { contact: PublicContact }) {
  return (
    <div className="flex flex-col gap-1 text-sm">
      <p className="flex items-center gap-2 font-medium">
        <User className="size-4 text-muted-foreground" aria-hidden />
        {contact.name || 'Contacto'}
        {contact.role ? <span className="font-normal text-muted-foreground">· {contact.role}</span> : null}
      </p>
      {contact.phone ? (
        <p className="flex items-center gap-2 pl-6">
          <Phone className="size-3.5 text-muted-foreground" aria-hidden />
          <a className="underline-offset-2 hover:underline" href={`tel:${contact.phone}`}>
            {contact.phone}
          </a>
        </p>
      ) : null}
      {contact.email ? (
        <p className="flex items-center gap-2 pl-6">
          <Mail className="size-3.5 text-muted-foreground" aria-hidden />
          <a className="break-all underline-offset-2 hover:underline" href={`mailto:${contact.email}`}>
            {contact.email}
          </a>
        </p>
      ) : null}
    </div>
  )
}

function AddressText({ address }: { address: PublicAddress }) {
  const lines = addressLines(address)
  if (lines.length === 0) return <span className="text-muted-foreground">Sin dirección registrada</span>
  return (
    <span className="flex flex-col">
      {lines.map((l) => (
        <span key={l}>{l}</span>
      ))}
    </span>
  )
}

function Section({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <section className="rounded-xl border bg-card p-4 sm:p-5">
      <h2 className="mb-3 text-sm font-semibold uppercase tracking-wide text-muted-foreground">{title}</h2>
      {children}
    </section>
  )
}

/**
 * Resumen público y de solo lectura de un cliente (datos de contacto y
 * ubicaciones). El backend entrega únicamente una lista blanca de campos: aquí
 * no hay notas internas, RUT, ids ni datos de otras entidades.
 */
function PublicClientPage({ client }: { client: PublicClient }) {
  return (
    <>
      <Head title={client.name} />
      <div className="flex flex-col gap-4">
        <div className="flex items-start gap-3">
          <span className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-muted">
            <Building2 className="size-5 text-muted-foreground" aria-hidden />
          </span>
          <div className="min-w-0">
            <h1 className="break-words text-xl font-semibold tracking-tight">{client.name}</h1>
            <p className="text-sm text-muted-foreground">
              {client.typeLabel}
              {client.legalName ? ` · ${client.legalName}` : ''}
            </p>
          </div>
        </div>

        {client.contact || client.contacts.length > 0 ? (
          <Section title="Contacto">
            <div className="flex flex-col gap-4">
              {client.contact ? <ContactRow contact={client.contact} /> : null}
              {client.contacts.map((c) => (
                <ContactRow key={`${c.name}-${c.email}-${c.phone}`} contact={c} />
              ))}
            </div>
          </Section>
        ) : null}

        {addressLines(client.address).length > 0 ? (
          <Section title="Dirección">
            <p className="flex gap-2 text-sm">
              <MapPin className="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden />
              <AddressText address={client.address} />
            </p>
          </Section>
        ) : null}

        {client.locations.length > 0 ? (
          <Section title="Ubicaciones">
            <ul className="flex flex-col divide-y">
              {client.locations.map((l) => (
                <li key={`${l.name}-${addressLines(l.address).join('|')}`} className="py-3 first:pt-0 last:pb-0">
                  <p className="text-sm font-medium">{l.name || 'Ubicación'}</p>
                  <p className="mt-1 text-sm">
                    <AddressText address={l.address} />
                  </p>
                </li>
              ))}
            </ul>
          </Section>
        ) : null}
      </div>
    </>
  )
}

PublicClientPage.layout = (page: React.ReactNode) => <PublicLayout>{page}</PublicLayout>

export default PublicClientPage
