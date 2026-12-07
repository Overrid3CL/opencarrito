import { describe, expect, it } from 'vitest'
import {
  emailOnlySchema,
  loginSchema,
  registerSchema,
  resetPasswordSchema,
  twoFactorSchema,
} from '@/lib/schemas/auth'

describe('loginSchema', () => {
  const valid = { email: 'user@example.com', password: 'secret' }

  it('passes with valid email and password', () => {
    expect(loginSchema.safeParse(valid).success).toBe(true)
  })

  it('fails with invalid email', () => {
    const result = loginSchema.safeParse({ ...valid, email: 'not-an-email' })
    expect(result.success).toBe(false)
  })

  it('fails with empty password', () => {
    const result = loginSchema.safeParse({ ...valid, password: '' })
    expect(result.success).toBe(false)
  })

  it('defaults next to empty string', () => {
    const result = loginSchema.safeParse(valid)
    expect(result.success && result.data.next).toBe('')
  })

  it('accepts next when provided', () => {
    const result = loginSchema.safeParse({ ...valid, next: '/dashboard' })
    expect(result.success && result.data.next).toBe('/dashboard')
  })
})

describe('registerSchema', () => {
  const valid = { email: 'user@example.com', password: 'strongpass1' }

  it('passes with valid inputs', () => {
    expect(registerSchema.safeParse(valid).success).toBe(true)
  })

  it('fails with password shorter than 8 chars', () => {
    const result = registerSchema.safeParse({ ...valid, password: 'short1' })
    expect(result.success).toBe(false)
  })

  it('fails with invalid email', () => {
    const result = registerSchema.safeParse({ ...valid, email: 'bad' })
    expect(result.success).toBe(false)
  })

  it('passes with exactly 8 character password with letter + digit', () => {
    const result = registerSchema.safeParse({ ...valid, password: 'abcdefg1' })
    expect(result.success).toBe(true)
  })

  // AUTH-01: alineado con el backend — exige al menos una letra y un dígito.
  it('fails with digits-only password (no letter)', () => {
    const result = registerSchema.safeParse({ ...valid, password: '12345678' })
    expect(result.success).toBe(false)
  })

  it('fails with letters-only password (no digit)', () => {
    const result = registerSchema.safeParse({ ...valid, password: 'abcdefgh' })
    expect(result.success).toBe(false)
  })

  it('fails with password longer than 128 chars', () => {
    const result = registerSchema.safeParse({ ...valid, password: 'a1'.repeat(65) })
    expect(result.success).toBe(false)
  })
})

describe('emailOnlySchema', () => {
  it('passes with valid email', () => {
    expect(emailOnlySchema.safeParse({ email: 'a@b.com' }).success).toBe(true)
  })

  it('fails with invalid email', () => {
    expect(emailOnlySchema.safeParse({ email: 'nope' }).success).toBe(false)
  })
})

describe('resetPasswordSchema', () => {
  const valid = { token: 'tok123', password: 'newpassword1' }

  it('passes with valid token and password', () => {
    expect(resetPasswordSchema.safeParse(valid).success).toBe(true)
  })

  it('fails with short password', () => {
    const result = resetPasswordSchema.safeParse({ ...valid, password: 'short1' })
    expect(result.success).toBe(false)
  })

  // AUTH-01: misma regla de letra + dígito que el backend.
  it('fails with letters-only password', () => {
    const result = resetPasswordSchema.safeParse({ ...valid, password: 'onlyletters' })
    expect(result.success).toBe(false)
  })
})

describe('twoFactorSchema', () => {
  it('passes with a valid code', () => {
    expect(twoFactorSchema.safeParse({ code: '123456' }).success).toBe(true)
  })

  it('fails with empty code', () => {
    const result = twoFactorSchema.safeParse({ code: '' })
    expect(result.success).toBe(false)
  })

  it('defaults trust_device to "0"', () => {
    const result = twoFactorSchema.safeParse({ code: '123456' })
    expect(result.success && result.data.trust_device).toBe('0')
  })

  it('accepts trust_device "1"', () => {
    const result = twoFactorSchema.safeParse({ code: '123456', trust_device: '1' })
    expect(result.success && result.data.trust_device).toBe('1')
  })

  it('rejects invalid trust_device value', () => {
    const result = twoFactorSchema.safeParse({ code: '123456', trust_device: '2' })
    expect(result.success).toBe(false)
  })
})
