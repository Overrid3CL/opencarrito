import { Head } from '@inertiajs/react'
import { Clock, Home, Timer } from 'lucide-react'
import { ErrorPage } from '@/components/errors/ErrorPage'
import type { PageProps } from '@/types'

type Props = PageProps<{ retryAfter?: string }>

export default function TooManyRequests({ retryAfter }: Props) {
  return (
    <>
      <Head title="Demasiadas solicitudes" />
      <ErrorPage
        code={429}
        title="Demasiadas solicitudes"
        description="Has superado el límite de solicitudes permitidas. Espera un momento antes de intentarlo de nuevo."
        icon={Timer}
        iconClassName="bg-warning-muted text-warning"
        actions={[{ label: 'Ir al inicio', href: '/', icon: Home }]}
      >
        {retryAfter && (
          <p className="mb-6 flex items-center justify-center gap-2 text-sm text-muted-foreground">
            <Clock className="size-4" />
            Reintenta en {retryAfter} segundos
          </p>
        )}
      </ErrorPage>
    </>
  )
}
