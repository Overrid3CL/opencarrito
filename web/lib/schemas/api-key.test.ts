import { describe, expect, it } from 'vitest'
import { createApiKeySchema } from '@/lib/schemas/api-key'

const inTwoDays = () => {
  const d = new Date()
  d.setDate(d.getDate() + 2)
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`
}

describe('createApiKeySchema', () => {
  it('accepts a name, a scope and no expiration', () => {
    const r = createApiKeySchema.safeParse({ name: '  Integración ERP ', scope: 'read', expires_on: '' })
    expect(r.success).toBe(true)
    if (r.success) {
      expect(r.data.name).toBe('Integración ERP')
    }
  })

  it('accepts a future expiration day', () => {
    expect(
      createApiKeySchema.safeParse({ name: 'k', scope: 'read_write', expires_on: inTwoDays() }).success,
    ).toBe(true)
  })

  it('rejects an empty or whitespace-only name', () => {
    expect(createApiKeySchema.safeParse({ name: '   ', scope: 'read', expires_on: '' }).success).toBe(false)
  })

  it('rejects names longer than 80 characters', () => {
    expect(createApiKeySchema.safeParse({ name: 'x'.repeat(81), scope: 'read', expires_on: '' }).success).toBe(false)
    expect(createApiKeySchema.safeParse({ name: 'x'.repeat(80), scope: 'read', expires_on: '' }).success).toBe(true)
  })

  it('rejects unknown scopes', () => {
    expect(createApiKeySchema.safeParse({ name: 'k', scope: 'admin', expires_on: '' }).success).toBe(false)
  })

  it('rejects past or malformed expiration', () => {
    expect(createApiKeySchema.safeParse({ name: 'k', scope: 'read', expires_on: '2001-01-01' }).success).toBe(false)
    expect(createApiKeySchema.safeParse({ name: 'k', scope: 'read', expires_on: 'mañana' }).success).toBe(false)
  })
})
