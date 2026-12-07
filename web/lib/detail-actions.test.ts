import { describe, expect, it } from 'vitest'
import { Circle } from 'lucide-react'
import { organizeDetailActions, type DetailAction } from '@/lib/detail-actions'

function action(id: string, extra?: Partial<DetailAction>): DetailAction {
  return { id, label: id, icon: Circle, ...extra }
}

describe('organizeDetailActions', () => {
  it('returns empty array for empty input', () => {
    expect(organizeDetailActions([])).toEqual([])
  })

  it('filters out hidden actions', () => {
    const result = organizeDetailActions([
      action('edit'),
      action('custom', { hidden: true }),
    ])
    expect(result).toHaveLength(1)
    expect(result[0].id).toBe('edit')
  })

  it('sorts standard actions in defined order', () => {
    const result = organizeDetailActions([
      action('delete'),
      action('pdf'),
      action('edit'),
    ])
    expect(result.map((a) => a.id)).toEqual(['edit', 'pdf', 'delete'])
  })

  it('places contextual actions after standard actions with separator', () => {
    const result = organizeDetailActions([
      action('edit'),
      action('send-invoice'),
    ])
    expect(result[0].id).toBe('edit')
    expect(result[0].separatorBefore).toBe(false)
    expect(result[1].id).toBe('send-invoice')
    expect(result[1].separatorBefore).toBe(true)
  })

  it('does not add separator when there are only contextual actions', () => {
    const result = organizeDetailActions([
      action('send-invoice'),
      action('approve'),
    ])
    expect(result[0].separatorBefore).toBeFalsy()
    expect(result[1].separatorBefore).toBeFalsy()
  })

  it('does not add separator when there are only standard actions', () => {
    const result = organizeDetailActions([action('edit'), action('delete')])
    expect(result.every((a) => !a.separatorBefore)).toBe(true)
  })

  it('first contextual gets separator, subsequent contextuals do not', () => {
    const result = organizeDetailActions([
      action('edit'),
      action('custom1'),
      action('custom2'),
    ])
    expect(result[1].separatorBefore).toBe(true)
    expect(result[2].separatorBefore).toBe(false)
  })

  it('keeps contextual order stable', () => {
    const result = organizeDetailActions([
      action('z-action'),
      action('a-action'),
    ])
    expect(result.map((a) => a.id)).toEqual(['z-action', 'a-action'])
  })
})
