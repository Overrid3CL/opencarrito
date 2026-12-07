import { useEffect, useRef, useState } from 'react'
import {
  EMPTY_RESULTS,
  GLOBAL_SEARCH_DEBOUNCE_MS,
  isSearchable,
  parseResults,
  type SearchResults,
  toQuery,
} from '@/lib/global-search'

type State = {
  results: SearchResults
  loading: boolean
  /** La petición falló (red, 4xx/5xx, 429): distinto de «sin resultados». */
  error: boolean
}

const IDLE: State = { results: EMPTY_RESULTS, loading: false, error: false }

/**
 * Consulta `GET /search` mientras se teclea en la paleta.
 *
 * Tres cuidados: no se consulta por debajo del mínimo (la primera tecla
 * devolvería medio catálogo), cada tecla cancela la petición anterior con
 * `AbortController` (sin eso, una respuesta lenta puede pisar a una más nueva)
 * y el estado solo se toca si la petición sigue siendo la vigente.
 */
export function useGlobalSearch(term: string, enabled: boolean): State {
  const [state, setState] = useState<State>(IDLE)
  const latest = useRef(0)

  useEffect(() => {
    if (!enabled || !isSearchable(term)) {
      latest.current += 1
      setState(IDLE)
      return
    }

    const id = ++latest.current
    const controller = new AbortController()
    setState((prev) => ({ ...prev, loading: true, error: false }))

    const timer = window.setTimeout(() => {
      fetch(`/search?q=${encodeURIComponent(toQuery(term))}`, {
        signal: controller.signal,
        headers: { Accept: 'application/json' },
        credentials: 'same-origin',
      })
        .then((res) => {
          if (!res.ok) throw new Error(`search ${res.status}`)
          return res.json()
        })
        .then((raw) => {
          if (id !== latest.current) return
          setState({ results: parseResults(raw), loading: false, error: false })
        })
        .catch((err: unknown) => {
          // Un abort es lo normal al seguir tecleando: no es un error.
          if (id !== latest.current || (err instanceof DOMException && err.name === 'AbortError')) {
            return
          }
          setState({ results: EMPTY_RESULTS, loading: false, error: true })
        })
    }, GLOBAL_SEARCH_DEBOUNCE_MS)

    return () => {
      window.clearTimeout(timer)
      controller.abort()
    }
  }, [term, enabled])

  return state
}
