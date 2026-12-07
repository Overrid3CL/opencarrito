'use client'

import { useEffect, useState } from 'react'
import { usePage } from '@inertiajs/react'
import { ClientAddLocationDialog } from '@/components/clients/ClientAddLocationDialog'
import { ClientContactsCard } from '@/components/clients/ClientContactsCard'
import { ClientInternalNotesCard } from '@/components/clients/ClientInternalNotesCard'
import type { ClientShowProps } from '@/components/clients/client-show-types'
import { Button } from '@/components/ui/button'
import {
  ListPanel,
  ListPanelHeader,
  ListPanelHeaderRow,
  ListPanelItem,
  ListPanelItems,
  ListPanelTitle,
} from '@/components/ui/list-panel'
import type { PageProps } from '@/types'

type Props = ClientShowProps

export function ClientDetailTabs(props: Props) {
  const page = usePage<PageProps>()
  const { errors } = page.props
  const pageErrors = errors as Record<string, string> | undefined
  const archived = props.client.status === 'archived'
  const canEdit = props.permissions.canEdit && !archived

  const [locationDialogOpen, setLocationDialogOpen] = useState(false)

  useEffect(() => {
    if (pageErrors && Object.keys(pageErrors).some((k) => k.startsWith('locations.'))) {
      setLocationDialogOpen(true)
    }
  }, [pageErrors])

  const locations = props.locations ?? []

  return (
    <>
      <div className="grid gap-4 md:grid-cols-2">
        <ClientContactsCard
          client={props.client}
          canEdit={canEdit}
          serverErrors={pageErrors}
        />
        <ListPanel>
          <ListPanelHeader>
            <ListPanelHeaderRow>
              <ListPanelTitle>{props.labels.clientLocationPlural}</ListPanelTitle>
              {canEdit ? (
                <Button
                  type="button"
                  variant="link"
                  className="h-auto p-0 text-sm"
                  onClick={() => setLocationDialogOpen(true)}
                >
                  + Agregar {props.labels.clientLocation.toLowerCase()}
                </Button>
              ) : null}
            </ListPanelHeaderRow>
          </ListPanelHeader>
          {locations.length === 0 ? (
            <p className="px-4 py-3 text-sm text-muted-foreground">
              Sin {props.labels.clientLocationPlural.toLowerCase()} registradas.
            </p>
          ) : (
            <ListPanelItems>
              {locations.map((l) => (
                <ListPanelItem key={l.id}>
                  <div className="font-medium">{l.name}</div>
                  <div className="text-muted-foreground">{l.shortAddress}</div>
                </ListPanelItem>
              ))}
            </ListPanelItems>
          )}
        </ListPanel>
      </div>

      {props.permissions.canViewInternalNotes && props.client.id ? (
        <div className="mt-4">
          <ClientInternalNotesCard
            clientId={props.client.id}
            notes={props.client.internalNotes ?? ''}
            readOnly={!canEdit}
          />
        </div>
      ) : null}

      {canEdit ? (
        <ClientAddLocationDialog
          client={props.client}
          labels={props.labels}
          open={locationDialogOpen}
          onOpenChange={setLocationDialogOpen}
          serverErrors={pageErrors}
        />
      ) : null}
    </>
  )
}
