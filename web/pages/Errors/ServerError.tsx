import { Head } from '@inertiajs/react'
import { Home, RefreshCw, ServerCrash } from 'lucide-react'
import { ErrorPage, reloadPage } from '@/components/errors/ErrorPage'
import type { PageProps } from '@/types'

type Props = PageProps<{ message?: string }>

export default function ServerError({ message }: Props) {
  return (
    <>
      <Head title="Error del servidor" />
      <ErrorPage
        code={500}
        title="Error del servidor"
        description={
          message ??
          'Ocurrió un problema inesperado. Nuestro equipo fue notificado. Puedes reintentar o volver al inicio.'
        }
        icon={ServerCrash}
        iconClassName="bg-destructive/10 text-destructive"
        actions={[
          { label: 'Reintentar', onClick: reloadPage, icon: RefreshCw },
          { label: 'Ir al inicio', href: '/', variant: 'outline', icon: Home },
        ]}
      />
    </>
  )
}
