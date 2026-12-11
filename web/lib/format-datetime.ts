// Todo dato de la tienda se muestra en la hora de Chile, esté donde esté el
// navegador: nada aquí usa getDate()/getHours() ni toLocale*String sin timeZone.
const TENANT_TIME_ZONE = 'America/Santiago'

const tenantFormat = new Intl.DateTimeFormat('es-CL', {
  timeZone: TENANT_TIME_ZONE,
  year: 'numeric',
  month: '2-digit',
  day: '2-digit',
  hour: '2-digit',
  minute: '2-digit',
  hourCycle: 'h23',
})

/** Día (dd-mm-aaaa) y hora (hh:mm) de un instante en la zona del tenant. */
function tenantParts(date: Date): { day: string; time: string } {
  const parts = tenantFormat.formatToParts(date)
  const get = (t: Intl.DateTimeFormatPartTypes) => parts.find((p) => p.type === t)?.value ?? ''
  return {
    day: `${get('day')}-${get('month')}-${get('year')}`,
    time: `${get('hour')}:${get('minute')}`,
  }
}

/**
 * Día calendario de un valor ISO sin hora (`aaaa-mm-dd`), o null si trae hora.
 * Se formatea directo, sin construir Date, para que ninguna zona desplace el día.
 */
function calendarDay(value: string): string | null {
  const dateOnly = /^(\d{4})-(\d{2})-(\d{2})/.exec(value)
  const time = /[T ]\d{2}:\d{2}/.test(value)
  return dateOnly && !time ? `${dateOnly[3]}-${dateOnly[2]}-${dateOnly[1]}` : null
}

/** Fecha corta: dd-mm-aaaa (en la zona del tenant). */
export function formatQuotationDate(value: string): string {
  if (!value) {
    return '—'
  }
  const day = calendarDay(value)
  if (day) {
    return day
  }
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return value
  }
  return tenantParts(date).day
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
  return tenantParts(date).time
}

/**
 * Fecha con hora: dd-mm-aaaa hh:mm (en la zona del tenant, no la del navegador).
 * Es la única función para mostrar un instante con hora en el panel.
 *
 * `value` debe traer desplazamiento (RFC 3339, como lo envía el servidor): sin
 * él, JavaScript lo interpreta en la zona del navegador. Un valor sin hora
 * (`aaaa-mm-dd`) se muestra solo como día.
 */
export function formatQuotationDateTime(value: string): string {
  if (!value) {
    return '—'
  }
  const day = calendarDay(value)
  if (day) {
    return day
  }
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return value
  }
  const parts = tenantParts(date)
  return `${parts.day} ${parts.time}`
}
