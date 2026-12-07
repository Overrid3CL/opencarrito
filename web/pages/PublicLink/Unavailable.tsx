import { Head } from '@inertiajs/react'
import { LinkIcon } from 'lucide-react'
import PublicLayout from '@/layouts/PublicLayout'

/**
 * Respuesta ÚNICA ante cualquier enlace inválido: inexistente, mal formado,
 * vencido o revocado. El texto y el código de estado son siempre los mismos
 * para que no se pueda averiguar si un token existió.
 */
function Unavailable() {
  return (
    <>
      <Head title="Enlace no disponible" />
      <div className="mt-8 rounded-xl border bg-card px-6 py-10 text-center">
        <LinkIcon className="mx-auto size-10 text-muted-foreground" aria-hidden />
        <h1 className="mt-4 text-xl font-semibold">Enlace no disponible</h1>
        <p className="mt-2 text-sm text-muted-foreground">
          Este enlace no existe o ya no está disponible. Pide uno nuevo a quien te lo compartió.
        </p>
      </div>
    </>
  )
}

Unavailable.layout = (page: React.ReactNode) => <PublicLayout>{page}</PublicLayout>

export default Unavailable
