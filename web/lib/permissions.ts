import type { NavProps } from '@/types'

/**
 * Chequeo de permisos del lado del cliente, solo para decidir QUÉ SE MUESTRA.
 * La autorización real la hace siempre el servidor (`appmw.RequirePermission`
 * y los services): aquí solo se evita ofrecer atajos que terminarían en 403.
 *
 * `nav.permissions` son las claves que el usuario tiene en la organización
 * activa, calculadas por el backend con el mismo conjunto que usa para
 * autorizar. Ausente o vacía significa "ningún permiso" (p. ej. sin
 * organización activa): no hay fallback por rol.
 */
export type PermissionKey = string

/** Subconjunto de `nav` que basta para resolver un permiso. */
export type PermissionSource = Pick<NavProps, 'permissions'>

/**
 * Claves del catálogo del backend. Cada feature las registra con
 * `permission.Register` (Go); mantén esta lista alineada con
 * `internal/platform/permission/legacy.go`.
 */
export const PERM = {
  clientCreate: 'client.create',
  clientEdit: 'client.edit',
  clientArchive: 'client.archive',
  clientRestore: 'client.restore',
  clientViewInternalNotes: 'client.view_internal_notes',
  settingsManage: 'settings.manage',
  settingsDeleteOrg: 'settings.delete_org',
  teamView: 'team.view',
  teamManage: 'team.manage',
  apikeyManage: 'apikey.manage',
  storeManage: 'store.manage',
  paymentManage: 'payment.manage',
  catalogView: 'catalog.view',
  orderView: 'order.view',
  auditView: 'audit.view',
  publicLinkManage: 'publiclink.manage',
  assistantUse: 'assistant.use',
} as const satisfies Record<string, PermissionKey>

/** ¿El usuario tiene `key`? Sin `nav` o sin permisos publicados se niega. */
export function hasPerm(source: PermissionSource | undefined, key: PermissionKey): boolean {
  return source?.permissions?.includes(key) ?? false
}

/** ¿Alguna de las claves? Lista vacía es `false`: no concede nada por omisión. */
export function hasAnyPerm(
  source: PermissionSource | undefined,
  keys: readonly PermissionKey[],
): boolean {
  return keys.some((key) => hasPerm(source, key))
}

/** ¿Todas las claves? Lista vacía es `true`, como cualquier cuantificador universal. */
export function hasAllPerms(
  source: PermissionSource | undefined,
  keys: readonly PermissionKey[],
): boolean {
  return keys.every((key) => hasPerm(source, key))
}
