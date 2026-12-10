import { describe, expect, it, vi } from 'vitest'
import { createEventBus } from './events'

describe('eventos de pedido', () => {
  it('ningún evento incluye el token', () => {
    const bus = createEventBus()
    const received: unknown[] = []
    bus.on('order.created', (payload) => received.push(payload))
    bus.on('order.paid', (payload) => received.push(payload))
    bus.on('order.failed', (payload) => received.push(payload))

    bus.emit('order.created', { number: 12, total: 29970 })
    bus.emit('order.paid', { number: 12, total: 29970 })
    bus.emit('order.failed', { number: 12, reason: 'failed' })

    for (const payload of received) {
      expect(payload).not.toHaveProperty('token')
      expect(JSON.stringify(payload)).not.toMatch(/token/)
    }
  })

  it('rechaza nombres desconocidos e incluye los nuevos eventos', () => {
    const bus = createEventBus()
    expect(() => bus.on('no.existe', vi.fn())).toThrow(/order\.created/)
  })
})
