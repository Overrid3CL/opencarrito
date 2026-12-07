import { z } from 'zod'

export const DEFAULT_CURRENCY = 'USD'

export function decimalPlaces(currency?: string): number {
  const code = (currency || DEFAULT_CURRENCY).toUpperCase()
  if (code === 'CLP' || code === 'JPY') return 0
  return 2
}

export function roundMoney(amount: number, currency?: string): number {
  const dp = decimalPlaces(currency)
  if (dp === 0) return Math.round(amount)
  const p = 10 ** dp
  return Math.round(amount * p) / p
}

export function formatMoney(amount: number, currency?: string): string {
  const code = currency || DEFAULT_CURRENCY
  const dp = decimalPlaces(code)
  return new Intl.NumberFormat('es-CL', {
    style: 'currency',
    currency: code,
    minimumFractionDigits: dp,
    maximumFractionDigits: dp,
  }).format(amount)
}

export function moneyInputStep(currency?: string): string {
  const dp = decimalPlaces(currency)
  if (dp === 0) return '1'
  return '0.01'
}

export function isWholeMoney(amount: number, currency?: string): boolean {
  const dp = decimalPlaces(currency)
  if (dp === 0) return Math.abs(amount - Math.round(amount)) < 1e-9
  const p = 10 ** dp
  return Math.abs(amount * p - Math.round(amount * p)) < 1e-9
}

export function integerMoneySchema(currency?: string) {
  return z.coerce
    .number()
    .refine((v) => isWholeMoney(v, currency), 'El monto debe ser un número entero')
}
