import type { Comunas } from '@opencarrito/core'
import type { ApiResult } from './http'

/**
 * Carga la lista de comunas una sola vez por visita y la guarda en memoria.
 * Quien la necesite (el paso Datos hoy; la factura en `f1b-08`) llama a `load()`:
 * mientras una petición está en curso todos comparten la misma, y una vez cargada
 * no se vuelve a pedir. Un fallo no se guarda, así que «Reintentar» pide de nuevo.
 */
export type ComunasLoader = {
  load(): Promise<ApiResult<Comunas>>
  /** La lista si ya se cargó; sirve para pintarla sin esperar un turno al volver al paso. */
  loaded(): Comunas | null
}

export function createComunasLoader(fetchComunas: () => Promise<ApiResult<Comunas>>): ComunasLoader {
  let current: Promise<ApiResult<Comunas>> | null = null
  let data: Comunas | null = null
  return {
    loaded: () => data,
    load() {
      if (!current) {
        const attempt = fetchComunas()
        current = attempt
        void attempt.then((result) => {
          if (result.ok) data = result.data
          else if (current === attempt) current = null
        })
      }
      return current
    },
  }
}
