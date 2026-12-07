import { useEffect } from 'react'
import { usePage } from '@inertiajs/react'
import { toast } from 'sonner'
import type { FlashMessage, SharedProps } from '@/types'

function fireToast(fn: typeof toast.success, msg: FlashMessage) {
  fn(msg.message, { description: msg.description })
}

export function FlashMessages() {
  const { flash } = usePage<SharedProps>().props

  useEffect(() => {
    if (!flash) return
    // En una carga completa de página este efecto corre antes de que el Toaster,
    // que se monta después, se haya suscrito: el toast se emitía sin nadie
    // escuchando y se perdía. Un tick basta; en visitas Inertia no se nota.
    const timer = window.setTimeout(() => {
      if (flash.success) fireToast(toast.success, flash.success)
      if (flash.danger) fireToast(toast.error, flash.danger)
      if (flash.warning) fireToast(toast.warning, flash.warning)
      if (flash.info) fireToast(toast.info, flash.info)
    }, 0)
    return () => window.clearTimeout(timer)
  }, [flash])

  return null
}
