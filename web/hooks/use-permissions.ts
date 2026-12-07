import { usePage } from '@inertiajs/react'
import { useMemo } from 'react'
import { hasAllPerms, hasAnyPerm, hasPerm, type PermissionKey } from '@/lib/permissions'
import type { PageProps } from '@/types'

/**
 * Permisos del usuario en la organización activa (`nav.permissions`).
 *
 * ```tsx
 * const { can } = usePermissions()
 * {can(PERM.clientCreate) ? <Button>Nuevo cliente</Button> : null}
 * ```
 *
 * Solo refleja: oculta lo que el servidor rechazaría. No sustituye al backend.
 */
export function usePermissions() {
  const { nav } = usePage<PageProps>().props
  return useMemo(
    () => ({
      permissions: nav?.permissions ?? [],
      can: (key: PermissionKey) => hasPerm(nav, key),
      canAny: (keys: readonly PermissionKey[]) => hasAnyPerm(nav, keys),
      canAll: (keys: readonly PermissionKey[]) => hasAllPerms(nav, keys),
    }),
    [nav],
  )
}
