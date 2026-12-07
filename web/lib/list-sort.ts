/**
 * Ordenamiento por columna de los listados.
 *
 * El servidor decide qué columnas son ordenables (`listsort.Spec` en Go) y
 * devuelve el orden que realmente aplicó en la prop `sort`. Acá vive solo el
 * ciclo del clic y su traducción a parámetros de URL.
 */

export type SortDir = 'asc' | 'desc'

/** `by` vacío = el listado va en su orden por defecto. */
export type SortState = { by: string; dir: SortDir | '' }

export const NO_SORT: SortState = { by: '', dir: '' }

/** Tolera una prop ausente o a medias (p. ej. un binario anterior). */
export function parseSort(raw: unknown): SortState {
  const data = (raw ?? {}) as Partial<Record<'by' | 'dir', string>>
  const by = typeof data.by === 'string' ? data.by : ''
  if (!by) return NO_SORT
  return { by, dir: data.dir === 'asc' ? 'asc' : 'desc' }
}

/**
 * Ciclo de tres estados al hacer clic en una cabecera: ascendente, descendente
 * y vuelta al orden por defecto del listado.
 *
 * El tercer estado existe porque el orden por defecto no es arbitrario —la
 * bandeja va por fecha de creación, el inventario por nombre— y sin él no
 * habría forma de recuperarlo salvo recargando la página.
 */
export function nextSort(current: SortState, column: string): SortState {
  if (current.by !== column) return { by: column, dir: 'asc' }
  if (current.dir === 'asc') return { by: column, dir: 'desc' }
  return NO_SORT
}

/** Los parámetros de URL del orden; vacíos cuando se usa el por defecto. */
export function sortParams(sort: SortState): { sort: string; dir: string } {
  if (!sort.by || !sort.dir) return { sort: '', dir: '' }
  return { sort: sort.by, dir: sort.dir }
}

/** Valor de `aria-sort` para la cabecera, como lo espera un lector de pantalla. */
export function ariaSort(sort: SortState, column: string): 'ascending' | 'descending' | 'none' {
  if (sort.by !== column) return 'none'
  return sort.dir === 'asc' ? 'ascending' : 'descending'
}

/**
 * Agrega el orden a los parámetros de un listado, sin ensuciar la URL cuando
 * se usa el orden por defecto: `?sort=&dir=` dejaría dos parámetros vacíos
 * colgando en cada búsqueda.
 */
export function withSort<T extends Record<string, string | number>>(
  params: T,
  sort: SortState,
): T & Partial<Record<'sort' | 'dir', string>> {
  const { sort: by, dir } = sortParams(sort)
  if (!by) return params
  return { ...params, sort: by, dir }
}
