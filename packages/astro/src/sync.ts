import type { CatalogProduct } from './merge'

export type SyncResult = {
  created: number
  updated: number
  unchanged: number
  archived: number
  total: number
}

export type SyncLogger = {
  info: (message: string) => void
  warn: (message: string) => void
  error: (message: string) => void
}

type SyncMode = 'auto' | 'required' | 'off'

export type SyncOptions = {
  apiUrl: string
  sync: SyncMode
  secretKeyEnv: string
  env?: NodeJS.ProcessEnv
  fetchImpl?: typeof fetch
  logger: SyncLogger
}

type ParsedAPIError = {
  code?: string
  fields?: Record<string, string>
}

function readAPIError(body: string): ParsedAPIError {
  try {
    const parsed = JSON.parse(body) as {
      error?: { code?: string; fields?: Record<string, string> }
    }
    return {
      code: parsed.error?.code,
      fields: parsed.error?.fields,
    }
  } catch {
    return {}
  }
}

function formatRejection(status: number, body: string): string {
  const { code, fields } = readAPIError(body)
  const lines = [
    `[opencarrito] el servidor rechazó el catálogo (HTTP ${status}, error.code=${code ?? 'unknown'}).`,
  ]
  if (fields) {
    for (const [field, message] of Object.entries(fields)) {
      lines.push(`  ${field}: ${message}`)
    }
  }
  return lines.join('\n')
}


/** Envía el catálogo según el modo de sincronización. */
export async function syncCatalog(
  products: CatalogProduct[],
  options: SyncOptions,
): Promise<void> {
  if (options.sync === 'off') return

  const env = options.env ?? process.env
  const key = env[options.secretKeyEnv]
  if (!key) {
    if (options.sync === 'required') {
      throw new Error(
        `[opencarrito] sync es "required" pero falta la variable ${options.secretKeyEnv}.`,
      )
    }
    options.logger.warn(
      `[opencarrito] ${options.secretKeyEnv} no está definida: el catálogo no se sincronizó.`,
    )
    return
  }

  const fetchImpl = options.fetchImpl ?? fetch
  const url = `${options.apiUrl}/api/v1/catalog`
  const body = JSON.stringify({ products })

  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), 30_000)
  let response: Response
  try {
    response = await fetchImpl(url, {
      method: 'PUT',
      headers: {
        Authorization: `Bearer ${key}`,
        'Content-Type': 'application/json',
      },
      body,
      signal: controller.signal,
    })
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err)
    throw new Error(`[opencarrito] no se pudo sincronizar el catálogo: ${message}`)
  } finally {
    clearTimeout(timer)
  }

  const text = await response.text()
  if (response.status !== 200) {
    throw new Error(formatRejection(response.status, text))
  }


  let result: SyncResult
  try {
    const parsed = JSON.parse(text) as { data?: SyncResult }
    if (!parsed.data) throw new Error('sin data')
    result = parsed.data
  } catch {
    throw new Error('[opencarrito] respuesta de sincronización inválida.')
  }

  options.logger.info(
    `[opencarrito] catálogo sincronizado: ${result.created} creados, ${result.updated} actualizados, ${result.archived} archivados (${result.total} en total).`,
  )
}
