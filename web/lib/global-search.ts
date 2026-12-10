/**
 * Búsqueda global de la cabecera (Ctrl/Cmd+K): contrato con `GET /search`
 * (`internal/feature/search`) y accesos rápidos a pantallas.
 *
 * Los resultados remotos los arma el servidor, ya con título, subtítulo y
 * destino, agrupados por la fuente que cada feature registra. Acá viven solo el
 * contrato y el filtrado de los accesos rápidos, que sí es local porque el menú
 * no vive en la base.
 */

import { PERM, hasPerm } from '@/lib/permissions'
import type { SemanticBadgeVariant } from '@/lib/semantic-styles'
import type { NavProps } from '@/types'

export type SearchHit = {
  id: string
  title: string
  subtitle?: string
  badge?: string
  /** Nombre de `semanticBadge`; el servidor usa ese mismo vocabulario. */
  badgeTone?: SemanticBadgeVariant
  /** Ruta interna a la que se navega al elegir la fila. */
  href: string
}

export type SearchGroup = {
  /** Clave de la fuente en el servidor ("orders"). */
  key: string
  /** Encabezado del grupo ("Pedidos"). */
  label: string
  hits: SearchHit[]
}

export type SearchResults = {
  query: string
  groups: SearchGroup[]
  /** Fuentes que fallaron o agotaron el tiempo: la búsqueda es parcial. */
  failed: string[]
}

export const EMPTY_RESULTS: SearchResults = { query: '', groups: [], failed: [] }

/** Mismo piso que `search.MinQueryLen` en el servidor. */
export const GLOBAL_SEARCH_MIN_LEN = 2

/** Tope de caracteres que se envían (`search.MaxQueryLen` en el servidor). */
export const GLOBAL_SEARCH_MAX_LEN = 100

/** Espera tras la última tecla antes de consultar. */
export const GLOBAL_SEARCH_DEBOUNCE_MS = 250

export function hasHits(results: SearchResults): boolean {
  return results.groups.some((group) => group.hits.length > 0)
}

/** true si el texto tecleado alcanza el mínimo para consultar al servidor. */
export function isSearchable(term: string): boolean {
  return term.trim().length >= GLOBAL_SEARCH_MIN_LEN
}

/** Texto que se envía: recortado y topado, igual que lo hará el servidor. */
export function toQuery(term: string): string {
  return Array.from(term.trim()).slice(0, GLOBAL_SEARCH_MAX_LEN).join('').trim()
}

/** Solo rutas internas: un `href` con protocolo o `//` jamás se navega. */
export function isInternalHref(href: unknown): href is string {
  return typeof href === 'string' && href.startsWith('/') && !href.startsWith('//')
}

function str(value: unknown): string | undefined {
  return typeof value === 'string' && value !== '' ? value : undefined
}

function parseHit(raw: unknown): SearchHit | null {
  if (!raw || typeof raw !== 'object') return null
  const hit = raw as Record<string, unknown>
  const id = str(hit.id)
  const title = str(hit.title)
  if (!id || !title || !isInternalHref(hit.href)) return null
  return {
    id,
    title,
    subtitle: str(hit.subtitle),
    badge: str(hit.badge),
    badgeTone: str(hit.badgeTone) as SemanticBadgeVariant | undefined,
    href: hit.href,
  }
}

/** Respuesta del servidor, tolerante a un payload incompleto o malformado. */
export function parseResults(raw: unknown): SearchResults {
  const data = (raw && typeof raw === 'object' ? raw : {}) as Record<string, unknown>
  const groups: SearchGroup[] = []
  if (Array.isArray(data.groups)) {
    for (const g of data.groups) {
      if (!g || typeof g !== 'object') continue
      const group = g as Record<string, unknown>
      const key = str(group.key)
      const label = str(group.label)
      if (!key || !label || !Array.isArray(group.hits)) continue
      const hits = group.hits.map(parseHit).filter((h): h is SearchHit => h !== null)
      if (hits.length > 0) groups.push({ key, label, hits })
    }
  }
  return {
    query: str(data.query) ?? '',
    groups,
    failed: Array.isArray(data.failed)
      ? data.failed.filter((k): k is string => typeof k === 'string')
      : [],
  }
}

/**
 * Normaliza para comparar: sin acentos y en minúsculas, porque nadie escribe
 * «Configuración» con tilde en un buscador.
 */
export function normalizeTerm(value: string): string {
  return value
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .toLocaleLowerCase('es')
    .trim()
}

/**
 * Filtra una lista de destinos por el término tecleado. Se hace a mano —y no
 * con el filtro de cmdk— porque el diálogo corre con `shouldFilter={false}`
 * para no descartar los resultados que llegan del servidor.
 */
export function filterByTerm<T>(items: T[], term: string, label: (item: T) => string): T[] {
  const needle = normalizeTerm(term)
  if (!needle) return items
  return items.filter((item) => normalizeTerm(label(item)).includes(needle))
}

export type QuickLinkIcon = 'home' | 'orders' | 'catalog' | 'store' | 'settings'

export type QuickLink = {
  title: string
  url: string
  icon: QuickLinkIcon
}

/**
 * Accesos rápidos a pantallas, con las mismas reglas de visibilidad que el
 * sidebar (`app-sidebar.tsx`): Inicio siempre; Pedidos, Catálogo y Tienda
 * según permiso. Si agregas o restringes una entrada del sidebar, refleja el
 * cambio aquí.
 */
export function buildQuickLinks(nav: NavProps, isAuthenticated: boolean): QuickLink[] {
  if (!isAuthenticated) return []
  const links: QuickLink[] = [{ title: 'Inicio', url: '/', icon: 'home' }]
  if (hasPerm(nav, PERM.orderView)) {
    links.push({ title: 'Pedidos', url: '/orders', icon: 'orders' })
  }
  if (hasPerm(nav, PERM.catalogView)) {
    links.push({ title: 'Catálogo', url: '/catalog', icon: 'catalog' })
  }
  if (hasPerm(nav, PERM.storeManage)) {
    links.push({ title: 'Tienda', url: '/settings/store', icon: 'store' })
  }
  if (hasPerm(nav, PERM.settingsManage)) {
    links.push({ title: 'Configuración', url: '/settings', icon: 'settings' })
  }
  return links
}
