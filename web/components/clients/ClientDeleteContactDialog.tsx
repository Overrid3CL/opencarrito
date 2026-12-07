'use client'

import { useState } from 'react'
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { putClientBundleFromShow } from '@/lib/client-bundle-submit'
import { useTerminology } from '@/hooks/use-terminology'
import { detailToBundle, type ClientDetailDTO } from '@/pages/Clients/client-mappers'

type ContactDTO = ClientDetailDTO['contacts'][number]

type Props = {
  client: ClientDetailDTO
  contact: ContactDTO | null
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function ClientDeleteContactDialog({ client, contact, open, onOpenChange }: Props) {
  const [processing, setProcessing] = useState(false)
  const { lower } = useTerminology()

  const confirm = () => {
    if (!client.id || !contact?.id) return
    const bundle = detailToBundle(client)
    bundle.contacts = bundle.contacts.filter((c) => c.id !== contact.id)
    putClientBundleFromShow(client.id, bundle, {
      successMessage: 'Contacto eliminado',
      onStart: () => setProcessing(true),
      onFinish: () => setProcessing(false),
      onSuccess: () => onOpenChange(false),
    })
  }

  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>¿Eliminar a {contact?.name || 'este contacto'}?</AlertDialogTitle>
          <AlertDialogDescription>
            Se quitará del {lower('client')}. Esta acción no se puede deshacer.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel disabled={processing}>Cancelar</AlertDialogCancel>
          <Button variant="destructive" disabled={processing} onClick={confirm}>
            {processing ? 'Eliminando…' : 'Eliminar'}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}
