'use client'

import { PencilLine } from 'lucide-react'
import { useEffect, useState, type ReactNode } from 'react'
import { ClientDeleteContactDialog } from '@/components/clients/ClientDeleteContactDialog'
import { ClientEditAdditionalContactDialog } from '@/components/clients/ClientEditAdditionalContactDialog'
import { ClientEditPrimaryContactDialog } from '@/components/clients/ClientEditPrimaryContactDialog'
import { CLIENT_TYPE_PERSONA } from '@/components/clients/ClientTypePill'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { useTerminology } from '@/hooks/use-terminology'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  ListPanel,
  ListPanelDescription,
  ListPanelHeader,
  ListPanelHeaderRow,
  ListPanelItem,
  ListPanelItems,
  ListPanelTitle,
} from '@/components/ui/list-panel'
import type { ClientDetailDTO } from '@/pages/Clients/client-mappers'

type ContactDTO = ClientDetailDTO['contacts'][number]

type Props = {
  client: ClientDetailDTO
  canEdit: boolean
  serverErrors?: Record<string, string>
}

function sameText(a: string, b: string): boolean {
  return a.trim().toLowerCase() === b.trim().toLowerCase()
}

function hasPrimaryContactFieldErrors(errors: Record<string, string> | undefined): boolean {
  if (!errors) return false
  return Object.keys(errors).some((k) => k.startsWith('primary_contact_'))
}

function hasAdditionalContactFieldErrors(errors: Record<string, string> | undefined): boolean {
  if (!errors) return false
  const keys = Object.keys(errors)
  if (keys.some((k) => k.startsWith('contacts.'))) return true
  if (keys.includes('_contact') && !keys.some((k) => k.startsWith('primary_contact_'))) return true
  return false
}

function contactDisplayName(name: string, fallback?: string): string {
  const trimmed = name.trim()
  if (trimmed) return trimmed
  return fallback?.trim() || '—'
}

function ContactRowActions({
  onEdit,
  onDelete,
  itemLabel = 'contacto',
}: {
  onEdit: () => void
  onDelete?: () => void
  itemLabel?: string
}) {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="ghost" size="icon" className="shrink-0">
          <PencilLine className="size-4" />
          <span className="sr-only">Acciones de {itemLabel}</span>
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end">
        <DropdownMenuItem onClick={onEdit}>Editar</DropdownMenuItem>
        {onDelete ? (
          <DropdownMenuItem variant="destructive" onClick={onDelete}>
            Eliminar
          </DropdownMenuItem>
        ) : null}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

function ContactRow({
  name,
  role,
  phone,
  email,
  badges,
  actions,
}: {
  name: string
  role?: string
  phone?: string
  email?: string
  badges?: ReactNode
  actions?: ReactNode
}) {
  return (
    <ListPanelItem className="flex items-start justify-between gap-2">
      <div className="min-w-0 flex-1 space-y-1">
        <div className="flex flex-wrap items-center gap-2">
          <span className="font-medium">{name}</span>
          {badges}
        </div>
        {role ? <div className="text-xs text-muted-foreground">{role}</div> : null}
        <div className="text-muted-foreground">
          {[phone, email].filter(Boolean).join(' · ') || '—'}
        </div>
      </div>
      {actions}
    </ListPanelItem>
  )
}

export function ClientContactsCard({ client, canEdit, serverErrors }: Props) {
  const { lower } = useTerminology()
  const [primaryDialogOpen, setPrimaryDialogOpen] = useState(false)
  const [additionalDialogOpen, setAdditionalDialogOpen] = useState(false)
  const [editingContact, setEditingContact] = useState<ContactDTO | undefined>(undefined)
  const [deletingContact, setDeletingContact] = useState<ContactDTO | null>(null)

  useEffect(() => {
    if (hasPrimaryContactFieldErrors(serverErrors)) {
      setPrimaryDialogOpen(true)
    } else if (hasAdditionalContactFieldErrors(serverErrors)) {
      setAdditionalDialogOpen(true)
    } else if (serverErrors?._contact) {
      setPrimaryDialogOpen(true)
    }
  }, [serverErrors])

  const additionalContacts = client.contacts ?? []
  const contactNameRedundant =
    !client.primaryContactName || sameText(client.primaryContactName, client.name)
  const isPersona = client.clientType === CLIENT_TYPE_PERSONA
  const showPrimaryNote = isPersona && contactNameRedundant

  const primaryName = contactNameRedundant
    ? client.name
    : contactDisplayName(client.primaryContactName, client.name)

  const openAddContact = () => {
    setEditingContact(undefined)
    setAdditionalDialogOpen(true)
  }

  const openEditContact = (contact: ContactDTO) => {
    setEditingContact(contact)
    setAdditionalDialogOpen(true)
  }

  return (
    <>
      <ListPanel>
        <ListPanelHeader>
          <ListPanelHeaderRow>
            <ListPanelTitle>Contactos</ListPanelTitle>
            {canEdit ? (
              <Button
                type="button"
                variant="link"
                className="h-auto p-0 text-sm"
                onClick={openAddContact}
              >
                + Agregar contacto
              </Button>
            ) : null}
          </ListPanelHeaderRow>
          {showPrimaryNote ? (
            <ListPanelDescription>
              El {lower('client')} es también el contacto principal.
            </ListPanelDescription>
          ) : null}
        </ListPanelHeader>

        <ListPanelItems>
          <ContactRow
            name={primaryName}
            role={client.primaryContactRole || undefined}
            phone={client.primaryContactPhone || undefined}
            email={client.primaryContactEmail || undefined}
            badges={
              <>
                <Badge variant="secondary" className="text-xs font-normal">
                  Principal
                </Badge>
                {client.primaryContactIsBilling ? (
                  <Badge variant="outline" className="text-xs font-normal">
                    Facturación
                  </Badge>
                ) : null}
              </>
            }
            actions={
              canEdit ? (
                <ContactRowActions
                  itemLabel="contacto principal"
                  onEdit={() => setPrimaryDialogOpen(true)}
                />
              ) : undefined
            }
          />

          {additionalContacts.map((c) => (
            <ContactRow
              key={c.id}
              name={contactDisplayName(c.name)}
              role={c.role || undefined}
              phone={c.phone || undefined}
              email={c.email || undefined}
              badges={
                c.isBillingContact ? (
                  <Badge variant="outline" className="text-xs font-normal">
                    Facturación
                  </Badge>
                ) : null
              }
              actions={
                canEdit ? (
                  <ContactRowActions
                    onEdit={() => openEditContact(c)}
                    onDelete={() => setDeletingContact(c)}
                  />
                ) : undefined
              }
            />
          ))}
        </ListPanelItems>
      </ListPanel>

      {canEdit ? (
        <>
          <ClientEditPrimaryContactDialog
            client={client}
            open={primaryDialogOpen}
            onOpenChange={setPrimaryDialogOpen}
            serverErrors={serverErrors}
          />
          <ClientEditAdditionalContactDialog
            client={client}
            contact={editingContact}
            open={additionalDialogOpen}
            onOpenChange={setAdditionalDialogOpen}
            serverErrors={serverErrors}
          />
          <ClientDeleteContactDialog
            client={client}
            contact={deletingContact}
            open={deletingContact != null}
            onOpenChange={(open) => {
              if (!open) setDeletingContact(null)
            }}
          />
        </>
      ) : null}
    </>
  )
}
