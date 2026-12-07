import { Head } from '@inertiajs/react'
import { Home, LogIn, LockKeyhole } from 'lucide-react'
import { ErrorPage } from '@/components/errors/ErrorPage'
import type { PageProps } from '@/types'

type Props = PageProps<{ message?: string; loginUrl?: string }>

export default function Unauthorized({ message, loginUrl }: Props) {
  const loginHref = loginUrl ?? '/login'

  return (
    <>
      <Head title="No autorizado" />
      <ErrorPage
        code={401}
        title="No autorizado"
        description={
          message ??
          'Debes iniciar sesión para acceder a este recurso. Tu sesión puede haber expirado o no tienes credenciales válidas.'
        }
        icon={LockKeyhole}
        iconClassName="bg-warning-muted text-warning"
        actions={[
          { label: 'Iniciar sesión', href: loginHref, icon: LogIn },
          { label: 'Ir al inicio', href: '/', variant: 'outline', icon: Home },
        ]}
      />
    </>
  )
}
