import { Head } from '@inertiajs/react'
import { ArrowLeft, Home, ShieldAlert } from 'lucide-react'
import { ErrorPage } from '@/components/errors/ErrorPage'
import type { PageProps } from '@/types'

type Props = PageProps<{ message?: string }>

export default function Forbidden({ message }: Props) {
  return (
    <>
      <Head title="Acceso denegado" />
      <ErrorPage
        code={403}
        title="Acceso denegado"
        description={
          message ??
          'No tienes permisos para ver este recurso o realizar esta acción. Si crees que es un error, contacta al administrador de tu organización.'
        }
        icon={ShieldAlert}
        iconClassName="bg-destructive/10 text-destructive"
        actions={[
          { label: 'Ir al inicio', href: '/', icon: Home },
          { label: 'Volver', onClick: () => window.history.back(), variant: 'outline', icon: ArrowLeft },
        ]}
      />
    </>
  )
}
