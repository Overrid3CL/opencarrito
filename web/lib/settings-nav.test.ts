import { describe, expect, it } from 'vitest'
import { PERM } from '@/lib/permissions'
import {
  GENERAL_TABS,
  LAST_APP_PATH_KEY,
  SETTINGS_SECTIONS,
  SETTINGS_SECTION_LABELS,
  TEAM_TABS,
  canAccessSettings,
  findSettingsSection,
  isSettingsPath,
  readLastAppPath,
  rememberLastAppPath,
  resolveGeneralTabs,
  resolveSettingsSections,
  resolveSettingsSectionsByGroup,
  resolveTeamTabs,
  settingsEntryUrl,
} from '@/lib/settings-nav'

/** Permisos de owner/admin: ven todas las secciones. */
const ALL_PERMISSIONS = Object.values(PERM)

function fakeStorage(initial: Record<string, string> = {}) {
  const data = { ...initial }
  return {
    data,
    getItem: (key: string) => data[key] ?? null,
    setItem: (key: string, value: string) => {
      data[key] = value
    },
  }
}

describe('resolveSettingsSections', () => {
  it('keeps the workspace sections for a full permission set', () => {
    const codes = resolveSettingsSections({
      permissions: ALL_PERMISSIONS,
      enabledModules: [],
    }).map((s) => s.code)
    expect(codes).toContain('general')
    expect(codes).toContain('danger')
    expect(codes).not.toContain('subscription')
  })

  it('keeps non-gated sections regardless of nav state', () => {
    const sections = resolveSettingsSections({ permissions: ALL_PERMISSIONS })
    const codes = sections.map((s) => s.code)
    for (const code of ['general', 'team', 'modules', 'danger']) {
      expect(codes).toContain(code)
    }
  })

  it('exposes the audit log section before the danger zone', () => {
    const codes = resolveSettingsSections({ permissions: ALL_PERMISSIONS }).map((s) => s.code)
    expect(codes).toContain('audit')
    expect(codes.indexOf('audit')).toBeLessThan(codes.indexOf('danger'))
    const audit = SETTINGS_SECTIONS.find((s) => s.code === 'audit')
    expect(audit?.url).toBe('/settings/audit')
    expect(SETTINGS_SECTION_LABELS.audit).toBe('Auditoría')
  })

  it('expone la sección Tienda con store.manage', () => {
    const section = SETTINGS_SECTIONS.find((s) => s.code === 'store')
    expect(section?.title).toBe('Tienda')
    expect(section?.url).toBe('/settings/store')
    expect(section?.menuGroup).toBe('workspace')
    expect(section?.permissions).toEqual([PERM.storeManage])
    expect(SETTINGS_SECTION_LABELS.store).toBe('Tienda')
    const only = resolveSettingsSections({ permissions: [PERM.storeManage] }).map((s) => s.code)
    expect(only).toEqual(['store', 'shipping'])
  })

  it('expone la sección Despacho con store.manage, después de Tienda', () => {
    const section = SETTINGS_SECTIONS.find((s) => s.code === 'shipping')
    expect(section?.title).toBe('Despacho')
    expect(section?.url).toBe('/settings/shipping')
    expect(section?.menuGroup).toBe('workspace')
    expect(section?.permissions).toEqual([PERM.storeManage])
    expect(SETTINGS_SECTION_LABELS.shipping).toBe('Despacho')
    const codes = SETTINGS_SECTIONS.map((s) => s.code)
    expect(codes.indexOf('shipping')).toBe(codes.indexOf('store') + 1)
    for (const path of ['/settings/shipping', '/settings/shipping/zones/new', '/settings/shipping/zones/abc/edit']) {
      expect(findSettingsSection(path)?.code).toBe('shipping')
    }
    expect(resolveSettingsSections({ permissions: [PERM.auditView] }).map((s) => s.code)).not.toContain('shipping')
  })

  it('expone la sección Pagos con payment.manage', () => {
    const section = SETTINGS_SECTIONS.find((s) => s.code === 'payments')
    expect(section?.title).toBe('Pagos')
    expect(section?.url).toBe('/settings/payments')
    expect(section?.menuGroup).toBe('workspace')
    expect(section?.permissions).toEqual([PERM.paymentManage])
    expect(SETTINGS_SECTION_LABELS.payments).toBe('Pagos')
    const only = resolveSettingsSections({ permissions: [PERM.paymentManage] }).map((s) => s.code)
    expect(only).toEqual(['payments'])
  })

  it('exposes the API keys section', () => {
    const section = resolveSettingsSections({
      permissions: ALL_PERMISSIONS,
      enabledModules: [],
    }).find((s) => s.code === 'api-keys')
    expect(section?.url).toBe('/settings/api-keys')
    expect(section?.title).toBe('API keys')
    expect(SETTINGS_SECTION_LABELS['api-keys']).toBe('API keys')
  })

  it('shows nothing without permissions and filters sections by permission', () => {
    expect(resolveSettingsSections({})).toEqual([])
    const codes = resolveSettingsSections({
      permissions: [PERM.auditView, PERM.apikeyManage],
    }).map((s) => s.code)
    expect(codes).toEqual(['audit', 'api-keys'])
  })

  it('requires settings.manage for general, modules and danger', () => {
    const without = resolveSettingsSections({ permissions: [PERM.teamView] }).map((s) => s.code)
    for (const code of ['general', 'modules', 'danger']) {
      expect(without).not.toContain(code)
    }
    const withPerm = resolveSettingsSections({ permissions: [PERM.settingsManage] }).map(
      (s) => s.code,
    )
    expect(withPerm).toEqual(['general', 'modules', 'danger'])
  })

  it('requires only team.view for the team section', () => {
    const only = (permissions: string[]) =>
      resolveSettingsSections({ permissions }).map((s) => s.code)
    // Un rol personalizado que solo administra el equipo ve Equipo y nada más.
    expect(only([PERM.teamView])).toEqual(['team'])
    expect(only([PERM.settingsManage])).not.toContain('team')
    expect(only([PERM.settingsManage, PERM.teamView])).toContain('team')
  })

  it('does not expose General or Team sub-tabs as sidebar sections', () => {
    const codes = resolveSettingsSections({ permissions: ALL_PERMISSIONS }).map((s) => s.code)
    for (const code of ['members', 'roles', 'taxes']) {
      expect(codes).not.toContain(code)
    }
  })
})

