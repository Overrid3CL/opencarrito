export type SyncMode = 'auto' | 'required' | 'off'

export type OpencarritoOptions = {
  publicKey: string
  apiUrl: string
  sync?: SyncMode
  secretKeyEnv?: string
}

export type ValidatedOptions = {
  publicKey: string
  apiUrl: string
  sync: SyncMode
  secretKeyEnv: string
}

const PUBLIC_KEY_PATTERN = /^pk_(test|live)_[A-Za-z0-9]+$/

function isAbsoluteHttpUrl(value: string): boolean {
  try {
    const url = new URL(value)
    return url.protocol === 'http:' || url.protocol === 'https:'
  } catch {
    return false
  }
}

/** Valida las opciones de la integración. Lanza Error con prefijo [opencarrito]. */
export function validateOptions(options: OpencarritoOptions): ValidatedOptions {
  const publicKey = typeof options.publicKey === 'string' ? options.publicKey.trim() : ''
  if (!publicKey || !PUBLIC_KEY_PATTERN.test(publicKey)) {
    throw new Error(
      '[opencarrito] publicKey es obligatoria y debe ser una clave publicable (pk_test_… o pk_live_…).',
    )
  }

  const apiUrl = typeof options.apiUrl === 'string' ? options.apiUrl.trim().replace(/\/+$/, '') : ''
  if (!apiUrl || !isAbsoluteHttpUrl(apiUrl)) {
    throw new Error(
      '[opencarrito] apiUrl es obligatoria y debe ser una URL absoluta http o https.',
    )
  }

  const sync = options.sync ?? 'auto'
  if (sync !== 'auto' && sync !== 'required' && sync !== 'off') {
    throw new Error('[opencarrito] sync debe ser "auto", "required" u "off".')
  }

  const secretKeyEnv =
    typeof options.secretKeyEnv === 'string' && options.secretKeyEnv.trim() !== ''
      ? options.secretKeyEnv.trim()
      : 'OPENCARRITO_SECRET_KEY'

  return { publicKey, apiUrl, sync, secretKeyEnv }
}
