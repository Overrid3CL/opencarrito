import { describe, expect, it } from 'vitest'
import {
  couponDiscountLabel,
  couponMinSubtotalLabel,
  couponValidityLabel,
  couponStatusLabel,
  couponStatusTone,
  couponUsesLabel,
  discountAmountLabel,
  orderDiscountLabel,
} from './coupons'

describe('cupones', () => {
  it('describe el descuento según el tipo', () => {
    expect(couponDiscountLabel('percent', 10)).toBe('10 %')
    expect(couponDiscountLabel('fixed', 5000)).toBe('$5.000')
  })

  it('muestra los usos con y sin tope', () => {
    expect(couponUsesLabel(3, 100)).toBe('3 de 100')
    expect(couponUsesLabel(3, null)).toBe('3')
  })

  it('traduce los estados', () => {
    expect(couponStatusLabel('active')).toBe('Activo')
    expect(couponStatusLabel('disabled')).toBe('Deshabilitado')
    expect(couponStatusLabel('scheduled')).toBe('Programado')
    expect(couponStatusLabel('expired')).toBe('Vencido')
    expect(couponStatusLabel('exhausted')).toBe('Agotado')
    expect(couponStatusLabel('otro')).toBe('otro')
    expect(couponStatusTone('active')).toBe('success')
    expect(couponStatusTone('otro')).toBe('neutral')
  })

  it('describe la compra mínima', () => {
    expect(couponMinSubtotalLabel(0)).toBe('Sin mínimo')
    expect(couponMinSubtotalLabel(30000)).toBe('$30.000')
  })

  it('arma la fila de descuento del pedido', () => {
    expect(orderDiscountLabel('VERANO10')).toBe('Descuento (VERANO10)')
    expect(discountAmountLabel(2598)).toBe('−$2.598')
  })

  it('muestra la vigencia en la hora de Chile, sin depender de la zona del proceso', () => {
    // 2026-12-01T00:00 en Chile (verano, UTC-3) es 03:00 UTC.
    expect(couponValidityLabel('', '2026-12-01T03:00:00Z')).toBe('Hasta 01-12-2026 00:00')
    expect(couponValidityLabel('2026-01-01T03:00:00Z', '')).toBe('Desde 01-01-2026 00:00')
    expect(couponValidityLabel('2026-01-01T03:00:00Z', '2026-12-01T03:00:00Z')).toBe(
      'Desde 01-01-2026 00:00 hasta 01-12-2026 00:00',
    )
    expect(couponValidityLabel('', '')).toBe('Sin límite')
  })

  it('el resultado es el mismo con el proceso en UTC, Santiago o Tokio', () => {
    const original = process.env.TZ
    try {
      for (const zone of ['UTC', 'America/Santiago', 'Asia/Tokyo']) {
        process.env.TZ = zone
        expect(couponValidityLabel('', '2026-12-01T03:00:00Z')).toBe('Hasta 01-12-2026 00:00')
      }
    } finally {
      if (original === undefined) delete process.env.TZ
      else process.env.TZ = original
    }
  })
})
