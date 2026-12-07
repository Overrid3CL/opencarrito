import { router } from '@inertiajs/react'
import { toast } from 'sonner'
import type { ClientBundleValues } from '@/lib/schemas/client'

type PutVisitOptions = NonNullable<Parameters<typeof router.put>[2]>

function firstServerError(errors: Record<string, string> | undefined): string | undefined {
  if (!errors) return undefined
  for (const message of Object.values(errors)) {
    if (message?.trim()) return message
  }
  return undefined
}

/** Persist full client bundle from detalle (modales) sin salir de Clients/Show. */
export function putClientBundleFromShow(
  clientId: string,
  bundle: ClientBundleValues,
  visit?: PutVisitOptions & { successMessage?: string },
) {
  const { successMessage = 'Cambios guardados', onSuccess, onError, ...rest } = visit ?? {}
  return router.put(
    `/clients/${clientId}`,
    { bundle: JSON.stringify(bundle), _from: 'show' },
    {
      preserveScroll: true,
      ...rest,
      onSuccess: (page) => {
        toast.success(successMessage)
        onSuccess?.(page)
      },
      onError: (errors) => {
        const msg = firstServerError(errors)
        if (msg) toast.error(msg)
        onError?.(errors)
      },
    },
  )
}
