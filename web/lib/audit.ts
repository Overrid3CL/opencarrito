import { DEFAULT_LIST_PAGE_SIZE, appendPageParams } from '@/lib/list-pagination'

/** Fila del registro de auditoría (ver internal/feature/auditlog/dto.go). */
export type AuditEntryDTO = {
  id: string
  occurredAt: string
  actorType: 'user' | 'api_key' | 'system' | string
  actorId: string
  actorLabel: string
  viaSupport: boolean
  action: string
  entityType: string
  entityId: string
  entityLabel: string
  ip: string
  metadata: Record<string, unknown>
}

export type AuditActorOption = { id: string; type: string; label: string }

export type AuditFilters = {
  action: string
  actor: string
  /** YYYY-MM-DD */
  from: string
  /** YYYY-MM-DD */
  to: string
}

export const EMPTY_AUDIT_FILTERS: AuditFilters = { action: '', actor: '', from: '', to: '' }

/**
 * Etiquetas en español de cada acción (códigos de internal/platform/audit/actions.go).
 * Una acción nueva en Go necesita su etiqueta aquí: un test de Go lo verifica.
 */
export const AUDIT_ACTION_LABELS: Record<string, string> = {
  'member.invited': 'Invitó a un miembro',
  'invitation.revoked': 'Revocó una invitación',
  'invitation.accepted': 'Aceptó una invitación',
  'member.removed': 'Eliminó a un miembro',
  'member.role_changed': 'Cambió el rol de un miembro',
  'role.created': 'Creó un rol',
  'role.updated': 'Editó un rol',
  'role.permissions_changed': 'Cambió los permisos de un rol',
  'role.deleted': 'Eliminó un rol',
  'organization.updated': 'Actualizó los datos de la organización',
  'organization.module_changed': 'Activó o desactivó un módulo',
  'organization.flag_changed': 'Cambió una opción de módulo',
  'organization.logo_updated': 'Actualizó el logo',
  'organization.logo_removed': 'Eliminó el logo',
  'organization.deleted': 'Eliminó la organización',
  'tax_rate.created': 'Creó un impuesto',
  'tax_rate.updated': 'Editó un impuesto',
  'tax_rate.deleted': 'Eliminó un impuesto',
  'tax_rate.default_set': 'Cambió el impuesto predeterminado',
  'api_key.created': 'Creó una API key',
  'api_key.revoked': 'Revocó una API key',
  'store.updated': 'Actualizó la tienda',
  'store.domain_added': 'Agregó un dominio de la tienda',
  'store.domain_removed': 'Eliminó un dominio de la tienda',
  'store.key_rotated': 'Rotó una clave publicable',
  'payment.credentials_updated': 'Actualizó las credenciales de una pasarela',
  'payment.gateway_enabled': 'Habilitó una pasarela',
  'payment.gateway_disabled': 'Deshabilitó una pasarela',
  'order.cancelled': 'Canceló un pedido',
  'order.fulfilled': 'Marcó la entrega de un pedido',
  'order.tracking_updated': 'Actualizó el seguimiento de un pedido',
  'coupon.created': 'Creó un cupón',
  'coupon.updated': 'Actualizó un cupón',
  'coupon.enabled': 'Habilitó un cupón',
  'coupon.disabled': 'Deshabilitó un cupón',
  'shipping.mode_changed': 'Cambió el modo de despacho',
  'shipping.zone_created': 'Creó una zona de despacho',
  'shipping.zone_updated': 'Editó una zona de despacho',
  'shipping.zone_deleted': 'Eliminó una zona de despacho',
  'webhook.endpoint_updated': 'Actualizó un destino de webhook',
  'webhook.secret_rotated': 'Regeneró el secreto de un webhook',
  'webhook.delivery_retried': 'Reenvió una entrega de webhook',
  'public_link.created': 'Creó un enlace público',
  'public_link.revoked': 'Revocó un enlace público',
  'platform.outbound_message_retried': 'Soporte de plataforma reintentó un mensaje saliente',
}

/** Etiqueta legible de una acción; si es desconocida devuelve el código tal cual. */
export function auditActionLabel(action: string): string {
  return AUDIT_ACTION_LABELS[action] ?? action
}

const ACTOR_TYPE_LABELS: Record<string, string> = {
  api_key: 'API key',
  system: 'Sistema',
}

/** Nombre a mostrar del actor (email congelado, nombre de la API key o "Sistema"). */
export function auditActorLabel(entry: Pick<AuditEntryDTO, 'actorType' | 'actorLabel'>): string {
  if (entry.actorLabel) {
    return entry.actorType === 'api_key' ? `API key · ${entry.actorLabel}` : entry.actorLabel
  }
  return ACTOR_TYPE_LABELS[entry.actorType] ?? 'Usuario eliminado'
}

