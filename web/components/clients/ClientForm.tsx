import { useEffect, useMemo } from 'react'
import { useForm as useInertiaForm } from '@inertiajs/react'
import { Building2, MapPin, UserRound } from 'lucide-react'
import { zodResolver } from '@hookform/resolvers/zod'
import {
  useForm as useReactHookForm,
  type Control,
} from 'react-hook-form'
import { Button } from '@/components/ui/button'
import { FormActionsBar, FormSection, OptionalMark } from '@/components/form-section'
import { Form, FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { AddressBlock } from '@/components/clients/AddressBlock'
import {
  BillingContactCheckbox,
  PrimaryContactFields,
  type PrimaryContactFieldsShape,
} from '@/components/clients/client-form-fields'
import {
  applyPersonaPrimaryContact,
  clientBundleSchema,
  emptyAddress,
  emptyClientBundle,
  type ClientBundleValues,
} from '@/lib/schemas/client'
import { useTerminology } from '@/hooks/use-terminology'
import { useClientLabels } from '@/pages/Clients/labels'

const EMPTY_SOURCE = '__none__'

export type ClientFormProps = {
  action: 'post' | 'put'
  url: string
  initial?: Partial<ClientBundleValues>
  leadSources: { id: string; label: string }[]
  serverErrors?: Record<string, string>
  /** Oculta el país ISO. */
  hideCountryIso?: boolean
  /** Destino del botón Cancelar. Por defecto vuelve al listado o al detalle. */
  cancelUrl?: string
}

function toFormValues(initial?: Partial<ClientBundleValues>): ClientBundleValues {
  const base = emptyClientBundle()
  if (!initial) return base
  return {
    ...base,
    ...initial,
    primary_address: { ...emptyAddress, ...initial.primary_address },
    locations: initial.locations ?? [],
    contacts: initial.contacts ?? [],
  }
}

export function ClientForm({
  action,
  url,
  initial,
  leadSources,
  serverErrors,
  hideCountryIso,
  cancelUrl,
}: ClientFormProps) {
  const labels = useClientLabels()
  const { lower } = useTerminology()
  const defaults = useMemo(() => toFormValues(initial), [initial])
  const inertia = useInertiaForm({ bundle: '' })
  const rhf = useReactHookForm<ClientBundleValues>({
    resolver: zodResolver(clientBundleSchema),
    defaultValues: defaults,
  })

  useEffect(() => {
    if (!serverErrors) return
    for (const [key, message] of Object.entries(serverErrors)) {
      if (message && key !== '_contact' && key !== '_error') {
        rhf.setError(key as keyof ClientBundleValues, { type: 'server', message })
      }
    }
  }, [serverErrors, rhf])

  const isPersona = rhf.watch('client_type') === 'persona_natural'
  const clientName = rhf.watch('name')

  useEffect(() => {
    if (!isPersona) return
    rhf.setValue('primary_contact_name', clientName ?? '', {
      shouldDirty: false,
      shouldValidate: false,
    })
  }, [isPersona, clientName, rhf])

  const onSubmit = rhf.handleSubmit((values) => {
    const payload = applyPersonaPrimaryContact(values)
    inertia.transform(() => ({ bundle: JSON.stringify(payload) }))
    if (action === 'put') {
      inertia.put(url, { preserveScroll: true })
    } else {
      inertia.post(url, { preserveScroll: true })
    }
  })

  const submitLabel = action === 'put' ? 'Guardar cambios' : `Crear ${lower('client')}`
  const backUrl = cancelUrl ?? (action === 'put' ? url : '/clients')

  return (
    <Form {...rhf}>
      <form onSubmit={onSubmit}>
        <div className="max-w-5xl divide-y">
          <FormSection
            icon={Building2}
            title={labels.client}
            description={`Datos generales e identificación del ${lower('client')}.`}
          >
            <div className="grid gap-4 md:grid-cols-2">
              <FormField
                control={rhf.control}
                name="client_type"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>
                      Tipo <span className="text-destructive">*</span>
                    </FormLabel>
                    <Select
                      value={field.value}
                      onValueChange={(v) => {
                        field.onChange(v)
                        if (v === 'persona_natural') {
                          rhf.clearErrors('tax_id')
                          rhf.setValue('primary_contact_name', rhf.getValues('name') ?? '', {
                            shouldDirty: false,
                            shouldValidate: false,
                          })
                          rhf.setValue('primary_contact_role', '', {
                            shouldDirty: false,
                            shouldValidate: false,
                          })
                        }
                      }}
                    >
                      <FormControl>
                        <SelectTrigger className="w-full">
                          <SelectValue placeholder="Seleccionar tipo" />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        <SelectGroup>
                          <SelectItem value="persona_natural">Persona natural</SelectItem>
                          <SelectItem value="empresa">Empresa</SelectItem>
                        </SelectGroup>
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={rhf.control}
                name="name"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>
                      Nombre <span className="text-destructive">*</span>
                    </FormLabel>
                    <FormControl>
                      <Input placeholder="Nombre o razón comercial" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              {rhf.watch('client_type') === 'empresa' && (
                <FormField
                  control={rhf.control}
                  name="legal_name"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>
                        Razón social
                        <OptionalMark />
                      </FormLabel>
                      <FormControl>
                        <Input placeholder="Comercial Andes SpA" {...field} />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              )}
              <FormField
                control={rhf.control}
                name="tax_id"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>
                      Identificador fiscal{' '}
                      {rhf.watch('client_type') === 'empresa' ? (
                        <span className="text-destructive">*</span>
                      ) : (
                        <OptionalMark />
                      )}
                    </FormLabel>
                    <FormControl>
                      <Input className="font-mono" placeholder="12-3456789" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={rhf.control}
                name="source_id"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>
                      Fuente del lead
                      <OptionalMark />
                    </FormLabel>
                    <Select
                      value={field.value ? field.value : EMPTY_SOURCE}
                      onValueChange={(v) => field.onChange(v === EMPTY_SOURCE ? '' : v)}
                    >
                      <FormControl>
                        <SelectTrigger className="w-full">
                          <SelectValue placeholder="—" />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        <SelectGroup>
                          <SelectItem value={EMPTY_SOURCE}>—</SelectItem>
                          {leadSources.map((s) => (
                            <SelectItem key={s.id} value={s.id}>
                              {s.label}
                            </SelectItem>
                          ))}
                        </SelectGroup>
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>
          </FormSection>

          <FormSection
            icon={MapPin}
            title="Dirección principal"
            description={`Dirección registrada del ${lower('client')}.`}
          >
            <AddressBlock
              prefix=""
              value={rhf.watch('primary_address')}
              onChange={(v) =>
                rhf.setValue('primary_address', v, { shouldValidate: false, shouldDirty: true })
              }
              hideCountry={hideCountryIso}
            />
          </FormSection>

          <FormSection
            icon={UserRound}
            title="Contacto principal"
            description="Indica al menos teléfono o correo."
          >
            <PrimaryContactFields
              control={rhf.control as unknown as Control<PrimaryContactFieldsShape>}
              contactError={serverErrors?._contact}
              personaNatural={isPersona}
            />
            <BillingContactCheckbox
              checked={rhf.watch('primary_contact_is_billing') ?? false}
              onChange={(checked) => {
                rhf.setValue('primary_contact_is_billing', checked)
                if (checked) {
                  const contacts = rhf.getValues('contacts') ?? []
                  rhf.setValue(
                    'contacts',
                    contacts.map((c) => ({ ...c, is_billing_contact: false })),
                  )
                }
              }}
            />
            <FormField
              control={rhf.control}
              name="internal_notes"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>
                    Notas internas
                    <OptionalMark />
                  </FormLabel>
                  <FormControl>
                    <Textarea
                      value={field.value ?? ''}
                      onChange={field.onChange}
                      rows={3}
                      className="resize-none"
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
          </FormSection>
        </div>

        <FormActionsBar>
          <Button type="button" variant="ghost" asChild>
            <a href={backUrl}>Cancelar</a>
          </Button>
          <Button type="submit" disabled={inertia.processing}>
            {submitLabel}
          </Button>
        </FormActionsBar>
      </form>
    </Form>
  )
}
