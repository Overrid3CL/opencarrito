import { describe, expect, it } from 'vitest'
import { formatCLP } from '@/lib/clp'

describe('formatCLP', () => {
  it('agrupa los miles con punto', () => {
    expect(formatCLP(0)).toBe('$0')
    expect(formatCLP(990)).toBe('$990')
    expect(formatCLP(12990)).toBe('$12.990')
    expect(formatCLP(1234567)).toBe('$1.234.567')
  })
})
