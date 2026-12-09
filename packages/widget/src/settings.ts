const PUBLIC_KEY_PATTERN = /^pk_(test|live)_[A-Za-z0-9]{24}$/

const INVALID_KEY =
  '[opencarrito] La clave publicable falta o no tiene la forma pk_test_ o pk_live_ seguida de 24 caracteres.'

export type WidgetSettings = {
  publicKey: string
  apiUrl: string
  testMode: boolean
}

export type SettingsInput = {
  configured: { publicKey?: unknown; apiUrl?: unknown } | null | undefined
  scriptSrc: string | null
  pageOrigin: string
}

export type SettingsResult = { ok: true; settings: WidgetSettings } | { ok: false; error: string }

declare global {
  interface Window {
    OpencarritoSettings?: {
      publicKey?: unknown
      apiUrl?: unknown
    }
  }
}

function originFromScript(scriptSrc: string | null, pageOrigin: string): string {
  if (!scriptSrc) return pageOrigin
  try {
    return new URL(scriptSrc).origin
  } catch {
    return pageOrigin
  }
}

export function readSettings(input: SettingsInput): SettingsResult {
  const configured = input.configured ?? undefined
  const publicKey = configured && typeof configured.publicKey === 'string' ? configured.publicKey : ''
  if (!PUBLIC_KEY_PATTERN.test(publicKey)) {
    return { ok: false, error: INVALID_KEY }
  }

  let apiUrl = originFromScript(input.scriptSrc, input.pageOrigin)
  if (configured && typeof configured.apiUrl === 'string' && configured.apiUrl.trim() !== '') {
    apiUrl = configured.apiUrl.trim()
  }

  return {
    ok: true,
    settings: {
      publicKey,
      apiUrl,
      testMode: publicKey.startsWith('pk_test_'),
    },
  }
}