describe('resolveSettingsSectionsByGroup', () => {
  it('splits visible sections into workspace and advanced groups', () => {
    const { workspace, advanced } = resolveSettingsSectionsByGroup({
      permissions: ALL_PERMISSIONS,
    })
    expect(workspace.map((s) => s.code)).toEqual([
      'general',
      'team',
      'modules',
      'store',
      'shipping',
      'payments',
      'webhooks',
    ])
    expect(advanced.map((s) => s.code)).toEqual(['audit', 'api-keys', 'danger'])
  })

  it('returns empty groups without permissions', () => {
    expect(resolveSettingsSectionsByGroup({})).toEqual({ workspace: [], advanced: [] })
  })
})

describe('canAccessSettings / settingsEntryUrl', () => {
  it('is false without permissions and true with any section permission', () => {
    expect(canAccessSettings({})).toBe(false)
    expect(canAccessSettings({ permissions: [PERM.orderView] })).toBe(false)
    expect(canAccessSettings({ permissions: [PERM.auditView] })).toBe(true)
  })

  it('points the entry link at the first visible section', () => {
    expect(settingsEntryUrl({ permissions: ALL_PERMISSIONS })).toBe('/settings/general')
    expect(settingsEntryUrl({ permissions: [PERM.apikeyManage] })).toBe('/settings/api-keys')
  })
})

describe('findSettingsSection', () => {
  const code = (path: string) => findSettingsSection(path)?.code

  it('matches exact urls and sub-routes', () => {
    expect(code('/settings/general')).toBe('general')
    expect(code('/settings/audit/export.csv')).toBe('audit')
    expect(code('/settings/api-keys/')).toBe('api-keys')
  })

  it('maps sub-tab routes to their parent section', () => {
    expect(code('/settings/taxes')).toBe('general')
    expect(code('/settings/members')).toBe('team')
    expect(code('/settings/roles')).toBe('team')
    expect(code('/settings/roles/abc-123')).toBe('team')
  })

  it('ignores query strings and unrelated paths', () => {
    expect(code('/settings/members?page=2')).toBe('team')
    expect(code('/settings')).toBeUndefined()
    expect(code('/settings/generalx')).toBeUndefined()
    expect(code('/orders')).toBeUndefined()
  })
})

