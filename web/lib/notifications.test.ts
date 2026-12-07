import { describe, expect, it } from 'vitest'
import { badgeLabel, relativeTime, unreadCount, type NotificationItem } from '@/lib/notifications'

function item(read: boolean): NotificationItem {
  return {
    id: Math.random().toString(36),
    eventType: 'work.completed',
    title: 'Aviso',
    body: '',
    url: '/work/1',
    priority: 'normal',
    read,
    createdAt: new Date().toISOString(),
  }
}

describe('unreadCount', () => {
  it('counts only unread items', () => {
    expect(unreadCount([item(false), item(true), item(false)])).toBe(2)
  })

  it('returns zero for empty list', () => {
    expect(unreadCount([])).toBe(0)
  })
})

describe('badgeLabel', () => {
  it('hides zero', () => {
    expect(badgeLabel(0)).toBe('')
    expect(badgeLabel(-3)).toBe('')
  })

  it('shows the number up to 9', () => {
    expect(badgeLabel(1)).toBe('1')
    expect(badgeLabel(9)).toBe('9')
  })

  it('caps at 9+', () => {
    expect(badgeLabel(10)).toBe('9+')
    expect(badgeLabel(250)).toBe('9+')
  })
})

describe('relativeTime', () => {
  const now = new Date('2026-06-17T12:00:00Z')

  it('shows "ahora" for very recent events', () => {
    expect(relativeTime('2026-06-17T11:59:30Z', now)).toBe('ahora')
  })

  it('shows minutes', () => {
    expect(relativeTime('2026-06-17T11:45:00Z', now)).toBe('hace 15 min')
  })

  it('shows hours', () => {
    expect(relativeTime('2026-06-17T09:00:00Z', now)).toBe('hace 3 h')
  })

  it('shows days', () => {
    expect(relativeTime('2026-06-15T12:00:00Z', now)).toBe('hace 2 d')
  })

  it('returns empty string for invalid dates', () => {
    expect(relativeTime('not-a-date', now)).toBe('')
  })
})
