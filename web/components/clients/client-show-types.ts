import type { ClientDetailDTO } from '@/pages/Clients/client-mappers'
import type { ClientLabels } from '@/pages/Clients/labels'

export type ClientPermissions = {
  canEdit: boolean
  canArchive: boolean
  canRestore: boolean
  canViewInternalNotes: boolean
}

export type LocationSummary = {
  id: string
  name: string
  shortAddress: string
  lastActivityAt?: string
}

export type BlockingWork = {
  id: string
  code: string
  title: string
  state: string
}

export type ClientShowProps = {
  client: ClientDetailDTO
  labels: ClientLabels
  permissions: ClientPermissions
  /** Asistente de IA: `enabled` solo si el módulo está encendido y el usuario tiene assistant.use. */
  assistant?: { enabled: boolean }
  locations?: LocationSummary[]
  contacts?: ClientDetailDTO['contacts']
  // Always included
  archiveError?: string
  blockingWork?: BlockingWork[]
}
