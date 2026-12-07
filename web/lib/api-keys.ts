import type { ApiKeyScope, ApiKeyStatus } from '@/types'

export const API_KEY_SCOPES: { value: ApiKeyScope; label: string; description: string }[] = [
  { value: 'read', label: 'Solo lectura', description: 'Puede consultar datos (GET).' },
  {
    value: 'read_write',
    label: 'Lectura y escritura',
    description: 'Puede consultar, crear, modificar y archivar datos.',
  },
]

export function apiKeyScopeLabel(scope: string): string {
  return API_KEY_SCOPES.find((s) => s.value === scope)?.label ?? scope
}

type BadgeVariant = 'default' | 'secondary' | 'destructive' | 'outline'

const STATUS: Record<ApiKeyStatus, { label: string; variant: BadgeVariant }> = {
  active: { label: 'Activa', variant: 'default' },
  expired: { label: 'Expirada', variant: 'secondary' },
  revoked: { label: 'Revocada', variant: 'destructive' },
}

export function apiKeyStatus(status: string): { label: string; variant: BadgeVariant } {
  return STATUS[status as ApiKeyStatus] ?? { label: status, variant: 'outline' }
}

/** Una key solo se puede revocar mientras no esté revocada. */
export function canRevokeApiKey(status: string): boolean {
  return status !== 'revoked'
}

/**
 * Convierte el día elegido en el formulario (`YYYY-MM-DD`) en el instante RFC 3339
 * que espera el servidor: el último segundo de ese día en la zona horaria del
 * navegador. Devuelve '' si no hay fecha o es inválida (= sin expiración).
 */
export function expirationToISO(day: string): string {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(day.trim())
  if (!m) {
    return ''
  }
  const [y, mo, d] = [Number(m[1]), Number(m[2]), Number(m[3])]
  const date = new Date(y, mo - 1, d, 23, 59, 59)
  // new Date normaliza fechas imposibles (31 de febrero): rechazarlas.
  if (date.getFullYear() !== y || date.getMonth() !== mo - 1 || date.getDate() !== d) {
    return ''
  }
  return date.toISOString()
}

/** `YYYY-MM-DD` de hoy en la zona del navegador (mínimo del selector de fecha). */
export function todayISODate(now: Date = new Date()): string {
  const p = (n: number) => String(n).padStart(2, '0')
  return `${now.getFullYear()}-${p(now.getMonth() + 1)}-${p(now.getDate())}`
}

/** Ejemplo curl listo para copiar con la clave recién creada. */
export function curlExample(key: string, origin: string): string {
  return `curl -H "Authorization: Bearer ${key}" ${origin.replace(/\/$/, '')}/api/v1/me`
}
