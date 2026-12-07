import { DEFAULT_LIST_PAGE_SIZE, appendPageParams } from '@/lib/list-pagination'
import { withSort, type SortState } from '@/lib/list-sort'
import type { SemanticBadgeVariant } from '@/lib/semantic-styles'

/** Estados de un mensaje del outbox tal como los guarda el backend. */
export const OUTBOX_STATUS_LABELS: Record<string, string> = {
  pending: 'Pendiente',
  sending: 'Enviando',
  sent: 'Enviado',
  failed: 'Fallido',
  dead: 'Agotado',
}

export const OUTBOX_STATUSES = ['pending', 'sending', 'sent', 'failed', 'dead'] as const

export function outboxStatusLabel(status: string): string {
  return OUTBOX_STATUS_LABELS[status] ?? status
}

export function outboxStatusVariant(status: string): SemanticBadgeVariant {
  switch (status) {
    case 'sent':
      return 'success'
    case 'pending':
    case 'sending':
      return 'info'
    case 'failed':
      return 'warning'
    case 'dead':
      return 'danger'
    default:
      return 'neutral'
  }
}

/** Solo failed y dead se pueden reencolar a mano. */
export function outboxCanRetry(status: string): boolean {
  return status === 'failed' || status === 'dead'
}

export const OUTBOX_CHANNEL_LABELS: Record<string, string> = {
  email: 'Correo',
  log: 'Log (desarrollo)',
}

export function outboxChannelLabel(channel: string): string {
  return OUTBOX_CHANNEL_LABELS[channel] ?? channel
}

/** Query string del listado: estado, página y orden. */
export function buildOutboxListParams(opts: {
  status?: string
  page?: number
  pageSize?: number
  sort?: SortState
}): Record<string, string | number> {
  const params: Record<string, string | number> = {}
  if (opts.status) params.status = opts.status
  appendPageParams(params, opts.page ?? 1, opts.pageSize ?? DEFAULT_LIST_PAGE_SIZE)
  return opts.sort ? withSort(params, opts.sort) : params
}
