/**
 * Cliente del asistente de IA (POST /assistant/generate). Solo habla con el
 * backend propio; la autorización (permiso assistant.use, organización activa,
 * tope mensual, rate limit) la decide siempre el servidor.
 */

/** Casos de uso del backend (`assistant.UseCase`). */
export type AssistantUseCase = 'client_summary'

export type AssistantDraft = {
  text: string
  /** Aviso que acompaña al texto generado; el backend lo define por caso de uso. */
  disclaimer?: string
}

export type GenerateDraftParams = {
  useCase: AssistantUseCase
  referenceId: string
  csrfToken: string
  signal?: AbortSignal
}

/** Error del asistente con el código estable que devuelve el backend. */
export class AssistantApiError extends Error {
  readonly code: string
  readonly status: number

  constructor(code: string, message: string, status: number) {
    super(message)
    this.name = 'AssistantApiError'
    this.code = code
    this.status = status
  }
}

const GENERIC_MESSAGE = 'No se pudo generar el borrador. Intenta de nuevo.'

/** Mensaje mostrable para cualquier error del asistente (o uno inesperado). */
export function assistantErrorMessage(err: unknown): string {
  if (err instanceof AssistantApiError) return err.message || GENERIC_MESSAGE
  return GENERIC_MESSAGE
}

/** ¿Tiene sentido ofrecer "reintentar"? No si el tope mensual está agotado o falta permiso. */
export function isRetryableAssistantError(err: unknown): boolean {
  if (!(err instanceof AssistantApiError)) return true
  return !['monthly_cap_reached', 'forbidden', 'assistant_disabled', 'unauthorized'].includes(
    err.code,
  )
}

type ErrorBody = { error?: unknown; message?: unknown }

async function parseError(res: Response): Promise<AssistantApiError> {
  let body: ErrorBody = {}
  try {
    body = (await res.json()) as ErrorBody
  } catch {
    // Respuesta no JSON (p. ej. página de error de un proxy): se usa el status.
  }
  const code = typeof body.error === 'string' ? body.error : `http_${res.status}`
  const message = typeof body.message === 'string' && body.message ? body.message : GENERIC_MESSAGE
  return new AssistantApiError(code, message, res.status)
}

/**
 * Pide un borrador al backend. `fetchImpl` permite inyectar un doble en tests.
 * El token CSRF viaja en `X-CSRF-Token` (el de la página, ver `web/app.tsx`).
 */
export async function generateDraft(
  { useCase, referenceId, csrfToken, signal }: GenerateDraftParams,
  fetchImpl: typeof fetch = fetch,
): Promise<AssistantDraft> {
  let res: Response
  try {
    res = await fetchImpl('/assistant/generate', {
      method: 'POST',
      credentials: 'include',
      signal,
      headers: {
        'Content-Type': 'application/json',
        Accept: 'application/json',
        'X-CSRF-Token': csrfToken,
      },
      body: JSON.stringify({ useCase, referenceId }),
    })
  } catch (err) {
    if (err instanceof DOMException && err.name === 'AbortError') throw err
    throw new AssistantApiError('network', 'No se pudo conectar con el servidor.', 0)
  }
  if (!res.ok) throw await parseError(res)

  const data = (await res.json()) as { text?: unknown; disclaimer?: unknown }
  if (typeof data.text !== 'string' || data.text.trim() === '') {
    throw new AssistantApiError('empty', 'El asistente no devolvió texto.', res.status)
  }
  return {
    text: data.text,
    disclaimer: typeof data.disclaimer === 'string' && data.disclaimer ? data.disclaimer : undefined,
  }
}
