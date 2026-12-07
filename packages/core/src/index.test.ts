import { describe, it, expect } from 'vitest'
import { VERSION } from './index'

describe('core', () => {
  it('VERSION es un texto no vacío', () => {
    expect(VERSION).toBeTruthy()
    expect(typeof VERSION).toBe('string')
    expect(VERSION.length).toBeGreaterThan(0)
  })
})