const ENTITY_HREFS: Record<string, (id: string) => string | undefined> = {
  organization: () => '/settings/general',
  member: () => '/settings/members',
  invitation: () => '/settings/members',
  role: (id) => (id ? `/settings/roles/${id}` : '/settings/roles'),
  tax_rate: () => '/settings/taxes',
  api_key: () => '/settings/api-keys',
  coupon: () => '/coupons',
  shipping_zone: (id) => (id ? `/settings/shipping/zones/${id}/edit` : '/settings/shipping'),
}

/** Enlace a la entidad afectada, o undefined cuando no tiene pantalla propia. */
export function auditEntityHref(
  entityType: string,
  entityId: string,
  action = '',
): string | undefined {
  // Una entidad borrada ya no tiene página a la que enlazar.
  if (action.endsWith('.deleted') || action === 'member.removed') {
    return undefined
  }
  return ENTITY_HREFS[entityType]?.(entityId)
}

const ENTITY_TYPE_LABELS: Record<string, string> = {
  organization: 'Organización',
  member: 'Miembro',
  invitation: 'Invitación',
  tax_rate: 'Impuesto',
  api_key: 'API key',
  public_link: 'Enlace público',
  coupon: 'Cupón',
  shipping_zone: 'Zona de despacho',
}

export function auditEntityTypeLabel(entityType: string): string {
  return ENTITY_TYPE_LABELS[entityType] ?? entityType
}

const FIELD_LABELS: Record<string, string> = {
  name: 'nombre',
  legal_name: 'razón social',
  trade_name: 'nombre comercial',
  address_line1: 'dirección',
  city: 'ciudad',
  province: 'provincia',
  email: 'correo',
  phone: 'teléfono',
  tax_id: 'identificador fiscal',
  primary_address: 'dirección principal',
  internal_notes: 'notas internas',
  source_id: 'origen',
  primary_contact_name: 'contacto principal',
  primary_contact_phone: 'teléfono del contacto',
  primary_contact_email: 'correo del contacto',
  primary_contact_role: 'cargo del contacto',
  locations: 'sedes',
  contacts: 'contactos',
}

/** Resumen corto del detalle de un evento (campos cambiados, roles, etc.). */
export function auditDetails(entry: Pick<AuditEntryDTO, 'metadata'>): string {
  const meta = entry.metadata ?? {}
  const parts: string[] = []
  const fields = meta.fields
  if (Array.isArray(fields) && fields.length > 0) {
    const names = fields.map((f) => FIELD_LABELS[String(f)] ?? String(f))
    parts.push(`Campos: ${names.join(', ')}`)
  }
  if (typeof meta.from === 'string' && typeof meta.to === 'string') {
    parts.push(`${meta.from} → ${meta.to}`)
  } else if (typeof meta.role === 'string') {
    parts.push(`Rol: ${meta.role}`)
  }
  if (typeof meta.module === 'string') {
    const flag = typeof meta.flag === 'string' ? ` / ${meta.flag}` : ''
    const state = typeof meta.enabled === 'boolean' ? (meta.enabled ? ' (activado)' : ' (desactivado)') : ''
    parts.push(`Módulo: ${meta.module}${flag}${state}`)
  }
  if (typeof meta.plan === 'string') {
    parts.push(`Plan: ${meta.plan}`)
  }
  return parts.join(' · ')
}

/** Parámetros de URL (query string) para un conjunto de filtros y página. */
export function buildAuditParams(
  filters: AuditFilters,
  page = 1,
  pageSize = DEFAULT_LIST_PAGE_SIZE,
): Record<string, string | number> {
  const params: Record<string, string | number> = {}
  if (filters.action) params.action = filters.action
  if (filters.actor) params.actor = filters.actor
  if (/^\d{4}-\d{2}-\d{2}$/.test(filters.from)) params.from = filters.from
  if (/^\d{4}-\d{2}-\d{2}$/.test(filters.to)) params.to = filters.to
  appendPageParams(params, page, pageSize)
  return params
}

/** URL de exportación CSV con los mismos filtros (sin paginación). */
export function buildAuditExportHref(filters: AuditFilters): string {
  const params = buildAuditParams(filters)
  const search = new URLSearchParams(
    Object.entries(params).map(([k, v]) => [k, String(v)]),
  ).toString()
  return `/settings/audit/export.csv${search ? `?${search}` : ''}`
}

/** True si hay algún filtro aplicado. */
export function hasAuditFilters(filters: AuditFilters): boolean {
  return Boolean(filters.action || filters.actor || filters.from || filters.to)
}

/** Corrige un rango invertido (desde > hasta) intercambiando los extremos. */
export function normalizeAuditRange(filters: AuditFilters): AuditFilters {
  if (filters.from && filters.to && filters.from > filters.to) {
    return { ...filters, from: filters.to, to: filters.from }
  }
  return filters
}
