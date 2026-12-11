function pad(n: number) {
  return String(n).padStart(2, '0')
}

const TENANT_TIME_ZONE = 'America/Santiago'

/** Fecha corta: dd-mm-aaaa */
export function formatQuotationDate(value: string): string {
  if (!value) {
    return '—'
  }
  // ISO date-only (sin hora): formatear directo sin construir Date para evitar
  // que la zona horaria del navegador desplace el día.
  const dateOnly = /^(\d{4})-(\d{2})-(\d{2})/.exec(value)
  const time = /[T ]\d{2}:\d{2}/.test(value)
  if (dateOnly && !time) {
    return `${dateOnly[3]}-${dateOnly[2]}-${dateOnly[1]}`
  }
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return value
  }
  // Datetime con hora: interpretar el instante en la zona del tenant para que
  // el día mostrado coincida con el de Chile, no con la zona del navegador.
  const parts = new Intl.DateTimeFormat('es-CL', {
    timeZone: TENANT_TIME_ZONE,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).formatToParts(date)
  const get = (t: string) => parts.find((p) => p.type === t)?.value ?? ''
  return `${get('day')}-${get('month')}-${get('year')}`
}

/** Solo hora: hh:mm (en la zona del tenant). Devuelve '—' si es inválido. */
export function formatQuotationTime(value: string): string {
  if (!value) {
    return '—'
  }
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return '—'
  }
  return new Intl.DateTimeFormat('es-CL', {
    timeZone: TENANT_TIME_ZONE,
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  }).format(date)
}

/** Fecha con hora: dd-mm-aaaa hh:mm */
export function formatQuotationDateTime(value: string): string {
  if (!value) {
    return '—'
  }
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return value
  }
  return `${pad(date.getDate())}-${pad(date.getMonth() + 1)}-${date.getFullYear()} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

/** Fecha con hora en la zona del tenant (no la del navegador): dd-mm-aaaa hh:mm. */
export function formatTenantDateTime(value: string): string {
  if (!value || Number.isNaN(new Date(value).getTime())) {
    return value || '—'
  }
  return `${formatQuotationDate(value)} ${formatQuotationTime(value)}`
}