describe('isSettingsPath', () => {
  it('detects the settings area only', () => {
    expect(isSettingsPath('/settings')).toBe(true)
    expect(isSettingsPath('/settings/')).toBe(true)
    expect(isSettingsPath('/settings/roles/1')).toBe(true)
    expect(isSettingsPath('/settings?x=1')).toBe(true)
    expect(isSettingsPath('/settingsx')).toBe(false)
    expect(isSettingsPath('/orders')).toBe(false)
    expect(isSettingsPath('/')).toBe(false)
  })
})

describe('readLastAppPath / rememberLastAppPath', () => {
  it('falls back to "/" with no storage or empty storage', () => {
    expect(readLastAppPath(null)).toBe('/')
    expect(readLastAppPath(undefined)).toBe('/')
    expect(readLastAppPath(fakeStorage())).toBe('/')
  })

  it('remembers and reads back an internal path', () => {
    const storage = fakeStorage()
    rememberLastAppPath(storage, '/orders?page=2')
    expect(storage.data[LAST_APP_PATH_KEY]).toBe('/orders?page=2')
    expect(readLastAppPath(storage)).toBe('/orders?page=2')
  })

  it('never stores settings paths or external-looking values', () => {
    const storage = fakeStorage()
    rememberLastAppPath(storage, '/settings/general')
    rememberLastAppPath(storage, '//evil.example')
    rememberLastAppPath(storage, 'https://evil.example')
    expect(storage.data).toEqual({})
  })

  it('ignores tampered stored values', () => {
    for (const value of ['//evil.example', 'https://evil.example', '/settings/roles']) {
      expect(readLastAppPath(fakeStorage({ [LAST_APP_PATH_KEY]: value }))).toBe('/')
    }
  })

  it('survives storage that throws', () => {
    const broken = {
      getItem: () => {
        throw new Error('blocked')
      },
      setItem: () => {
        throw new Error('blocked')
      },
    }
    expect(readLastAppPath(broken)).toBe('/')
    expect(() => rememberLastAppPath(broken, '/orders')).not.toThrow()
  })
})

describe('SETTINGS_SECTION_LABELS', () => {
  it('covers every sidebar section plus the sub-tab pages', () => {
    for (const section of SETTINGS_SECTIONS) {
      expect(SETTINGS_SECTION_LABELS[section.code]).toBe(section.title)
    }
    expect(SETTINGS_SECTION_LABELS.taxes).toBe('Impuestos')
  })

  it('labels the members, roles and taxes sub-tabs', () => {
    expect(SETTINGS_SECTION_LABELS.members).toBe('Miembros')
    expect(SETTINGS_SECTION_LABELS.roles).toBe('Roles')
    expect(SETTINGS_SECTION_LABELS.taxes).toBe('Impuestos')
  })
})

describe('GENERAL_TABS', () => {
  it('exposes general and taxes as route-based sub-tabs', () => {
    expect(GENERAL_TABS.map((t) => t.code)).toEqual(['general', 'taxes'])
    expect(GENERAL_TABS.every((t) => t.icon != null)).toBe(true)
  })
})

describe('resolveGeneralTabs', () => {
  it('returns general and taxes with settings.manage, nothing without permissions', () => {
    const codes = resolveGeneralTabs({ permissions: [PERM.settingsManage] }).map((t) => t.code)
    expect(codes).toEqual(['general', 'taxes'])
    expect(resolveGeneralTabs({})).toEqual([])
  })
})

describe('TEAM_TABS / resolveTeamTabs', () => {
  it('exposes members and roles gated by team.view', () => {
    expect(TEAM_TABS.map((t) => t.code)).toEqual(['members', 'roles'])
    expect(resolveTeamTabs({ permissions: [PERM.teamView] }).map((t) => t.code)).toEqual([
      'members',
      'roles',
    ])
    expect(resolveTeamTabs({})).toEqual([])
  })
})
