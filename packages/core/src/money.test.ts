import { describe, expect, it } from 'vitest'
import { formatCLP } from './money'

describe('formatCLP', () => {
  it.each([
    [0, '$0'],
    [990, '$990'],
    [12990, '$12.990'],
    [1234567, '$1.234.567'],
    [999999999999, '$999.999.999.999'],
  ])('formatea %i como %s', (amount, expected) => {
    expect(formatCLP(amount)).toBe(expected)
  })
})
