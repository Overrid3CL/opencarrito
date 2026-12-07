import { usePage } from '@inertiajs/react'
import { useMemo } from 'react'
import { lowerTerm, term, type TermKey } from '@/lib/terminology'
import type { PageProps } from '@/types'

/**
 * Vocabulario de la organización activa (`nav.terms`, resuelto por el servidor
 * según el rubro).
 *
 * ```tsx
 * const { t, lower } = useTerminology()
 * <h1>{t('clientPlural')}</h1>            // "Clientes" | "Pacientes" | ...
 * <p>Este {lower('client')} está archivado.</p>
 * ```
 *
 * Sin organización (o sin el término) devuelve el texto por defecto.
 */
export function useTerminology() {
  const { nav } = usePage<PageProps>().props
  const terms = nav?.terms
  return useMemo(
    () => ({
      terms,
      /** Texto del término. */
      t: (key: TermKey) => term(terms, key),
      /** Texto del término en minúsculas, para usar dentro de una frase. */
      lower: (key: TermKey) => lowerTerm(terms, key),
    }),
    [terms],
  )
}
