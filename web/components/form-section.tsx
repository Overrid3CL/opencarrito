import type { ReactNode } from 'react'
import type { LucideIcon } from 'lucide-react'

/** Marca un campo opcional (el resto se asume requerido). */
export function OptionalMark() {
  return <span className="ml-1 font-normal text-muted-foreground">· opcional</span>
}

/**
 * Fila de sección de formulario: etiqueta fija (icono + título + descripción) sticky a la
 * izquierda y campos a la derecha. En móvil la etiqueta salta arriba en una sola columna.
 * Va dentro de un contenedor `<div className="max-w-5xl divide-y">` que dibuja las hairlines.
 */
export function FormSection({
  icon: Icon,
  title,
  description,
  children,
}: {
  icon: LucideIcon
  title: string
  description?: string
  children: ReactNode
}) {
  return (
    <section className="grid gap-x-12 gap-y-5 py-8 first:pt-0 md:grid-cols-[15rem_minmax(0,1fr)]">
      <div className="space-y-1 md:sticky md:top-6 md:self-start">
        <div className="flex items-center gap-2 text-muted-foreground">
          <Icon className="size-5 shrink-0" aria-hidden />
          <h2 className="font-semibold text-foreground">{title}</h2>
        </div>
        {description ? (
          <p className="text-sm text-muted-foreground">{description}</p>
        ) : null}
      </div>
      <div className="space-y-4">{children}</div>
    </section>
  )
}

/**
 * Barra de acciones sticky al fondo del formulario. El fondo cubre todo el ancho; el separador
 * y el contenido se alinean con el form (`max-w-5xl`). A la izquierda muestra la nota de campos
 * obligatorios y a la derecha recibe los botones (secundario primero, primario al final).
 */
export function FormActionsBar({ children }: { children: ReactNode }) {
  return (
    <div className="sticky bottom-0 z-10 mt-10 bg-card">
      <div className="flex max-w-5xl flex-col gap-3 border-t py-4 sm:flex-row sm:items-center sm:justify-between">
        <p className="text-sm text-muted-foreground">
          <span className="text-destructive">*</span> Campos obligatorios
        </p>
        <div className="flex justify-end gap-2">{children}</div>
      </div>
    </div>
  )
}
