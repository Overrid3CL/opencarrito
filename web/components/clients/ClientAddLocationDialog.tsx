'use client'

import { zodResolver } from '@hookform/resolvers/zod'
import { useEffect, useState } from 'react'
import { useForm as useReactHookForm } from 'react-hook-form'
import { LocationFields } from '@/components/clients/client-form-fields'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Form } from '@/components/ui/form'
import { putClientBundleFromShow } from '@/lib/client-bundle-submit'
import { emptyLocation, locationSchema, type LocationFormValues } from '@/lib/schemas/client'
import { detailToBundle, type ClientDetailDTO } from '@/pages/Clients/client-mappers'
import type { ClientLabels } from '@/pages/Clients/labels'

type Props = {
  client: ClientDetailDTO
  labels: ClientLabels
  open: boolean
  onOpenChange: (open: boolean) => void
  serverErrors?: Record<string, string>
}

export function ClientAddLocationDialog({
  client,
  labels,
  open,
  onOpenChange,
  serverErrors,
}: Props) {
  const [processing, setProcessing] = useState(false)
  const rhf = useReactHookForm<LocationFormValues>({
    resolver: zodResolver(locationSchema),
    defaultValues: emptyLocation(),
  })

  useEffect(() => {
    if (!open) return
    rhf.reset(emptyLocation())
  }, [open, rhf])

  useEffect(() => {
    if (!serverErrors) return
    for (const [key, message] of Object.entries(serverErrors)) {
      if (message && key.startsWith('locations.')) {
        const field = key.replace(/^locations\.\d+\./, '') as keyof LocationFormValues
        if (field in emptyLocation()) {
          rhf.setError(field, { type: 'server', message })
        }
      }
    }
  }, [serverErrors, rhf])

  const onSubmit = rhf.handleSubmit((locationValues) => {
    if (!client.id) return
    const bundle = detailToBundle(client)
    bundle.locations = [...bundle.locations, locationValues]
    putClientBundleFromShow(client.id, bundle, {
      successMessage: `${labels.clientLocation} agregada`,
      onStart: () => setProcessing(true),
      onFinish: () => setProcessing(false),
      onSuccess: () => onOpenChange(false),
    })
  })

  const title = `Agregar ${labels.clientLocation.toLowerCase()}`

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          <DialogDescription>
            Registra una nueva {labels.clientLocation.toLowerCase()} para este {labels.client.toLowerCase()}.
          </DialogDescription>
        </DialogHeader>
        <Form {...rhf}>
          <form className="space-y-4" onSubmit={onSubmit}>
            <LocationFields rhf={rhf} prefix="" />
            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                onClick={() => onOpenChange(false)}
                disabled={processing}
              >
                Cancelar
              </Button>
              <Button type="submit" disabled={processing}>
                {processing ? 'Guardando…' : 'Guardar'}
              </Button>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  )
}
