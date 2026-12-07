import { router, usePage } from '@inertiajs/react'
import { Eye, LogOut } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Button } from '@/components/ui/button'
import { adminUserLabel, impersonationRemainingLabel } from '@/lib/admin'
import type { PageProps } from '@/types'

/**
 * Banner persistente de sesión de soporte ("Entrar como este usuario").
 * Se muestra en todos los layouts autenticados mientras la prop compartida
 * `impersonation` no sea null. "Salir" vuelve a la sesión original del admin.
 */
export function ImpersonationBanner() {
  const { impersonation } = usePage<PageProps>().props
  const [now, setNow] = useState(() => new Date())
  const [leaving, setLeaving] = useState(false)

  useEffect(() => {
    if (!impersonation) return
    const id = window.setInterval(() => setNow(new Date()), 30_000)
    return () => window.clearInterval(id)
  }, [impersonation])

  if (!impersonation) return null

  const name = adminUserLabel({ displayName: impersonation.displayName, email: impersonation.userEmail })

  return (
    <div
      role="alert"
      className="sticky top-0 z-50 flex flex-wrap items-center justify-center gap-x-4 gap-y-2 bg-warning px-4 py-2 text-sm font-medium text-warning-foreground shadow-md"
    >
      <span className="flex items-center gap-2">
        <Eye className="size-4 shrink-0" aria-hidden />
        <span>
          Estás viendo la app como <strong>{name}</strong>
          {name !== impersonation.userEmail ? ` (${impersonation.userEmail})` : ''}
        </span>
        <span className="hidden opacity-90 sm:inline">· {impersonationRemainingLabel(impersonation.expiresAt, now)}</span>
      </span>
      <Button
        type="button"
        size="sm"
        variant="secondary"
        disabled={leaving}
        onClick={() =>
          router.post('/impersonation/stop', {}, { onStart: () => setLeaving(true), onFinish: () => setLeaving(false) })
        }
      >
        <LogOut className="size-4" aria-hidden />
        {leaving ? 'Saliendo…' : 'Salir'}
      </Button>
    </div>
  )
}
