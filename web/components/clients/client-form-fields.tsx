import type { Control, FieldValues, Path, UseFormReturn } from 'react-hook-form'
import { AddressBlock } from '@/components/clients/AddressBlock'
import { Button } from '@/components/ui/button'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { emptyAddress, type ClientBundleValues } from '@/lib/schemas/client'

export type PrimaryContactFieldsShape = Pick<
  ClientBundleValues,
  | 'primary_contact_name'
  | 'primary_contact_role'
  | 'primary_contact_phone'
  | 'primary_contact_email'
>

export function PrimaryContactFields({
  control,
  contactError,
  personaNatural,
}: {
  control: Control<PrimaryContactFieldsShape>
  contactError?: string
  /** Oculta nombre y rol; el contacto es la misma persona que el cliente. */
  personaNatural?: boolean
}) {
  return (
    <>
      {personaNatural ? (
        <p className="mb-3 text-sm text-muted-foreground">
          El contacto principal es la misma persona que el cliente.
        </p>
      ) : null}
      <div className="grid gap-4 md:grid-cols-2">
        {!personaNatural ? (
          <FormField
            control={control}
            name="primary_contact_name"
            render={({ field }) => (
              <FormItem>
                <FormLabel>
                  Nombre
                  <span className="ml-1 font-normal text-muted-foreground">· opcional</span>
                </FormLabel>
                <FormControl>
                  <Input placeholder="Ej: Juan Pérez" {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
        ) : null}
        {!personaNatural ? (
          <FormField
            control={control}
            name="primary_contact_role"
            render={({ field }) => (
              <FormItem>
                <FormLabel>
                  Cargo / rol
                  <span className="ml-1 font-normal text-muted-foreground">· opcional</span>
                </FormLabel>
                <FormControl>
                  <Input placeholder="Ej: Gerente de operaciones" {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
        ) : null}
        <FormField
          control={control}
          name="primary_contact_phone"
          render={({ field }) => (
            <FormItem>
              <FormLabel>
                Teléfono <span className="text-destructive">*</span>
              </FormLabel>
              <FormControl>
                <Input className="font-mono" placeholder="+56 9 1234 5678" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
        <FormField
          control={control}
          name="primary_contact_email"
          render={({ field }) => (
            <FormItem>
              <FormLabel>
                Correo <span className="text-destructive">*</span>
              </FormLabel>
              <FormControl>
                <Input type="email" placeholder="nombre@correo.cl" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
      </div>
      {contactError ? <p className="text-sm text-destructive">{contactError}</p> : null}
    </>
  )
}

export type AdditionalContactFieldsShape = {
  name: string
  role: string
  phone: string
  email: string
}

export function AdditionalContactFields({
  control,
  contactError,
}: {
  control: Control<AdditionalContactFieldsShape>
  contactError?: string
}) {
  return (
    <>
      <div className="grid gap-4 md:grid-cols-2">
        <FormField
          control={control}
          name="name"
          render={({ field }) => (
            <FormItem>
              <FormLabel>
                Nombre <span className="text-destructive">*</span>
              </FormLabel>
              <FormControl>
                <Input {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
        <FormField
          control={control}
          name="role"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Cargo / rol</FormLabel>
              <FormControl>
                <Input {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
        <FormField
          control={control}
          name="phone"
          render={({ field }) => (
            <FormItem>
              <FormLabel>
                Teléfono <span className="text-destructive">*</span>
              </FormLabel>
              <FormControl>
                <Input {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
        <FormField
          control={control}
          name="email"
          render={({ field }) => (
            <FormItem>
              <FormLabel>
                Correo <span className="text-destructive">*</span>
              </FormLabel>
              <FormControl>
                <Input type="email" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
      </div>
      {contactError ? <p className="text-sm text-destructive">{contactError}</p> : null}
    </>
  )
}

export function BillingContactCheckbox({
  checked,
  onChange,
  disabled,
}: {
  checked: boolean
  onChange: (checked: boolean) => void
  disabled?: boolean
}) {
  return (
    <label className="flex items-center gap-2 text-sm">
      <Switch checked={checked} disabled={disabled} onCheckedChange={onChange} />
      Contacto de facturación
    </label>
  )
}

type LocationShape = ClientBundleValues['locations'][number]

export function LocationFields<T extends FieldValues>({
  rhf,
  prefix,
  hideCountry,
}: {
  rhf: UseFormReturn<T>
  /** e.g. "" for flat location form, or "locations.0." for bundle rows */
  prefix: string
  hideCountry?: boolean
}) {
  const namePath = (field: keyof LocationShape) => `${prefix}${field}` as Path<T>
  const same = rhf.watch(namePath('billing_same_as_service'))

  return (
    <div className="space-y-3">
      <FormField
        control={rhf.control}
        name={namePath('name')}
        render={({ field }) => (
          <FormItem>
            <FormLabel>
              Nombre <span className="text-destructive">*</span>
            </FormLabel>
            <FormControl>
              <Input {...field} />
            </FormControl>
            <FormMessage />
          </FormItem>
        )}
      />
      <AddressBlock
        title="Dirección de servicio"
        prefix=""
        value={rhf.watch(namePath('service_address')) as LocationShape['service_address']}
        onChange={(v) =>
          rhf.setValue(namePath('service_address'), v as never, {
            shouldValidate: false,
            shouldDirty: true,
          })
        }
        hideCountry={hideCountry}
      />
      <label className="flex items-center gap-2 text-sm">
        <input
          type="checkbox"
          checked={Boolean(same)}
          onChange={(e) =>
            rhf.setValue(namePath('billing_same_as_service'), e.target.checked as never)
          }
        />
        Facturación igual a dirección de servicio
      </label>
      {!same ? (
        <AddressBlock
          title="Dirección de facturación"
          prefix="Fact."
          value={
            (rhf.watch(namePath('billing_address')) as LocationShape['billing_address']) ??
            emptyAddress
          }
          onChange={(v) =>
            rhf.setValue(namePath('billing_address'), v as never, {
              shouldValidate: false,
              shouldDirty: true,
            })
          }
          hideCountry={hideCountry}
        />
      ) : null}
    </div>
  )
}

export function LocationRow({
  index,
  rhf,
  labels,
  hideCountry,
}: {
  index: number
  rhf: UseFormReturn<ClientBundleValues>
  labels: { clientLocation: string }
  hideCountry?: boolean
}) {
  const remove = () => {
    const locs = [...(rhf.getValues('locations') ?? [])]
    locs.splice(index, 1)
    rhf.setValue('locations', locs)
  }
  return (
    <div className="space-y-3 rounded-md border border-dashed p-3">
      <div className="flex justify-between">
        <span className="text-sm font-medium">
          {labels.clientLocation} #{index + 1}
        </span>
        <Button type="button" variant="ghost" onClick={remove}>
          Quitar
        </Button>
      </div>
      <LocationFields
        rhf={rhf}
        prefix={`locations.${index}.`}
        hideCountry={hideCountry}
      />
    </div>
  )
}
