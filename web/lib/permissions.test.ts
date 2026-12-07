import { describe, expect, it } from 'vitest'
import { PERM, hasAllPerms, hasAnyPerm, hasPerm } from '@/lib/permissions'

const nav = { permissions: [PERM.clientCreate, PERM.settingsManage] }

describe('hasPerm', () => {
  it('grants only the published keys', () => {
    expect(hasPerm(nav, PERM.clientCreate)).toBe(true)
    expect(hasPerm(nav, PERM.clientEdit)).toBe(false)
  })

  it('denies everything without nav or without published permissions', () => {
    expect(hasPerm(undefined, PERM.clientCreate)).toBe(false)
    expect(hasPerm({}, PERM.clientCreate)).toBe(false)
    expect(hasPerm({ permissions: [] }, PERM.clientCreate)).toBe(false)
  })
})

describe('hasAnyPerm / hasAllPerms', () => {
  it('any: true when at least one key is granted, false for an empty list', () => {
    expect(hasAnyPerm(nav, [PERM.clientEdit, PERM.settingsManage])).toBe(true)
    expect(hasAnyPerm(nav, [PERM.clientEdit, PERM.auditView])).toBe(false)
    expect(hasAnyPerm(nav, [])).toBe(false)
  })

  it('all: true only when every key is granted, true for an empty list', () => {
    expect(hasAllPerms(nav, [PERM.clientCreate, PERM.settingsManage])).toBe(true)
    expect(hasAllPerms(nav, [PERM.clientCreate, PERM.clientEdit])).toBe(false)
    expect(hasAllPerms(nav, [])).toBe(true)
  })
})

describe('PERM', () => {
  it('uses <feature>.<action> keys with no duplicates', () => {
    const keys = Object.values(PERM)
    expect(new Set(keys).size).toBe(keys.length)
    for (const key of keys) expect(key).toMatch(/^[a-z]+\.[a-z_]+$/)
  })
})
