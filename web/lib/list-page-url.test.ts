import { describe, expect, it } from 'vitest'
import { parseListSearchParams } from '@/lib/list-page-url'

describe('parseListSearchParams', () => {
  it('extracts specified keys from URL query string', () => {
    const result = parseListSearchParams('/clients?page=2&q=acme', ['page', 'q'])
    expect(result).toEqual({ page: '2', q: 'acme' })
  })

  it('ignores keys not in the requested list', () => {
    const result = parseListSearchParams('/clients?page=1&hidden=x', ['page'])
    expect(result).toEqual({ page: '1' })
  })

  it('omits keys not present in the URL', () => {
    const result = parseListSearchParams('/clients', ['page', 'q'])
    expect(result).toEqual({})
  })

  it('handles full URLs', () => {
    const result = parseListSearchParams('http://localhost/clients?q=foo', ['q'])
    expect(result).toEqual({ q: 'foo' })
  })

  it('returns empty object for invalid URL', () => {
    const result = parseListSearchParams(':::invalid:::', ['page'])
    expect(result).toEqual({})
  })

  it('returns empty object for empty keys list', () => {
    const result = parseListSearchParams('/clients?page=1', [])
    expect(result).toEqual({})
  })
})
