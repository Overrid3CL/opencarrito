import { Head, Link, usePage } from '@inertiajs/react'
import { ArrowLeft, TriangleAlert } from 'lucide-react'
import type { ReactNode } from 'react'
import { AppLogo } from '@/components/app-logo'
import { ModeToggle } from '@/components/mode-toggle'
import { entityRows, formatLegalDate, type LegalEntity } from '@/lib/legal'
import { semanticBannerWarning } from '@/lib/semantic-styles'
import type { PageProps } from '@/types'

export type { LegalEntity }

type Props = {
  title: string
  lastUpdated: string
  entity: LegalEntity
  children: ReactNode
}

/**
 * Marco común de las páginas legales públicas (/terms, /privacy): cabecera con
 * la marca, aviso de plantilla, fecha de revisión y datos del responsable.
 */
export function LegalDocument({ title, lastUpdated, entity, children }: Props) {
  const { appName } = usePage<PageProps>().props

  return (
    <>
      <Head title={title} />
      <div className="min-h-svh bg-background text-foreground">
        <header className="flex items-center justify-between border-b px-6 py-4">
          <Link href="/" className="flex items-center gap-2 font-medium">
            <AppLogo compact />
            <span>{appName}</span>
          </Link>
          <ModeToggle />
        </header>

        <main className="mx-auto w-full max-w-3xl px-6 py-10">
          <Link
            href="/login"
            className="mb-8 inline-flex items-center gap-1.5 text-sm text-muted-foreground hover:text-foreground"
          >
            <ArrowLeft className="size-4" aria-hidden />
            Volver
          </Link>

          {/* Plantilla: este texto NO es asesoría legal y debe reemplazarse antes de producción. */}
          <div role="note" className={`${semanticBannerWarning} mb-8 flex items-start gap-2`}>
            <TriangleAlert className="mt-0.5 size-4 shrink-0" aria-hidden />
            <p>
              <strong>Texto de ejemplo.</strong> Este documento es una plantilla genérica del
              opencarrito y no constituye asesoría legal. Reemplázalo por el contenido revisado
              por tu abogado (ver docs/paginas-legales.md) antes de publicar el producto.
            </p>
          </div>

          <h1 className="text-3xl font-semibold">{title}</h1>
          <p className="mt-2 text-sm text-muted-foreground">
            Última actualización: {formatLegalDate(lastUpdated)}
          </p>

          <div
            className="mt-10 space-y-8 text-sm leading-relaxed text-foreground
              [&_h2]:mb-2 [&_h2]:text-base [&_h2]:font-semibold
              [&_li]:ml-4 [&_p]:text-muted-foreground [&_p+p]:mt-2 [&_ul]:list-disc
              [&_ul]:space-y-1 [&_ul]:text-muted-foreground"
          >
            {children}
          </div>

          <LegalEntityBlock entity={entity} />
        </main>
      </div>
    </>
  )
}

function LegalEntityBlock({ entity }: { entity: LegalEntity }) {
  const rows = entityRows(entity)
  if (rows.length === 0) return null

  return (
    <section className="mt-12 border-t pt-8">
      <h2 className="text-base font-semibold">Responsable del servicio</h2>
      <dl className="mt-4 space-y-2 text-sm">
        {rows.map(([label, value]) => (
          <div key={label} className="flex gap-2">
            <dt className="w-32 shrink-0 text-muted-foreground">{label}</dt>
            <dd>{value}</dd>
          </div>
        ))}
      </dl>
    </section>
  )
}
