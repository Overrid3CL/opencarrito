'use client'

import { router } from '@inertiajs/react'
import { Archive, MapPin, Pencil, RotateCcw, UserPlus } from 'lucide-react'
import { useMemo, useState } from 'react'
import { ClientArchiveDialog } from '@/components/clients/ClientArchiveDialog'
import { ClientArchivedBanner } from '@/components/clients/ClientArchivedBanner'
import { ClientStatusBadge } from '@/components/clients/ClientStatusBadge'
import { ClientTypePill, CLIENT_TYPE_EMPRESA } from '@/components/clients/ClientTypePill'
import type { BlockingWork, ClientPermissions } from '@/components/clients/client-show-types'
import { DetailActionsMenu, type DetailAction } from '@/components/detail-actions-menu'
import type { ClientDetailDTO } from '@/pages/Clients/client-mappers'
import { PageHeader } from '@/components/page-header'
import { ShareDialog } from '@/components/public-links/ShareDialog'
import { Button } from '@/components/ui/button'
import { usePermissions } from '@/hooks/use-permissions'
import { useTerminology } from '@/hooks/use-terminology'
import { PERM } from '@/lib/permissions'

type Props = {
  client: ClientDetailDTO
  permissions: ClientPermissions
  archiveError?: string
  blockingWork?: BlockingWork[]
  clientLocationLabel?: string
}

export function ClientShowHeader({
  client,
  permissions,
  archiveError,
  blockingWork,
  clientLocationLabel = 'Dirección',
}: Props) {
  const [archiveOpen, setArchiveOpen] = useState(false)
  const { can } = usePermissions()
  const { lower } = useTerminology()
  const clientWord = lower('client')
  const archived = client.status === 'archived'
  const isEmpresa = client.clientType === CLIENT_TYPE_EMPRESA
  const showLegal =
    isEmpresa &&
    client.legalName.trim() &&
    client.legalName.trim().toLowerCase() !== client.name.trim().toLowerCase()
  const taxId = client.taxId.trim()

  const menuActions = useMemo((): DetailAction[] => {
    return [
      {
        id: 'edit',
        label: `Editar ${clientWord}`,
        icon: Pencil,
        href: `/clients/${client.id}/edit`,
        hidden: !permissions.canEdit,
      },
      {
        id: 'archive',
        label: `Archivar ${clientWord}`,
        icon: Archive,
        variant: 'destructive',
        onClick: () => setArchiveOpen(true),
        hidden: !permissions.canArchive,
      },
      {
        id: 'contact',
        label: 'Agregar contacto adicional',
        icon: UserPlus,
        href: `/clients/${client.id}/edit#contacto`,
        hidden: !permissions.canEdit,
      },
      {
        id: 'location',
        label: `Agregar ${clientLocationLabel.toLowerCase()}`,
        icon: MapPin,
        href: `/clients/${client.id}/edit#ubicaciones`,
        hidden: !permissions.canEdit,
      },
    ]
  }, [
    client.id,
    clientWord,
    clientLocationLabel,
    permissions.canArchive,
    permissions.canEdit,
  ])

  const title = (
    <span className="inline-flex flex-wrap items-center gap-2">
      <span>{client.name}</span>
      <ClientTypePill clientType={client.clientType} />
      <ClientStatusBadge status={client.status ?? 'active'} />
    </span>
  )

  const description = (
    <span className="flex flex-col gap-0.5">
      {showLegal ? (
        <span className="text-sm text-muted-foreground">{client.legalName}</span>
      ) : null}
      {taxId ? <span className="font-mono text-sm text-muted-foreground">{taxId}</span> : null}
    </span>
  )

  const showMenu = (permissions.canEdit || permissions.canArchive) && !archived

  return (
    <>
      <PageHeader
        title={title}
        description={description}
        breadcrumbContext={{ client: { id: client.id!, name: client.name } }}
        actions={
          <div className="flex w-full flex-wrap items-center gap-2 sm:w-auto [&>*]:flex-1 sm:[&>*]:flex-none">
            {archived && permissions.canRestore ? (
              <Button
                onClick={() => router.post(`/clients/${client.id}/restore`)}
                variant="outline"
              >
                <RotateCcw className="size-4" aria-hidden />
                Restaurar
              </Button>
            ) : null}
            {!archived && can(PERM.publicLinkManage) ? (
              <ShareDialog
                resourceType="client"
                resourceId={client.id!}
                resourceLabel={client.name}
                description={`Crea un enlace público de solo lectura al resumen del ${clientWord} (contacto y ubicaciones). Nunca incluye notas internas.`}
              />
            ) : null}
            {showMenu ? <DetailActionsMenu actions={menuActions} /> : null}
          </div>
        }
      />
      {archived ? <ClientArchivedBanner /> : null}
      {archiveError ? (
        <div className="mb-4 rounded-lg border border-destructive/50 bg-destructive/10 p-4 text-sm text-destructive">
          {archiveError}
        </div>
      ) : null}
      <ClientArchiveDialog
        clientId={client.id!}
        open={archiveOpen}
        onOpenChange={setArchiveOpen}
        blockingWork={blockingWork}
      />
    </>
  )
}
