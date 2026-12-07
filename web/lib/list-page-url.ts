/** Lee query params de la URL Inertia (`page.url`). */
export function parseListSearchParams(url: string, keys: readonly string[]): Record<string, string> {
  try {
    const params = new URL(url, 'http://localhost').searchParams
    const out: Record<string, string> = {}
    for (const key of keys) {
      const value = params.get(key)
      if (value) out[key] = value
    }
    return out
  } catch {
    return {}
  }
}
