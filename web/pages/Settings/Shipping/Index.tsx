import { useState, type FormEvent, type ReactNode } from 'react'
import { Head, Link, router } from '@inertiajs/react'
import { MapPinned, Plus, Truck } from 'lucide-react'
import SettingsLayout from '@/layouts/SettingsLayout'
import { PageHeader } from '@/components/page-header'
import { FormSection } from '@/components/form-section'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import {
  areaSummary,
  rateSummary,
  type ShippingMode,
  type ShippingZoneListDTO,
} from '@/lib/shipping'
import { tableDataRowClassName, tableHeaderRowClassName } from '@/lib/table-styles'
import type { PageProps } from '@/types'

type Props = PageProps<{ mode: ShippingMode; zones: ShippingZoneListDTO[] }>

function FieldError({ id, message }: { id: string; message?: string }) {
  if (!message) return null
  return (
    <p id={id} role="alert" className="text-sm text-destructive">
      {message}
    </p>
  )
}

function ShippingIndex({ mode, zones, errors }: Props) {
  const list = zones ?? []
  const [chosen, setChosen] = useState<ShippingMode>(mode)
  const [saving, setSaving] = useState(false)
  const [removing, setRemoving] = useState<ShippingZoneListDTO | null>(null)
  const fieldErrors = (errors ?? {}) as Record<string, string | undefined>

  function saveMode(e: FormEvent) {
    e.preventDefault()
    router.post(
      '/settings/shipping/mode',
      { mode: chosen },
      { preserveScroll: true, onStart: () => setSaving(true), onFinish: () => setSaving(false) },
    )
  }

  return (
    <>
      <Head title="Configuración — Despacho" />
      <PageHeader
        title="Despacho"
        description="Cuánto cuesta el despacho a domicilio: un costo fijo para todo Chile o una tarifa por zona y peso."
      />

      <div className="max-w-5xl divide-y">
        <FormSection
          icon={Truck}
          title="Modo de despacho"
          description="El cambio vale para los pedidos nuevos; los que ya existen no se tocan."
        >
          <form onSubmit={saveMode} className="space-y-3" noValidate>
            <fieldset className="space-y-2">
              <legend className="sr-only">Modo de despacho</legend>
              <label className="flex items-start gap-2 text-sm">
                <input
                  type="radio"
                  name="mode"
                  value="flat"
                  className="mt-1"
                  checked={chosen === 'flat'}
                  onChange={() => setChosen('flat')}
                />
                <span>
                  Costo fijo para todo Chile
                  <span className="block text-muted-foreground">
                    Se usa el costo de despacho de Configuración → Tienda.
                  </span>
                </span>
              </label>
              <label className="flex items-start gap-2 text-sm">
                <input
                  type="radio"
                  name="mode"
                  value="zones"
                  className="mt-1"
                  checked={chosen === 'zones'}
                  onChange={() => setChosen('zones')}
                />
                <span>
                  Por zonas
                  <span className="block text-muted-foreground">
                    El costo depende de la comuna del comprador y del peso del pedido.
                  </span>
                </span>
              </label>
            </fieldset>
            <FieldError id="shipping-mode-error" message={fieldErrors.mode} />
            <Button type="submit" disabled={saving || chosen === mode}>
              Guardar modo
            </Button>
          </form>
        </FormSection>

        <FormSection
          icon={MapPinned}
          title="Zonas"
          description="Cada comuna o región pertenece a una sola zona. Una comuna sin zona no tiene despacho."
        >
          <div className="flex justify-end">
            <Button asChild>
              <Link href="/settings/shipping/zones/new">
                <Plus className="size-4" aria-hidden /> Nueva zona
              </Link>
            </Button>
          </div>
          <FieldError id="shipping-zone-error" message={fieldErrors.zone} />
          {list.length === 0 ? (
            <div className="rounded-lg border p-6">
              <MapPinned className="mb-3 size-5 text-muted-foreground" aria-hidden />
              <p className="text-sm">Aún no tienes zonas. Crea la primera para poder activar el despacho por zonas.</p>
            </div>
          ) : (
            <div className="overflow-x-auto rounded-lg border">
              <table className="w-full text-sm">
                <thead>
                  <tr className={tableHeaderRowClassName}>
                    <th className="px-3 py-2 text-left font-medium">Zona</th>
                    <th className="px-3 py-2 text-left font-medium">Cubre</th>
                    <th className="px-3 py-2 text-left font-medium">Tarifas</th>
                    <th className="px-3 py-2 text-right font-medium">Acciones</th>
                  </tr>
                </thead>
                <tbody>
                  {list.map((zone) => (
                    <tr key={zone.id} className={tableDataRowClassName}>
                      <td className="px-3 py-2 font-medium">{zone.name}</td>
                      <td className="px-3 py-2">
                        <ul className="space-y-0.5">
                          {zone.areas.map((area) => (
                            <li key={area.region}>{areaSummary(area)}</li>
                          ))}
                        </ul>
                      </td>
                      <td className="px-3 py-2 text-muted-foreground">{rateSummary(zone.rates)}</td>
                      <td className="px-3 py-2">
                        <div className="flex justify-end gap-2">
                          <Button asChild variant="outline" size="sm">
                            <Link href={`/settings/shipping/zones/${zone.id}/edit`}>Editar</Link>
                          </Button>
                          <Button type="button" variant="outline" size="sm" onClick={() => setRemoving(zone)}>
                            Eliminar
                          </Button>
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </FormSection>
      </div>

      <AlertDialog open={removing !== null} onOpenChange={(open) => !open && setRemoving(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Eliminar la zona {removing?.name}</AlertDialogTitle>
            <AlertDialogDescription>
              Las comunas de esta zona quedarán sin despacho. Los pedidos ya creados conservan su nombre de zona y su
              costo de envío.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => {
                if (removing) router.post(`/settings/shipping/zones/${removing.id}/delete`, {}, { preserveScroll: true })
                setRemoving(null)
              }}
            >
              Eliminar zona
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  )
}

ShippingIndex.layout = (page: ReactNode) => <SettingsLayout>{page}</SettingsLayout>
export default ShippingIndex
