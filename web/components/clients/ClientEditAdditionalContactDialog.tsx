'use client'

import { zodResolver } from '@hookform/resolvers/zod'
import { useEffect, useState } from 'react'
import { useForm as useReactHookForm, type Control } from 'react-hook-form'
import {
  AdditionalContactFields,
  BillingContactCheckbox,
  type AdditionalContactFieldsShape,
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
import { putClientBundleFromShow } from '@/lib/client-bundle-submit'
import {
  additionalContactSchema,
  emptyAdditionalContact,
  type AdditionalContactFormValues,
} from '@/lib/schemas/client'
import { detailToBundle, type ClientDetailDTO } from '@/pages/Clients/client-mappers'

type ContactDTO = ClientDetailDTO['contacts'][number]

type Props = {
  client: ClientDetailDTO
  contact?: ContactDTO
  open: boolean
  onOpenChange: (open: boolean) => void
  serverErrors?: Record<string, string>
}

function contactDefaults(contact?: ContactDTO): AdditionalContactFormValues {
  if (!contact) return emptyAdditionalContact()
  return {
    id: contact.id,
    client_location_id: contact.clientLocationId,
    name: contact.name ?? '',
    role: contact.role ?? '',
    phone: contact.phone ?? '',
    email: contact.email ?? '',
    is_billing_contact: contact.isBillingContact ?? false,
    custom_data: contact.customData || '{}',
  }
}

export function ClientEditAdditionalContactDialog({
  client,
  contact,
  open,
  onOpenChange,
  serverErrors,
}: Props) {
  const isEdit = Boolean(contact?.id)
  const [processing, setProcessing] = useState(false)
  const rhf = useReactHookForm<AdditionalContactFormValues>({
    resolver: zodResolver(additionalContactSchema),
    defaultValues: contactDefaults(contact),
  })

  useEffect(() => {
    if (!open) return
    rhf.reset(contactDefaults(contact))
  }, [open, contact, rhf])

  useEffect(() => {
    if (!serverErrors) return
    for (const [key, message] of Object.entries(serverErrors)) {
      if (!message) continue
      if (key === 'name' || key === 'role' || key === 'phone' || key === 'email') {
        rhf.setError(key as keyof AdditionalContactFormValues, { type: 'server', message })
      }
    }
  }, [serverErrors, rhf])

  const billingChecked = rhf.watch('is_billing_contact') ?? false

  const onSubmit = rhf.handleSubmit((values) => {
    if (!client.id) return
    const bundle = detailToBundle(client)
    const entry = {
      id: values.id,
      client_location_id: values.client_location_id ?? '',
      name: values.name,
      role: values.role ?? '',
      email: values.email ?? '',
      phone: values.phone ?? '',
      is_billing_contact: values.is_billing_contact ?? false,
      custom_data: values.custom_data || '{}',
    }

    if (isEdit && values.id) {
      bundle.contacts = bundle.contacts.map((c) => (c.id === values.id ? entry : c))
    } else {
      bundle.contacts = [...bundle.contacts, entry]
    }

    if (entry.is_billing_contact) {
      bundle.primary_contact_is_billing = false
      bundle.contacts = bundle.contacts.map((c, idx) => ({
        ...c,
        is_billing_contact: isEdit && values.id ? c.id === values.id : idx === bundle.contacts.length - 1,
      }))
    } else if (isEdit && values.id) {
      bundle.contacts = bundle.contacts.map((c) =>
        c.id === values.id ? { ...c, is_billing_contact: false } : c,
      )
    }

    putClientBundleFromShow(client.id, bundle, {
      successMessage: isEdit ? 'Contacto actualizado' : 'Contacto agregado',
      onStart: () => setProcessing(true),
      onFinish: () => setProcessing(false),
      onSuccess: () => onOpenChange(false),
    })
  })

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{isEdit ? 'Editar contacto' : 'Agregar contacto'}</DialogTitle>
          <DialogDescription>Indica al menos teléfono o correo.</DialogDescription>
        </DialogHeader>
        <Form {...rhf}>
          <form className="space-y-4" onSubmit={onSubmit}>
            <AdditionalContactFields
              control={rhf.control as unknown as Control<AdditionalContactFieldsShape>}
              contactError={serverErrors?._contact}
            />
            <BillingContactCheckbox
              checked={billingChecked}
              onChange={(checked) => rhf.setValue('is_billing_contact', checked)}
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
