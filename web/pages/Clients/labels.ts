import { useTerminology } from '@/hooks/use-terminology'
import { term, type TermMap } from '@/lib/terminology'

/** Los términos de la entidad cliente, ya resueltos para la organización activa. */
export type ClientLabels = {
  client: string
  clientPlural: string
  clientLocation: string
  clientLocationPlural: string
  /** Texto fijo del botón de alta ("Nuevo cliente"). */
  actionCreate: string
}

/** Arma las etiquetas desde `nav.terms`; lo que falte cae al texto por defecto. */
export function clientLabelsFrom(terms: TermMap | null | undefined): ClientLabels {
  return {
    client: term(terms, 'client'),
    clientPlural: term(terms, 'clientPlural'),
    clientLocation: term(terms, 'clientLocation'),
    clientLocationPlural: term(terms, 'clientLocationPlural'),
    actionCreate: term(terms, 'action.create_client'),
  }
}

/** Las etiquetas de cliente de la organización activa (ver `useTerminology`). */
export function useClientLabels(): ClientLabels {
  const { terms } = useTerminology()
  return clientLabelsFrom(terms)
}
