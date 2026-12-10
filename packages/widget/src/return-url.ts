import { isOrderToken } from '@opencarrito/core'

/** Quita `opencarrito_order` de la URL actual y devuelve el valor crudo si existía. */
export function takeOrderTokenFromUrl(
  href: string = window.location.href,
  replaceState: (url: string) => void = (url) => {
    window.history.replaceState(window.history.state, '', url)
  },
): string | null {
  const url = new URL(href)
  const token = url.searchParams.get('opencarrito_order')
  if (token === null) return null
  url.searchParams.delete('opencarrito_order')
  replaceState(`${url.pathname}${url.search}${url.hash}`)
  return token
}

export function buildReturnUrl(href: string = window.location.href): string {
  const url = new URL(href)
  url.searchParams.delete('opencarrito_order')
  url.hash = ''
  return url.toString()
}

export function resolveResultToken(raw: string | null): string | null {
  if (raw === null) return null
  return isOrderToken(raw) ? raw : null
}
