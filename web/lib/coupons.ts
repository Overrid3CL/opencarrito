import { formatCLP } from '@/lib/clp'
import { formatQuotationDateTime } from '@/lib/format-datetime'
import type { SemanticBadgeVariant } from '@/lib/semantic-styles'

/** Un cupón tal como lo entrega `GET /coupons` (internal/feature/coupon/dto.go). */
export type CouponDTO = {
  id: string
  code: string
  kind: 'percent' | 'fixed'
  value: number
  minSubtotal: number
  maxUses: number | null
  startsAt: string
  endsAt: string
  startsAtInput: string
  endsAtInput: string
  enabled: boolean
  status: string
  uses: number
  testUses: number
}

export const COUPON_STATUS_LABELS: Record<string, string> = {
  active: 'Activo',
  disabled: 'Deshabilitado',
  scheduled: 'Programado',
  expired: 'Vencido',
  exhausted: 'Agotado',
}

const COUPON_STATUS_TONES: Record<string, SemanticBadgeVariant> = {
  active: 'success',
  disabled: 'neutral',
  scheduled: 'info',
  expired: 'neutral',
  exhausted: 'warning',
}

export function couponStatusLabel(status: string): string {
  return COUPON_STATUS_LABELS[status] ?? status
}

export function couponStatusTone(status: string): SemanticBadgeVariant {
  return COUPON_STATUS_TONES[status] ?? 'neutral'
}

/** «10 %» para porcentaje, «$5.000» para monto fijo. */
export function couponDiscountLabel(kind: string, value: number): string {
  return kind === 'percent' ? `${value} %` : formatCLP(value)
}

/** «3 de 100» con tope, «3» sin tope. */
export function couponUsesLabel(uses: number, maxUses: number | null): string {
  return maxUses == null ? String(uses) : `${uses} de ${maxUses}`
}

/** «Sin compra mínima» o el monto. */
export function couponMinSubtotalLabel(minSubtotal: number): string {
  return minSubtotal > 0 ? formatCLP(minSubtotal) : 'Sin mínimo'
}

/** Fila de descuento del detalle de un pedido: «Descuento (VERANO10)». */
export function orderDiscountLabel(code: string): string {
  return code ? `Descuento (${code})` : 'Descuento'
}

/** Monto del descuento con signo menos tipográfico: «−$2.598». */
export function discountAmountLabel(amount: number): string {
  return `−${formatCLP(amount)}`
}

/** Vigencia para la lista, siempre en la hora de Chile: «Desde …», «Hasta …» o ambas. */
export function couponValidityLabel(startsAt: string, endsAt: string): string {
  if (!startsAt && !endsAt) return 'Sin límite'
  const from = startsAt ? `Desde ${formatQuotationDateTime(startsAt)}` : ''
  const to = endsAt ? `${startsAt ? 'hasta' : 'Hasta'} ${formatQuotationDateTime(endsAt)}` : ''
  return [from, to].filter(Boolean).join(' ')
}
