import { formatQuotationDate } from '@/lib/format-datetime'

export type NotificationItem = {
  id: string
  eventType: string
  title: string
  body: string
  url: string
  priority: string
  read: boolean
  createdAt: string
}

export type NotificationFeed = {
  items: NotificationItem[]
  unreadCount: number
}

/** Number of unread notifications in a list (client-side cross-check). */
export function unreadCount(items: NotificationItem[]): number {
  return items.reduce((n, item) => (item.read ? n : n + 1), 0)
}

/** Badge text: numeric up to 9, then "9+". Empty string when zero. */
export function badgeLabel(count: number): string {
  if (count <= 0) return ''
  if (count > 9) return '9+'
  return String(count)
}

/**
 * Spanish relative time, e.g. "hace 5 min", "hace 2 h", "hace 3 d".
 * Falls back to "ahora" for very recent events and a date (día de Chile) for old ones.
 */
export function relativeTime(iso: string, now: Date = new Date()): string {
  const then = new Date(iso)
  const ms = now.getTime() - then.getTime()
  if (Number.isNaN(ms)) return ''
  const sec = Math.floor(ms / 1000)
  if (sec < 60) return 'ahora'
  const min = Math.floor(sec / 60)
  if (min < 60) return `hace ${min} min`
  const hours = Math.floor(min / 60)
  if (hours < 24) return `hace ${hours} h`
  const days = Math.floor(hours / 24)
  if (days < 7) return `hace ${days} d`
  return formatQuotationDate(iso)
}
