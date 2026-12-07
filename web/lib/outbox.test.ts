import { describe, expect, it } from 'vitest'
import {
  buildOutboxListParams,
  outboxCanRetry,
  outboxChannelLabel,
  outboxStatusLabel,
  outboxStatusVariant,
} from '@/lib/outbox'

describe('outbox status helpers', () => {
  it('traduce estados conocidos y deja pasar los desconocidos', () => {
    expect(outboxStatusLabel('dead')).toBe('Agotado')
    expect(outboxStatusLabel('weird')).toBe('weird')
  })
  it('mapea a variantes semánticas', () => {
    expect(outboxStatusVariant('sent')).toBe('success')
    expect(outboxStatusVariant('pending')).toBe('info')
    expect(outboxStatusVariant('failed')).toBe('warning')
    expect(outboxStatusVariant('dead')).toBe('danger')
    expect(outboxStatusVariant('')).toBe('neutral')
  })
  it('solo failed y dead se reintentan', () => {
    expect(outboxCanRetry('failed')).toBe(true)
    expect(outboxCanRetry('dead')).toBe(true)
    expect(outboxCanRetry('sent')).toBe(false)
    expect(outboxCanRetry('pending')).toBe(false)
  })
  it('etiqueta canales', () => {
    expect(outboxChannelLabel('email')).toBe('Correo')
    expect(outboxChannelLabel('whatsapp')).toBe('whatsapp')
  })
})

describe('buildOutboxListParams', () => {
  it('omite el estado vacío', () => {
    expect(buildOutboxListParams({}).status).toBeUndefined()
  })
  it('incluye estado y orden', () => {
    const p = buildOutboxListParams({ status: 'dead', page: 2, pageSize: 25, sort: { by: 'attempts', dir: 'asc' } })
    expect(p.status).toBe('dead')
    expect(p.page).toBe(2)
    expect(p.sort).toBe('attempts')
    expect(p.dir).toBe('asc')
  })
})
