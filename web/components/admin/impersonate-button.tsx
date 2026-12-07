import { router } from '@inertiajs/react'
import { Eye } from 'lucide-react'
import { useState } from 'react'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'

/** "Entrar como este usuario": abre una sesión de soporte de 1 hora (con confirmación). */
export function ImpersonateButton({ userId, label }: { userId: string; label: string }) {
  const [busy, setBusy] = useState(false)
  return (
    <AlertDialog>
      <AlertDialogTrigger asChild>
        <Button type="button" variant="outline" size="sm" disabled={busy}>
          <Eye className="size-4" aria-hidden />
          Entrar como
        </Button>
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Entrar como {label}</AlertDialogTitle>
          <AlertDialogDescription>
            Verás la app exactamente como este usuario durante 1 hora como máximo. Quedará registrado en la auditoría
            con tu usuario y tu IP, y no podrás cambiar su contraseña, correo, 2FA ni borrar su cuenta. Tu sesión de
            administrador se conserva y puedes volver con «Salir».
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Cancelar</AlertDialogCancel>
          <AlertDialogAction
            onClick={() =>
              router.post(
                `/admin/users/${userId}/impersonate`,
                {},
                { onStart: () => setBusy(true), onFinish: () => setBusy(false) },
              )
            }
          >
            Entrar
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}
