import { describe, expect, it } from 'vitest'
import {
  assignableRoles,
  baseRoleLabel,
  groupState,
  reassignTargets,
  sameKeys,
  selectableKeys,
  toggleGroup,
  toggleKey,
} from '@/lib/roles'
import type { PermissionGroupDTO, RoleDTO } from '@/types'

const group: PermissionGroupDTO = {
  key: 'client',
  label: 'Clientes',
  permissions: [
    { key: 'client.create', label: 'Crear', ownerOnly: false },
    { key: 'client.edit', label: 'Editar', ownerOnly: false },
    { key: 'client.secret', label: 'Solo owner', ownerOnly: true },
  ],
}

const role = (over: Partial<RoleDTO>): RoleDTO => ({
  id: 'r',
  slug: 'r',
  name: 'R',
  description: '',
  baseRole: 'member',
  isSystem: false,
  memberCount: 0,
  editable: true,
  assignable: true,
  ...over,
})

describe('baseRoleLabel', () => {
  it('traduce los tres roles base', () => {
    expect(baseRoleLabel('owner')).toBe('Propietario')
    expect(baseRoleLabel('admin')).toBe('Administrador')
    expect(baseRoleLabel('member')).toBe('Miembro')
    expect(baseRoleLabel('otro')).toBe('Miembro')
  })
})

describe('selectableKeys', () => {
  it('excluye las claves exclusivas del propietario y las que el usuario no puede conceder', () => {
    expect(selectableKeys(group, ['client.create', 'client.secret'])).toEqual(['client.create'])
  })
})

describe('toggleKey', () => {
  it('agrega sin duplicar y quita sin mutar', () => {
    const base = ['client.edit']
    expect(toggleKey(base, 'client.create', true)).toEqual(['client.edit', 'client.create'])
    expect(toggleKey(['client.edit'], 'client.edit', true)).toEqual(['client.edit'])
    expect(toggleKey(base, 'client.edit', false)).toEqual([])
    expect(base).toEqual(['client.edit'])
  })
})

describe('toggleGroup / groupState', () => {
  const grantable = ['client.create', 'client.edit']
  it('marca y desmarca todo el grupo respetando lo no concedible', () => {
    const all = toggleGroup(['otro.x'], group, grantable, true)
    expect(all.sort()).toEqual(['client.create', 'client.edit', 'otro.x'])
    expect(toggleGroup(all, group, grantable, false)).toEqual(['otro.x'])
  })
  it('calcula el estado de la cabecera', () => {
    expect(groupState(group, [], grantable)).toBe('none')
    expect(groupState(group, ['client.edit'], grantable)).toBe('some')
    expect(groupState(group, grantable, grantable)).toBe('all')
    expect(groupState(group, ['client.edit'], [])).toBe('none')
  })
})

describe('sameKeys', () => {
  it('ignora el orden pero no el contenido', () => {
    expect(sameKeys(['a', 'b'], ['b', 'a'])).toBe(true)
    expect(sameKeys(['a'], ['a', 'b'])).toBe(false)
    expect(sameKeys(['a', 'c'], ['a', 'b'])).toBe(false)
  })
})

describe('assignableRoles / reassignTargets', () => {
  const roles = [
    role({ id: 'o', baseRole: 'owner', isSystem: true }),
    role({ id: 'a', baseRole: 'admin', assignable: false }),
    role({ id: 'm' }),
    role({ id: 'x' }),
  ]
  it('nunca ofrece al propietario ni lo que el usuario no puede asignar', () => {
    expect(assignableRoles(roles).map((r) => r.id)).toEqual(['m', 'x'])
  })
  it('al borrar excluye el propio rol', () => {
    expect(reassignTargets(roles, 'm').map((r) => r.id)).toEqual(['x'])
  })
})
