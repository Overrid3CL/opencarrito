import { describe, expect, it } from 'vitest'
import { appendPageParams, DEFAULT_LIST_PAGE_SIZE } from '@/lib/list-pagination'

describe('appendPageParams', () => {
  it('does not add page when page is 1', () => {
    const params: Record<string, string | number> = {}
    appendPageParams(params, 1, DEFAULT_LIST_PAGE_SIZE)
    expect(params).not.toHaveProperty('page')
  })

  it('does not add page_size when it equals the default', () => {
    const params: Record<string, string | number> = {}
    appendPageParams(params, 1, DEFAULT_LIST_PAGE_SIZE)
    expect(params).not.toHaveProperty('page_size')
  })

  it('adds page when page > 1', () => {
    const params: Record<string, string | number> = {}
    appendPageParams(params, 3, DEFAULT_LIST_PAGE_SIZE)
    expect(params.page).toBe(3)
  })

  it('adds page_size when different from default', () => {
    const params: Record<string, string | number> = {}
    appendPageParams(params, 1, 25)
    expect(params.page_size).toBe(25)
  })

  it('adds both when page > 1 and non-default size', () => {
    const params: Record<string, string | number> = {}
    appendPageParams(params, 2, 50)
    expect(params.page).toBe(2)
    expect(params.page_size).toBe(50)
  })

  it('does not overwrite existing params', () => {
    const params: Record<string, string | number> = { q: 'search' }
    appendPageParams(params, 2, 25)
    expect(params.q).toBe('search')
  })
})
