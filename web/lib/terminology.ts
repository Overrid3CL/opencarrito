/**
 * Terminología por rubro: el vocabulario de la organización activa.
 *
 * El servidor resuelve cada término (override de la organización > pack del
 * rubro > default, ver `internal/platform/terminology`) y lo envía en las props
 * compartidas de Inertia como `nav.terms`. Este módulo es la parte pura: busca
 * un término con respaldo a los textos por defecto. Los componentes usan el hook
 * `useTerminology` (`@/hooks/use-terminology`).
 *
 * Agregar una clave: Go (`keys.go` + `defaults.go`), luego `DEFAULT_TERMS` aquí
 * con el MISMO valor (un test de Go y uno de Vitest lo comprueban) y, si el
 * rubro la cambia, su pack (`packs.go`). Ver docs/industrias-y-terminologia.md.
 */

/**
 * Espejo de `terminology.DefaultLabels` (Go). Son los textos del rubro
 * `general` y el respaldo cuando el servidor no manda un término (páginas sin
 * organización, tests, versiones desfasadas).
 */
export const DEFAULT_TERMS = {
  'client': 'Cliente',
  'clientPlural': 'Clientes',
  'clientLocation': 'Dirección',
  'clientLocationPlural': 'Direcciones',
  'action.create_client': 'Nuevo cliente',
  'action.add_first_client': 'Agrega tu primer cliente',
  'empty.clients': 'Aún no tienes clientes registrados. Crea el primero para empezar.',
} as const

export type TermKey = keyof typeof DEFAULT_TERMS

/** Mapa clave -> texto tal como llega en `nav.terms`. */
export type TermMap = Partial<Record<string, string>>

/** El texto de `key`: el que mandó el servidor, o el por defecto si falta o viene vacío. */
export function term(terms: TermMap | null | undefined, key: TermKey): string {
  return terms?.[key] || DEFAULT_TERMS[key]
}

/**
 * Minúsculas para insertar un término en medio de una frase ("este
 * paciente"). Usa la configuración regional española.
 */
export function lowerTerm(terms: TermMap | null | undefined, key: TermKey): string {
  return term(terms, key).toLocaleLowerCase('es')
}
