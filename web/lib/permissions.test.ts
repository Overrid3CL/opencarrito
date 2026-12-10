import { describe, expect, it } from 'vitest'
import { PERM, hasAllPerms, hasAnyPerm, hasPerm } from '@/lib/permissions'

const nav = { permissions: [PERM.orderView, PERM.settingsManage] }

describe('hasPerm', () => {
  it('concede solo las claves publicadas', () => {
    expect(hasPerm(nav, PERM.orderView)).toBe(true)
    expect(hasPerm(nav, PERM.storeManage)).toBe(false)
  })

  it('niega sin nav o sin permisos', () => {
    expect(hasPerm(undefined, PERM.orderView)).toBe(false)
    expect(hasPerm({}, PERM.orderView)).toBe(false)
    expect(hasPerm({ permissions: [] }, PERM.orderView)).toBe(false)
  })
})

describe('hasAnyPerm / hasAllPerms', () => {
  it('hasAnyPerm', () => {
    expect(hasAnyPerm(nav, [PERM.storeManage, PERM.settingsManage])).toBe(true)
    expect(hasAnyPerm(nav, [PERM.storeManage, PERM.auditView])).toBe(false)
  })

  it('hasAllPerms', () => {
    expect(hasAllPerms(nav, [PERM.orderView, PERM.settingsManage])).toBe(true)
    expect(hasAllPerms(nav, [PERM.orderView, PERM.storeManage])).toBe(false)
  })
})
