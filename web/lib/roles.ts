import type { PermissionGroupDTO, RoleDTO } from '@/types'

/** Etiqueta en español del rol base (el texto de `organization_members.role`). */
export function baseRoleLabel(base: string): string {
  switch (base) {
    case 'owner':
      return 'Propietario'
    case 'admin':
      return 'Administrador'
    default:
      return 'Miembro'
  }
}

/** Claves de un grupo que el usuario puede marcar (las exclusivas del propietario nunca). */
export function selectableKeys(group: PermissionGroupDTO, grantable: readonly string[]): string[] {
  return group.permissions
    .filter((p) => !p.ownerOnly && grantable.includes(p.key))
    .map((p) => p.key)
}

/** Marca o desmarca una clave, sin duplicar y sin mutar la lista original. */
export function toggleKey(selected: readonly string[], key: string, on: boolean): string[] {
  const without = selected.filter((k) => k !== key)
  return on ? [...without, key] : without
}

/** Marca o desmarca todas las claves seleccionables de un grupo. */
export function toggleGroup(
  selected: readonly string[],
  group: PermissionGroupDTO,
  grantable: readonly string[],
  on: boolean,
): string[] {
  const keys = selectableKeys(group, grantable)
  const without = selected.filter((k) => !keys.includes(k))
  return on ? [...without, ...keys] : without
}

export type GroupState = 'all' | 'some' | 'none'

/** Estado del checkbox de cabecera de un grupo, calculado sobre sus claves seleccionables. */
export function groupState(
  group: PermissionGroupDTO,
  selected: readonly string[],
  grantable: readonly string[],
): GroupState {
  const keys = selectableKeys(group, grantable)
  if (keys.length === 0) return 'none'
  const count = keys.filter((k) => selected.includes(k)).length
  if (count === 0) return 'none'
  return count === keys.length ? 'all' : 'some'
}

/** Igualdad de conjuntos de claves, sin importar el orden. */
export function sameKeys(a: readonly string[], b: readonly string[]): boolean {
  if (a.length !== b.length) return false
  const set = new Set(a)
  return b.every((k) => set.has(k))
}

/** Roles que se pueden elegir al asignar o invitar: asignables y nunca el propietario. */
export function assignableRoles(roles: readonly RoleDTO[]): RoleDTO[] {
  return roles.filter((r) => r.assignable && r.baseRole !== 'owner')
}

/** Roles destino al borrar uno: cualquiera asignable salvo el que se borra. */
export function reassignTargets(roles: readonly RoleDTO[], deletingId: string): RoleDTO[] {
  return assignableRoles(roles).filter((r) => r.id !== deletingId)
}
