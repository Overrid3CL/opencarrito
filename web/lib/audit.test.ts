import { describe, expect, it } from 'vitest'
import {
  AUDIT_ACTION_LABELS,
  EMPTY_AUDIT_FILTERS,
  auditActionLabel,
  auditActorLabel,
  auditDetails,
  auditEntityHref,
  buildAuditExportHref,
  buildAuditParams,
  hasAuditFilters,
  normalizeAuditRange,
} from '@/lib/audit'

describe('auditActionLabel', () => {
  it('translates known actions to Spanish', () => {
    expect(auditActionLabel('member.invited')).toBe('Invitó a un miembro')
    expect(auditActionLabel('client.archived')).toBe('Archivó un cliente')
  })

  it('falls back to the raw code for unknown actions', () => {
    expect(auditActionLabel('foo.bar')).toBe('foo.bar')
  })

  it('has a non-empty label for every registered action', () => {
    for (const [code, label] of Object.entries(AUDIT_ACTION_LABELS)) {
      expect(code).toMatch(/^[a-z_]+\.[a-z_]+$/)
      expect(label.length).toBeGreaterThan(3)
    }
  })
})

describe('auditActorLabel', () => {
  it('shows the frozen email of a user', () => {
    expect(auditActorLabel({ actorType: 'user', actorLabel: 'ana@acme.cl' })).toBe('ana@acme.cl')
  })

  it('prefixes API keys and names the system actor', () => {
    expect(auditActorLabel({ actorType: 'api_key', actorLabel: 'Integración ERP' })).toBe(
      'API key · Integración ERP',
    )
    expect(auditActorLabel({ actorType: 'system', actorLabel: '' })).toBe('Sistema')
  })

  it('handles a deleted user without a label', () => {
    expect(auditActorLabel({ actorType: 'user', actorLabel: '' })).toBe('Usuario eliminado')
  })
})

describe('auditEntityHref', () => {
  it('links clients to their page', () => {
    expect(auditEntityHref('client', 'abc', 'client.updated')).toBe('/clients/abc')
  })

  it('links settings entities to their section', () => {
    expect(auditEntityHref('tax_rate', 'x', 'tax_rate.created')).toBe('/settings/taxes')
    expect(auditEntityHref('member', 'u1', 'member.role_changed')).toBe('/settings/members')
  })

  it('does not link entities that were deleted', () => {
    expect(auditEntityHref('tax_rate', 'x', 'tax_rate.deleted')).toBeUndefined()
    expect(auditEntityHref('member', 'u1', 'member.removed')).toBeUndefined()
  })

  it('returns undefined for unknown types and clients without id', () => {
    expect(auditEntityHref('widget', '1')).toBeUndefined()
    expect(auditEntityHref('client', '')).toBeUndefined()
  })
})

describe('auditDetails', () => {
  it('lists changed fields with readable names', () => {
    expect(auditDetails({ metadata: { fields: ['name', 'tax_id'] } })).toBe(
      'Campos: nombre, identificador fiscal',
    )
  })

  it('shows role transitions and module state', () => {
    expect(auditDetails({ metadata: { from: 'member', to: 'admin' } })).toBe('member → admin')
    expect(auditDetails({ metadata: { module: 'billing', enabled: false } })).toBe(
      'Módulo: billing (desactivado)',
    )
  })

  it('is empty without metadata', () => {
    expect(auditDetails({ metadata: {} })).toBe('')
  })
})

describe('buildAuditParams', () => {
  it('omits empty filters and default pagination', () => {
    expect(buildAuditParams(EMPTY_AUDIT_FILTERS)).toEqual({})
  })

  it('includes applied filters and pagination', () => {
    expect(
      buildAuditParams(
        { action: 'client.created', actor: 'u1', from: '2026-01-01', to: '2026-01-31' },
        3,
        50,
      ),
    ).toEqual({
      action: 'client.created',
      actor: 'u1',
      from: '2026-01-01',
      to: '2026-01-31',
      page: 3,
      page_size: 50,
    })
  })

  it('drops malformed dates', () => {
    expect(buildAuditParams({ ...EMPTY_AUDIT_FILTERS, from: '01/01/2026', to: 'x' })).toEqual({})
  })
})

describe('buildAuditExportHref', () => {
  it('exports with the same filters and never paginates', () => {
    expect(buildAuditExportHref(EMPTY_AUDIT_FILTERS)).toBe('/settings/audit/export.csv')
    expect(buildAuditExportHref({ ...EMPTY_AUDIT_FILTERS, action: 'member.removed', from: '2026-02-01' })).toBe(
      '/settings/audit/export.csv?action=member.removed&from=2026-02-01',
    )
  })
})

describe('hasAuditFilters / normalizeAuditRange', () => {
  it('detects applied filters', () => {
    expect(hasAuditFilters(EMPTY_AUDIT_FILTERS)).toBe(false)
    expect(hasAuditFilters({ ...EMPTY_AUDIT_FILTERS, actor: 'u1' })).toBe(true)
  })

  it('swaps an inverted date range', () => {
    expect(
      normalizeAuditRange({ ...EMPTY_AUDIT_FILTERS, from: '2026-03-10', to: '2026-03-01' }),
    ).toEqual({ ...EMPTY_AUDIT_FILTERS, from: '2026-03-01', to: '2026-03-10' })
  })
})
