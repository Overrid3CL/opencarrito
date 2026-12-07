import { LifeBuoy, ShieldAlert } from 'lucide-react'
import type { AccountActivityItemDTO } from '@/types'

type Props = {
  events?: AccountActivityItemDTO[] | null
}

/**
 * Últimos eventos de seguridad de la cuenta (inicios de sesión, intentos fallidos,
 * cambios de contraseña o correo, 2FA, sesiones y accesos de soporte).
 */
export function SecurityActivity({ events }: Props) {
  const items = events ?? []
  return (
    <section aria-labelledby="security-activity-title" className="space-y-3">
      <div>
        <h2 id="security-activity-title" className="text-sm font-semibold">
          Actividad de seguridad reciente
        </h2>
        <p className="text-sm text-muted-foreground">
          Si no reconoces algún evento, cambia tu contraseña y cierra las otras sesiones.
        </p>
      </div>
      {items.length === 0 ? (
        <p className="text-sm text-muted-foreground">Aún no hay actividad registrada.</p>
      ) : (
        <ul className="divide-y rounded-lg border bg-card text-sm">
          {items.map((event) => (
            <li
              key={event.id}
              className="flex flex-wrap items-center justify-between gap-2 px-4 py-2.5"
            >
              <span className="flex items-center gap-2">
                {event.bySupport ? (
                  <LifeBuoy className="size-4 shrink-0 text-amber-600" aria-hidden />
                ) : event.failed ? (
                  <ShieldAlert className="size-4 shrink-0 text-destructive" aria-hidden />
                ) : null}
                <span className={event.failed ? 'text-destructive' : undefined}>{event.label}</span>
              </span>
              <span className="text-muted-foreground">
                {event.when}
                {event.ipAddress ? ` · IP ${event.ipAddress}` : ''}
              </span>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
