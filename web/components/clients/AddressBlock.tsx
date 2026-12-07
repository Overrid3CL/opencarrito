import { FormItem } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import type { ClientBundleValues } from '@/lib/schemas/client'

type Address = ClientBundleValues['primary_address']

type Props = {
  title?: string
  prefix: string
  value: Address
  onChange: (v: Address) => void
  countryError?: string
  /** Oculta el selector de país. */
  hideCountry?: boolean
  /** Oculta código postal. */
  hidePostalCode?: boolean
  /** Marca calle como obligatoria en la UI. */
  required?: boolean
  streetError?: string
}

export function AddressBlock({
  title,
  prefix,
  value,
  onChange,
  countryError,
  hideCountry,
  hidePostalCode,
  required,
  streetError,
}: Props) {
  const set = (k: keyof Address, v: string | undefined) => onChange({ ...value, [k]: v })

  return (
    <div className="grid gap-2 md:grid-cols-2">
      {title ? (
        <p className="md:col-span-2 text-sm font-medium">
          {title}
          {required ? <span className="text-destructive"> *</span> : null}
        </p>
      ) : null}
      <FormItem>
        <Label>
          {prefix} Calle{required ? <span className="text-destructive"> *</span> : null}
        </Label>
        <Input
          placeholder="123 Main Street"
          value={value.street_1 ?? ''}
          onChange={(e) => set('street_1', e.target.value)}
        />
        {streetError ? <p className="text-sm text-destructive">{streetError}</p> : null}
      </FormItem>
      <FormItem>
        <Label>
          Complemento
          <span className="ml-1 font-normal text-muted-foreground">· opcional</span>
        </Label>
        <Input
          placeholder="Suite 802"
          value={value.street_2 ?? ''}
          onChange={(e) => set('street_2', e.target.value)}
        />
      </FormItem>
      <FormItem>
        <Label>Ciudad</Label>
        <Input
          placeholder="Springfield"
          value={value.city ?? ''}
          onChange={(e) => set('city', e.target.value)}
        />
      </FormItem>
      <FormItem>
        <Label>Provincia / estado</Label>
        <Input
          placeholder="California"
          value={value.province ?? ''}
          onChange={(e) => set('province', e.target.value)}
        />
      </FormItem>
      {!hidePostalCode ? (
        <FormItem>
          <Label>
            Código postal
            <span className="ml-1 font-normal text-muted-foreground">· opcional</span>
          </Label>
          <Input
            className="font-mono"
            placeholder="94105"
            value={value.postal_code ?? ''}
            onChange={(e) => set('postal_code', e.target.value)}
          />
        </FormItem>
      ) : null}
      {!hideCountry ? (
        <FormItem>
          <Label>
            País (ISO) <span className="text-destructive">*</span>
          </Label>
          <Input
            maxLength={2}
            placeholder="US"
            className="font-mono uppercase"
            value={value.country ?? ''}
            onChange={(e) => set('country', e.target.value.toUpperCase())}
          />
          {countryError ? <p className="text-sm text-destructive">{countryError}</p> : null}
        </FormItem>
      ) : countryError ? (
        <p className="md:col-span-2 text-sm text-destructive">{countryError}</p>
      ) : null}
    </div>
  )
}
