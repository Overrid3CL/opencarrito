'use client'

import { zodResolver } from '@hookform/resolvers/zod'
import { useEffect, useState } from 'react'
import { useForm as useReactHookForm } from 'react-hook-form'
import {
  BillingContactCheckbox,
  PrimaryContactFields,
} from '@/components/clients/client-form-fields'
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
import { withPrimaryBilling } from '@/lib/client-contact-bundle'
import { putClientBundleFromShow } from '@/lib/client-bundle-submit'
import {
  primaryContactSchema,
  type PrimaryContactFormValues,
} from '@/lib/schemas/client'
import { detailToBundle, type ClientDetailDTO } from '@/pages/Clients/client-mappers'

type Props = {
  client: ClientDetailDTO
  open: boolean
  onOpenChange: (open: boolean) => void
  serverErrors?: Record<string, string>
}

function contactDefaults(client: ClientDetailDTO): PrimaryContactFormValues {
  return {
    primary_contact_name: client.primaryContactName ?? '',
    primary_contact_role: client.primaryContactRole ?? '',
    primary_contact_phone: client.primaryContactPhone ?? '',
    primary_contact_email: client.primaryContactEmail ?? '',
    primary_contact_is_billing: client.primaryContactIsBilling ?? false,
  }
}

export function ClientEditPrimaryContactDialog({
  client,
  open,
  onOpenChange,
  serverErrors,
}: Props) {
  const [processing, setProcessing] = useState(false)
  const rhf = useReactHookForm<PrimaryContactFormValues>({
    resolver: zodResolver(primaryContactSchema),
    defaultValues: contactDefaults(client),
  })

  useEffect(() => {
    if (!open) return
    rhf.reset(contactDefaults(client))
  }, [open, client, rhf])

  useEffect(() => {
    if (!serverErrors) return
    for (const [key, message] of Object.entries(serverErrors)) {
      if (!message) continue
      if (
        key === 'primary_contact_name' ||
        key === 'primary_contact_role' ||
        key === 'primary_contact_phone' ||
        key === 'primary_contact_email'
      ) {
        rhf.setError(key as keyof PrimaryContactFormValues, { type: 'server', message })
      }
    }
  }, [serverErrors, rhf])

  const billingChecked = rhf.watch('primary_contact_is_billing') ?? false

  const onSubmit = rhf.handleSubmit((contactValues) => {
    if (!client.id) return
    let bundle = { ...detailToBundle(client), ...contactValues }
    if (contactValues.primary_contact_is_billing) {
      bundle = withPrimaryBilling(bundle, true)
    } else {
      bundle.primary_contact_is_billing = false
    }
    putClientBundleFromShow(client.id, bundle, {
      successMessage: 'Contacto actualizado',
      onStart: () => setProcessing(true),
      onFinish: () => setProcessing(false),
      onSuccess: () => onOpenChange(false),
    })
  })

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>Editar contacto principal</DialogTitle>
          <DialogDescription>Indica al menos teléfono o correo.</DialogDescription>
        </DialogHeader>
        <Form {...rhf}>
          <form className="space-y-4" onSubmit={onSubmit}>
            <PrimaryContactFields control={rhf.control} contactError={serverErrors?._contact} />
            <BillingContactCheckbox
              checked={billingChecked}
              onChange={(checked) => rhf.setValue('primary_contact_is_billing', checked)}
            />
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
