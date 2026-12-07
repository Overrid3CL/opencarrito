import { Head } from '@inertiajs/react'
import { Home, SearchX } from 'lucide-react'
import { ErrorPage } from '@/components/errors/ErrorPage'

export default function NotFound() {
  return (
    <>
      <Head title="No encontrado" />
      <ErrorPage
        code={404}
        title="Página no encontrada"
        description="La página que buscas no existe o fue movida. Revisa la URL o vuelve al inicio."
        icon={SearchX}
        iconClassName="bg-muted text-muted-foreground"
        actions={[
          { label: 'Ir al inicio', href: '/', icon: Home },
        ]}
      />
    </>
  )
}
