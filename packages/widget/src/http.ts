import type {
  Comunas,
  Config,
  CreateOrderRequest,
  CreatedOrder,
  ErrorBody,
  Order,
  PaymentSession,
  Quote,
  QuoteRequest,
} from '@opencarrito/core'

export type ApiError =
  | { kind: 'api'; status: number; code: string; message: string; body: ErrorBody }
  | { kind: 'network' }
  | { kind: 'timeout' }

export type ApiResult<T> = { ok: true; status: number; data: T } | { ok: false; error: ApiError }

const TIMEOUT_MS = 20_000

function isErrorEnvelope(value: unknown): value is { error: ErrorBody } {
  if (!value || typeof value !== 'object') return false
  const error = (value as { error?: unknown }).error
  return !!error && typeof error === 'object' && typeof (error as ErrorBody).code === 'string'
}

async function request<T>(
  apiUrl: string,
  publicKey: string,
  path: string,
  init?: RequestInit,
): Promise<ApiResult<T>> {
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), TIMEOUT_MS)
  const headers: Record<string, string> = {
    'X-Opencarrito-Key': publicKey,
  }
  if (init?.body) headers['Content-Type'] = 'application/json'

  try {
    const response = await fetch(`${apiUrl.replace(/\/$/, '')}${path}`, {
      ...init,
      mode: 'cors',
      credentials: 'omit',
      headers: { ...headers, ...(init?.headers as Record<string, string> | undefined) },
      signal: controller.signal,
    })

    let parsed: unknown = null
    const text = await response.text()
    if (text) {
      try {
        parsed = JSON.parse(text)
      } catch {
        parsed = null
      }
    }

    if (!response.ok) {
      if (isErrorEnvelope(parsed)) {
        return {
          ok: false,
          error: {
            kind: 'api',
            status: response.status,
            code: parsed.error.code,
            message: parsed.error.message ?? '',
            body: parsed.error,
          },
        }
      }
      return {
        ok: false,
        error: {
          kind: 'api',
          status: response.status,
          code: 'unknown',
          message: '',
          body: { code: 'unknown' },
        },
      }
    }

    return { ok: true, status: response.status, data: parsed as T }
  } catch (error) {
    if (error instanceof DOMException && error.name === 'AbortError') {
      return { ok: false, error: { kind: 'timeout' } }
    }
    return { ok: false, error: { kind: 'network' } }
  } finally {
    clearTimeout(timer)
  }
}

export function createClient(apiUrl: string, publicKey: string) {
  return {
    getConfig(): Promise<ApiResult<Config>> {
      return request<Config>(apiUrl, publicKey, '/api/public/v1/config')
    },
    async getComunas(): Promise<ApiResult<Comunas>> {
      const result = await request<Comunas>(apiUrl, publicKey, '/api/public/v1/comunas')
      // Una respuesta que no es la lista (un proxy, una versión vieja) cuenta como fallo de carga.
      if (result.ok && !Array.isArray(result.data?.regions)) {
        return { ok: false, error: { kind: 'network' } }
      }
      return result
    },
    createQuote(body: QuoteRequest): Promise<ApiResult<Quote>> {
      return request<Quote>(apiUrl, publicKey, '/api/public/v1/quotes', {
        method: 'POST',
        body: JSON.stringify(body),
      })
    },
    createOrder(body: CreateOrderRequest): Promise<ApiResult<CreatedOrder>> {
      return request<CreatedOrder>(apiUrl, publicKey, '/api/public/v1/orders', {
        method: 'POST',
        body: JSON.stringify(body),
      })
    },
    getOrder(token: string): Promise<ApiResult<Order>> {
      return request<Order>(apiUrl, publicKey, `/api/public/v1/orders/${token}`)
    },
    createPayment(
      token: string,
      gateway: string,
      returnUrl: string,
    ): Promise<ApiResult<PaymentSession>> {
      return request<PaymentSession>(apiUrl, publicKey, `/api/public/v1/orders/${token}/payments`, {
        method: 'POST',
        body: JSON.stringify({ gateway, return_url: returnUrl }),
      })
    },
  }
}

export type PublicApiClient = ReturnType<typeof createClient>
