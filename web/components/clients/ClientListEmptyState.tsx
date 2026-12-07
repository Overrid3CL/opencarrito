'use client'

import { Link } from '@inertiajs/react'
import { Users } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { PanelEmptyState } from '@/components/ui/panel-empty-state'
import type { ClientLabels } from '@/pages/Clients/labels'

type Props = {
  labels: ClientLabels
  hasActiveFilters: boolean
  /** Sin URL (rol sin permiso para crear) no se muestra el botón de alta. */
  createUrl?: string
  onClearFilters: () => void
}

export function ClientListEmptyState({ labels, hasActiveFilters, createUrl, onClearFilters }: Props) {
  const singular = labels.client.toLowerCase()
  const plural = labels.clientPlural.toLowerCase()

  const title = hasActiveFilters ? `Ningún ${singular} coincide` : `Sin ${plural} registrados`
  const description = hasActiveFilters
    ? 'Prueba con otros términos o quita los filtros para ver el listado completo.'
    : `Aún no hay ${plural} en tu organización. Agrega el primero para registrar visitas, cotizaciones y trabajos.`

  return (
    <PanelEmptyState icon={Users} title={title} description={description}>
      {!hasActiveFilters ? (
        createUrl ? (
          <Button asChild>
            <Link href={createUrl}>Agregar {singular}</Link>
          </Button>
        ) : null
      ) : (
        <Button type="button" variant="outline" onClick={onClearFilters}>
          Quitar filtros
        </Button>
      )}
    </PanelEmptyState>
  )
}
