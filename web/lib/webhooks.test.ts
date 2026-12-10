import { describe, expect, it } from 'vitest'
import { webhookDeliveryStatusLabel, webhookModeLabel } from '@/lib/webhooks'

describe('webhookDeliveryStatusLabel', () => {
  it('Una entregada y una fallida: etiquetas de estado', () => {
    expect(webhookDeliveryStatusLabel('sent')).toBe('Entregado')
    expect(webhookDeliveryStatusLabel('failed')).toBe('Falló')
    expect(webhookDeliveryStatusLabel('dead')).toBe('Falló')
    expect(webhookDeliveryStatusLabel('pending', 0)).toBe('Pendiente')
    expect(webhookDeliveryStatusLabel('pending', 2)).toBe('Reintentando')
    expect(webhookDeliveryStatusLabel('sending')).toBe('Reintentando')
  })
})

describe('webhookModeLabel', () => {
  it('nombres de modo', () => {
    expect(webhookModeLabel(false)).toBe('Prueba')
    expect(webhookModeLabel(true)).toBe('Real')
  })
})
