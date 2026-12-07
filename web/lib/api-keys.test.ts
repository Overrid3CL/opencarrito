import { describe, expect, it } from 'vitest'
import {
  API_KEY_SCOPES,
  apiKeyScopeLabel,
  apiKeyStatus,
  canRevokeApiKey,
  curlExample,
  expirationToISO,
  todayISODate,
} from '@/lib/api-keys'

describe('apiKeyScopeLabel', () => {
  it('labels both scopes and falls back to the raw value', () => {
    expect(apiKeyScopeLabel('read')).toBe('Solo lectura')
    expect(apiKeyScopeLabel('read_write')).toBe('Lectura y escritura')
    expect(apiKeyScopeLabel('root')).toBe('root')
    expect(API_KEY_SCOPES.map((s) => s.value)).toEqual(['read', 'read_write'])
  })
})

describe('apiKeyStatus', () => {
  it('maps every status to a label and a variant', () => {
    expect(apiKeyStatus('active')).toEqual({ label: 'Activa', variant: 'default' })
    expect(apiKeyStatus('expired').label).toBe('Expirada')
    expect(apiKeyStatus('revoked').variant).toBe('destructive')
    expect(apiKeyStatus('???').variant).toBe('outline')
  })
})

describe('canRevokeApiKey', () => {
  it('only revoked keys cannot be revoked again', () => {
    expect(canRevokeApiKey('active')).toBe(true)
    expect(canRevokeApiKey('expired')).toBe(true)
    expect(canRevokeApiKey('revoked')).toBe(false)
  })
})

describe('expirationToISO', () => {
  it('returns empty for empty or malformed input (no expiration)', () => {
    expect(expirationToISO('')).toBe('')
    expect(expirationToISO('  ')).toBe('')
    expect(expirationToISO('12/05/2026')).toBe('')
    expect(expirationToISO('2026-13-01')).toBe('')
    expect(expirationToISO('2026-02-31')).toBe('')
  })

  it('maps the day to its last second in the browser time zone, as an RFC 3339 instant', () => {
    const iso = expirationToISO('2030-06-15')
    expect(iso).toMatch(/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z$/)
    const local = new Date(iso)
    expect([local.getFullYear(), local.getMonth(), local.getDate()]).toEqual([2030, 5, 15])
    expect([local.getHours(), local.getMinutes(), local.getSeconds()]).toEqual([23, 59, 59])
  })

  it('trims whitespace', () => {
    expect(expirationToISO(' 2030-06-15 ')).toBe(expirationToISO('2030-06-15'))
  })
})

describe('todayISODate', () => {
  it('formats the local date with zero padding', () => {
    expect(todayISODate(new Date(2026, 0, 5, 10, 0, 0))).toBe('2026-01-05')
    expect(todayISODate(new Date(2026, 11, 31, 23, 59, 59))).toBe('2026-12-31')
  })
})

describe('curlExample', () => {
  it('builds a ready-to-run command against /api/v1/me', () => {
    expect(curlExample('ak_abc', 'https://app.example.cl/')).toBe(
      'curl -H "Authorization: Bearer ak_abc" https://app.example.cl/api/v1/me',
    )
  })
})
