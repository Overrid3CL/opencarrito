/**
 * Cliente de los enlaces públicos firmados (/public-links). Solo habla con el
 * backend propio; la autorización (permiso publiclink.manage, organización
 * activa) la decide siempre el servidor. La URL con el token en claro solo
 * existe en la respuesta de `createPublicLink`: el listado nunca la devuelve.
 */

export type PublicLinkDTO = {
  id: string
  resourceType: string
  resourceId: string
  createdAt: string
  expiresAt: string
  lastUsedAt: string | null
  useCount: number
  createdByName: string
}

export type DurationOption = { value: string; label: string }

export type PublicLinkList = {
  links: PublicLinkDTO[]
  durations: DurationOption[]
  defaultDuration: string
}

export type CreatedPublicLink = { link: PublicLinkDTO; url: string }

/** Error del backend con el código estable que devuelve. */
export class PublicLinkApiError extends Error {
  readonly code: string
  readonly status: number

  constructor(code: string, message: string, status: number) {
    super(message)
    this.name = 'PublicLinkApiError'
    this.code = code
    this.status = status
  }
}

const GENERIC_MESSAGE = 'No pudimos completar la acción. Intenta de nuevo.'

export function publicLinkErrorMessage(err: unknown): string {
  if (err instanceof PublicLinkApiError) return err.message || GENERIC_MESSAGE
  return GENERIC_MESSAGE
}

async function parseError(res: Response): Promise<PublicLinkApiError> {
  let body: { error?: unknown; message?: unknown } = {}
  try {
    body = (await res.json()) as typeof body
  } catch {
    // Respuesta que no es JSON (p. ej. la página de error de un proxy).
  }
  const code = typeof body.error === 'string' ? body.error : `http_${res.status}`
  const message = typeof body.message === 'string' && body.message ? body.message : GENERIC_MESSAGE
  return new PublicLinkApiError(code, message, res.status)
}

async function request(
  fetchImpl: typeof fetch,
  path: string,
  init: RequestInit & { csrfToken?: string },
): Promise<Response> {
  const { csrfToken, headers, ...rest } = init
  let res: Response
  try {
    res = await fetchImpl(path, {
      credentials: 'include',
      ...rest,
      headers: {
        Accept: 'application/json',
        ...(csrfToken ? { 'X-CSRF-Token': csrfToken, 'Content-Type': 'application/json' } : {}),
        ...(headers as Record<string, string> | undefined),
      },
    })
  } catch (err) {
    if (err instanceof DOMException && err.name === 'AbortError') throw err
    throw new PublicLinkApiError('network', 'No se pudo conectar con el servidor.', 0)
  }
  if (!res.ok) throw await parseError(res)
  return res
}

export async function listPublicLinks(
  resourceType: string,
  resourceId: string,
  opts: { signal?: AbortSignal } = {},
  fetchImpl: typeof fetch = fetch,
): Promise<PublicLinkList> {
  const qs = new URLSearchParams({ type: resourceType, id: resourceId })
  const res = await request(fetchImpl, `/public-links/?${qs.toString()}`, { signal: opts.signal })
  return (await res.json()) as PublicLinkList
}

export async function createPublicLink(
  params: { resourceType: string; resourceId: string; duration: string; csrfToken: string },
  fetchImpl: typeof fetch = fetch,
): Promise<CreatedPublicLink> {
  const { csrfToken, ...body } = params
  const res = await request(fetchImpl, '/public-links/', {
    method: 'POST',
    csrfToken,
    body: JSON.stringify(body),
  })
  return (await res.json()) as CreatedPublicLink
}

export async function revokePublicLink(
  id: string,
  csrfToken: string,
  fetchImpl: typeof fetch = fetch,
): Promise<void> {
  await request(fetchImpl, `/public-links/${encodeURIComponent(id)}/revoke`, {
    method: 'POST',
    csrfToken,
    body: '{}',
  })
}

const DAY_MS = 24 * 60 * 60 * 1000

/** "Vence en 5 horas", "Vence en 6 días"; "Vencido" si ya pasó. */
export function describeExpiry(expiresAt: string, now: Date = new Date()): string {
  const end = new Date(expiresAt).getTime()
  if (Number.isNaN(end)) return ''
  const left = end - now.getTime()
  if (left <= 0) return 'Vencido'
  const hours = Math.ceil(left / (60 * 60 * 1000))
  if (hours <= 24) return hours <= 1 ? 'Vence en menos de 1 hora' : `Vence en ${hours} horas`
  const days = Math.ceil(left / DAY_MS)
  return `Vence en ${days} días`
}

/** "Sin visitas" o "3 visitas" (la fecha de la última se muestra aparte). */
export function describeUsage(link: Pick<PublicLinkDTO, 'useCount'>): string {
  if (link.useCount <= 0) return 'Sin visitas'
  return link.useCount === 1 ? '1 visita' : `${link.useCount} visitas`
}

/** Dirección tal como la entrega el resumen público. */
export type PublicAddress = {
  street1: string
  street2: string
  city: string
  province: string
  postalCode: string
  country: string
}

/** Líneas legibles de una dirección; vacío si no hay nada que mostrar. */
export function addressLines(a: PublicAddress): string[] {
  const place = [a.city, a.province].filter(Boolean).join(', ')
  return [a.street1, a.street2, place, a.postalCode]
    .map((s) => s?.trim())
    .filter((s): s is string => Boolean(s))
}
