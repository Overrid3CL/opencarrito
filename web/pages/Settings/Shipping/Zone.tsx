import { useMemo, useRef, useState, type FormEvent, type ReactNode } from 'react'
import { Head, Link, useForm } from '@inertiajs/react'
import { Plus, Trash2 } from 'lucide-react'
import SettingsLayout from '@/layouts/SettingsLayout'
import { PageHeader } from '@/components/page-header'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  initialAreaModes,
  rateRowsFrom,
  zonePayload,
  type AreaMode,
  type ComunaOption,
  type RateRow,
  type RegionOption,
  type ShippingZoneFormDTO,
} from '@/lib/shipping'
import type { PageProps } from '@/types'

type Props = PageProps<{
  zone: ShippingZoneFormDTO | null
  regions: RegionOption[]
  comunas: ComunaOption[]
}>

const MAX_RATES = 20

type Row = RateRow & { uid: number }

function FieldError({ id, message }: { id: string; message?: string }) {
  if (!message) return null
  return (
    <p id={id} role="alert" className="text-sm text-destructive">
      {message}
    </p>
  )
}

function ZoneForm({ zone, regions, comunas, errors }: Props) {
  const editing = zone != null
  const form = useForm({ name: zone?.name ?? '' })
  const [modes, setModes] = useState<Record<string, AreaMode>>(() =>
    initialAreaModes(regions, comunas, zone?.regions ?? [], zone?.comunas ?? []),
  )
  const [selected, setSelected] = useState<string[]>(zone?.comunas ?? [])
  const nextUid = useRef(0)
  const [rows, setRows] = useState<Row[]>(() => rateRowsFrom(zone?.rates ?? []).map((row) => ({ ...row, uid: nextUid.current++ })))
  const fieldErrors = { ...(errors ?? {}), ...form.errors } as Record<string, string | undefined>
  const comunasByRegion = useMemo(() => {
    const byRegion = new Map<string, ComunaOption[]>()
    for (const comuna of comunas) byRegion.set(comuna.region, [...(byRegion.get(comuna.region) ?? []), comuna])
    return byRegion
  }, [comunas])

  function submit(e: FormEvent) {
    e.preventDefault()
    const payload = zonePayload(form.data.name, modes, comunas, selected, rows)
    form.transform(() => payload)
    form.post(editing ? `/settings/shipping/zones/${zone.id}` : '/settings/shipping/zones', { preserveScroll: true })
  }

  function addRow() {
    setRows((current) => [...current, { max: '', price: '', unlimited: false, uid: nextUid.current++ }])
  }

  function setRow(index: number, patch: Partial<RateRow>) {
    setRows((current) => current.map((row, i) => (i === index ? { ...row, ...patch } : row)))
  }

  function toggleComuna(code: string, checked: boolean) {
    setSelected((current) => (checked ? [...current, code] : current.filter((item) => item !== code)))
  }

  const title = editing ? `Editar zona ${zone.name}` : 'Nueva zona'

  return (
    <>
      <Head title={`Configuración — ${title}`} />
      <PageHeader title={title} description="Los cambios no alteran los pedidos que ya se crearon." />
      <form onSubmit={submit} className="max-w-3xl space-y-8" noValidate>
        <div className="space-y-1.5">
          <Label htmlFor="zone-name">Nombre</Label>
          <Input
            id="zone-name"
            value={form.data.name}
            maxLength={60}
            onChange={(e) => form.setData('name', e.target.value)}
            aria-invalid={fieldErrors.name ? true : undefined}
            aria-describedby={fieldErrors.name ? 'zone-name-error' : undefined}
          />
          <FieldError id="zone-name-error" message={fieldErrors.name} />
        </div>

        <section className="space-y-3" aria-labelledby="zone-areas-title">
          <div>
            <h2 id="zone-areas-title" className="font-semibold">
              Dónde despacha
            </h2>
            <p className="text-sm text-muted-foreground">
              Elige regiones completas o comunas sueltas. Una comuna no puede estar en dos zonas.
            </p>
          </div>
          <FieldError id="zone-areas-error" message={fieldErrors.areas} />
          <div className="divide-y rounded-lg border">
            {regions.map((region) => {
              const mode = modes[region.code] ?? 'none'
              const list = comunasByRegion.get(region.code) ?? []
              return (
                <fieldset key={region.code} className="space-y-2 p-3">
                  <legend className="px-1 text-sm font-medium">{region.name}</legend>
                  <div className="flex flex-wrap gap-4 text-sm">
                    {(
                      [
                        ['none', 'No incluida'],
                        ['whole', 'Toda la región'],
                        ['some', 'Algunas comunas'],
                      ] as const
                    ).map(([value, label]) => (
                      <label key={value} className="flex items-center gap-2">
                        <input
                          type="radio"
                          name={`area-${region.code}`}
                          value={value}
                          checked={mode === value}
                          onChange={() => setModes((current) => ({ ...current, [region.code]: value }))}
                        />
                        {label}
                      </label>
                    ))}
                  </div>
                  {mode === 'some' ? (
                    <div className="grid max-h-56 gap-1 overflow-y-auto rounded-md border p-2 sm:grid-cols-2 lg:grid-cols-3">
                      {list.map((comuna) => (
                        <div key={comuna.code} className="flex items-center gap-2 text-sm">
                          <Checkbox
                            id={`comuna-${comuna.code}`}
                            checked={selected.includes(comuna.code)}
                            onCheckedChange={(checked) => toggleComuna(comuna.code, checked === true)}
                          />
                          <Label htmlFor={`comuna-${comuna.code}`} className="font-normal">
                            {comuna.name}
                          </Label>
                        </div>
                      ))}
                    </div>
                  ) : null}
                </fieldset>
              )
            })}
          </div>
        </section>

        <section className="space-y-3" aria-labelledby="zone-rates-title">
          <div>
            <h2 id="zone-rates-title" className="font-semibold">
              Tarifas por peso
            </h2>
            <p className="text-sm text-muted-foreground">
              Se cobra la tarifa de menor límite que alcance para el peso del pedido. La última fila puede no tener
              límite de peso. Un precio 0 es despacho gratis.
            </p>
          </div>
          <FieldError id="zone-rates-error" message={fieldErrors.rates} />
          <div className="space-y-2">
            {rows.map((row, index) => {
              const maxError = fieldErrors[`rates.${index}.max_weight_grams`]
              const priceError = fieldErrors[`rates.${index}.price`]
              const last = index === rows.length - 1
              return (
                <div key={row.uid} className="grid gap-2 sm:grid-cols-[1fr_1fr_auto] sm:items-start">
                  <div className="space-y-1">
                    <Label htmlFor={`rate-max-${index}`}>Hasta (gramos)</Label>
                    <Input
                      id={`rate-max-${index}`}
                      inputMode="numeric"
                      className="font-mono"
                      value={row.unlimited ? '' : row.max}
                      disabled={row.unlimited}
                      onChange={(e) => setRow(index, { max: e.target.value })}
                      aria-invalid={maxError ? true : undefined}
                      aria-describedby={maxError ? `rate-max-error-${index}` : undefined}
                    />
                    {last ? (
                      <div className="flex items-center gap-2 text-sm">
                        <Checkbox
                          id={`rate-unlimited-${index}`}
                          checked={row.unlimited}
                          onCheckedChange={(checked) => setRow(index, { unlimited: checked === true })}
                        />
                        <Label htmlFor={`rate-unlimited-${index}`} className="font-normal">
                          Sin límite de peso
                        </Label>
                      </div>
                    ) : null}
                    <FieldError id={`rate-max-error-${index}`} message={maxError} />
                  </div>
                  <div className="space-y-1">
                    <Label htmlFor={`rate-price-${index}`}>Precio</Label>
                    <Input
                      id={`rate-price-${index}`}
                      inputMode="numeric"
                      className="font-mono"
                      value={row.price}
                      onChange={(e) => setRow(index, { price: e.target.value })}
                      aria-invalid={priceError ? true : undefined}
                      aria-describedby={priceError ? `rate-price-error-${index}` : undefined}
                    />
                    <FieldError id={`rate-price-error-${index}`} message={priceError} />
                  </div>
                  <div className="sm:pt-6">
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      disabled={rows.length === 1}
                      onClick={() => setRows((current) => current.filter((_, i) => i !== index))}
                      aria-label={`Quitar la tarifa ${index + 1}`}
                    >
                      <Trash2 className="size-4" aria-hidden />
                    </Button>
                  </div>
                </div>
              )
            })}
          </div>
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={rows.length >= MAX_RATES}
            onClick={addRow}
          >
            <Plus className="size-4" aria-hidden /> Agregar tarifa
          </Button>
        </section>

        <div className="flex gap-2">
          <Button type="submit" disabled={form.processing}>
            {editing ? 'Guardar zona' : 'Crear zona'}
          </Button>
          <Button asChild variant="outline">
            <Link href="/settings/shipping">Cancelar</Link>
          </Button>
        </div>
      </form>
    </>
  )
}

ZoneForm.layout = (page: ReactNode) => <SettingsLayout>{page}</SettingsLayout>
export default ZoneForm
