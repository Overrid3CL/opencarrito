import { Head, usePage } from '@inertiajs/react'
import type { ReactNode } from 'react'
import { formatQuotationDate } from '@/lib/format-datetime'
import type { PageProps } from '@/types'

type PublicLinkMeta = {
  organizationName?: string
  expiresAt?: string
}

/**
 * Layout de las páginas públicas por enlace firmado (`/p/{token}`): mobile-first,
 * sin sidebar, sin buscador, sin selector de organización y sin ningún dato de
 * sesión. Quien lo abre no tiene cuenta: el enlace es su única credencial. No
 * comparte nada con AppLayout a propósito.
 *
 * El nombre de la organización y la fecha de vencimiento llegan en la prop
 * `publicLink`, que el backend agrega a toda página pública.
 */
export default function PublicLayout({ children, title }: { children: ReactNode; title?: string }) {
  const { publicLink } = usePage<PageProps<{ publicLink?: PublicLinkMeta }>>().props
  const org = publicLink?.organizationName?.trim()
  const expires = publicLink?.expiresAt ? formatQuotationDate(publicLink.expiresAt) : ''

  return (
    <div className="flex min-h-svh flex-col bg-muted/40">
      <Head title={title}>
        {/* Defensa en profundidad: el backend ya envía X-Robots-Tag: noindex. */}
        <meta name="robots" content="noindex, nofollow, noarchive" />
        <meta name="referrer" content="no-referrer" />
      </Head>
      <header className="border-b bg-card">
        <div className="mx-auto w-full max-w-2xl px-4 py-4">
          <p className="truncate text-base font-semibold tracking-tight">{org || 'Información compartida'}</p>
        </div>
      </header>

      <main className="mx-auto w-full max-w-2xl flex-1 px-4 py-6">{children}</main>

      <footer className="mx-auto w-full max-w-2xl px-4 pb-8 pt-2 text-center text-xs text-muted-foreground">
        {org ? `Información compartida por ${org}.` : 'Información compartida mediante un enlace privado.'}
        {expires ? ` Este enlace vence el ${expires}.` : ''}
      </footer>
    </div>
  )
}
