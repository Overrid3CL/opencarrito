export const EVENT_NAMES = [
  'item.added',
  'item.updated',
  'item.removed',
  'cart.changed',
  'cart.opened',
  'cart.closed',
  'checkout.started',
  'order.created',
  'order.paid',
  'order.failed',
] as const

export type EventName = (typeof EVENT_NAMES)[number]

type Handler = (payload: unknown) => void

export type EventBus = {
  on(name: string, fn: Handler): () => void
  emit(name: EventName, payload: unknown): void
}

function isEventName(name: string): name is EventName {
  return (EVENT_NAMES as readonly string[]).includes(name)
}

export function createEventBus(): EventBus {
  const handlers = new Map<EventName, Set<Handler>>()
  for (const name of EVENT_NAMES) handlers.set(name, new Set())

  return {
    on(name, fn) {
      if (!isEventName(name)) {
        throw new Error(`Evento desconocido: ${name}. Eventos válidos: ${EVENT_NAMES.join(', ')}`)
      }
      const set = handlers.get(name)
      if (!set) {
        throw new Error(`Evento desconocido: ${name}. Eventos válidos: ${EVENT_NAMES.join(', ')}`)
      }
      set.add(fn)
      return () => {
        set.delete(fn)
      }
    },
    emit(name, payload) {
      const set = handlers.get(name)
      if (!set) return
      for (const fn of [...set]) {
        try {
          fn(payload)
        } catch (error) {
          console.error('[opencarrito] error en un manejador de eventos', error)
        }
      }
    },
  }
}
