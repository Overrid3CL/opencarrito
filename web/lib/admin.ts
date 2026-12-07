import { DEFAULT_LIST_PAGE_SIZE, appendPageParams } from '@/lib/list-pagination'
import { withSort, type SortState } from '@/lib/list-sort'

/** Rol DENTRO de una organización (organization_members.role), no el de plataforma. */
const ORG_ROLE_LABELS: Record<string, string> = {
  owner: 'Propietario',
  admin: 'Administrador',
  member: 'Miembro',
}

export function adminOrgRoleLabel(role: string): string {
  return ORG_ROLE_LABELS[role] ?? role
}

/** Query params de los listados de /admin; omite los valores por defecto. */
export function buildAdminListParams(opts: {
  query?: string
  status?: string
  page?: number
  pageSize?: number
  sort?: SortState
}): Record<string, string | number> {
  const params: Record<string, string | number> = {}
  const q = (opts.query ?? '').trim()
  if (q) params.q = q
  if (opts.status) params.status = opts.status
  appendPageParams(params, opts.page ?? 1, opts.pageSize ?? DEFAULT_LIST_PAGE_SIZE)
  return opts.sort ? withSort(params, opts.sort) : params
}

export type ImpersonationRemaining = {
  expired: boolean
  minutes: number
}

/** Minutos que le quedan a una sesión de soporte (redondeado hacia arriba). */
export function impersonationRemaining(expiresAt: string, now: Date = new Date()): ImpersonationRemaining {
  const end = new Date(expiresAt).getTime()
  if (Number.isNaN(end)) return { expired: true, minutes: 0 }
  const ms = end - now.getTime()
  if (ms <= 0) return { expired: true, minutes: 0 }
  return { expired: false, minutes: Math.ceil(ms / 60000) }
}

export function impersonationRemainingLabel(expiresAt: string, now: Date = new Date()): string {
  const { expired, minutes } = impersonationRemaining(expiresAt, now)
  if (expired) return 'La sesión de soporte expiró'
  if (minutes <= 1) return 'Termina en menos de 1 minuto'
  return `Termina en ${minutes} min`
}

/** Nombre a mostrar de un usuario: nombre visible o, si falta, el correo. */
export function adminUserLabel(u: { displayName?: string; email: string }): string {
  return u.displayName?.trim() || u.email
}

/** Etiqueta de las acciones de operador (códigos platform.* de audit_log) para el historial de la ficha. */
const PLATFORM_ACTION_LABELS: Record<string, string> = {
  'platform.outbound_message_retried': 'Reintentó un mensaje saliente',
}

export function adminPlatformActionLabel(action: string): string {
  return PLATFORM_ACTION_LABELS[action] ?? action
}
