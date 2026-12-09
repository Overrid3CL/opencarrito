import { describe, expect, it, vi } from 'vitest'
import { EVENT_NAMES, createEventBus } from './events'

describe('createEventBus', () => {
  it('Cancelar el registro', () => {
    const bus = createEventBus()
    const handler = vi.fn()
    const cancel = bus.on('item.added', handler)
    cancel()
    bus.emit('item.added', { item: { id: 'polera-negra' }, quantity: 1 })
    expect(handler).not.toHaveBeenCalled()
  })

  it('Una función del sitio falla', () => {
    const bus = createEventBus()
    const error = vi.spyOn(console, 'error').mockImplementation(() => {})
    const second = vi.fn()
    bus.on('item.added', () => {
      throw new Error('falló el sitio')
    })
    bus.on('item.added', second)

    bus.emit('item.added', { item: { id: 'polera-negra' }, quantity: 1 })

    expect(second).toHaveBeenCalledTimes(1)
    expect(error).toHaveBeenCalledWith(
      '[opencarrito] error en un manejador de eventos',
      expect.any(Error),
    )
    error.mockRestore()
  })

  it('Nombre de evento desconocido', () => {
    const bus = createEventBus()
    let caught: unknown
    try {
      bus.on('no.existe', () => {})
    } catch (error) {
      caught = error
    }
    expect(caught).toBeInstanceOf(Error)
    const message = caught instanceof Error ? caught.message : ''
    expect(message).toContain('no.existe')
    for (const name of EVENT_NAMES) expect(message).toContain(name)
  })
})
