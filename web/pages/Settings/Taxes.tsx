import { Head, router } from '@inertiajs/react'
import { zodResolver } from '@hookform/resolvers/zod'
import { Percent, Plus, Trash2 } from 'lucide-react'
import SettingsLayout from '@/layouts/SettingsLayout'
import { PageHeader } from '@/components/page-header'
import { GeneralTabs } from '@/components/settings/general-tabs'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { FormSection } from '@/components/form-section'
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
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
import { useInertiaRHF } from '@/lib/inertia-form'
import { taxRateSchema } from '@/lib/schemas/org'
import type { OrgSettingsDTO, PageProps, TaxRateDTO, ViewerRoleDTO } from '@/types'

type Props = PageProps<{
  org: OrgSettingsDTO
  viewer: ViewerRoleDTO
  taxRates: TaxRateDTO[]
}>

type TaxRateFormProps = {
  rate?: TaxRateDTO
}

function TaxRateForm({ rate }: TaxRateFormProps) {
  const isNew = rate == null
  const { inertia, rhf, submit } = useInertiaRHF({
    inertiaDefaults: {
      id: rate?.id ?? '',
      name: rate?.name ?? '',
      percent: rate != null ? rate.percent : 19,
      is_default: rate?.isDefault ?? false,
    },
    rhf: { resolver: zodResolver(taxRateSchema) },
  })

  return (
    <Form {...rhf}>
      <form
        className={`flex flex-wrap items-end gap-3 rounded-lg border p-4 ${isNew ? 'border-dashed' : ''}`}
        onSubmit={submit('post', '/settings/taxes', {
          preserveScroll: true,
          resetOnSuccess: !isNew,
          onSuccess: () => {
            if (isNew) {
              rhf.reset({ id: '', name: '', percent: 19, is_default: false })
            }
          },
        })}
      >
        <FormField
          control={rhf.control}
          name="name"
          render={({ field }) => (
            <FormItem>
              <FormLabel>
                {isNew ? 'Nueva tasa' : 'Nombre'} <span className="text-destructive">*</span>
              </FormLabel>
              <FormControl>
                <Input placeholder={isNew ? 'Tax' : undefined} disabled={inertia.processing} {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
        <FormField
          control={rhf.control}
          name="percent"
          render={({ field }) => (
            <FormItem>
              <FormLabel>
                Porcentaje <span className="text-destructive">*</span>
              </FormLabel>
              <FormControl>
                <Input
                  type="number"
                  step="0.01"
                  min={0}
                  max={100}
                  className="font-mono"
                  disabled={inertia.processing}
                  {...field}
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
        <FormField
          control={rhf.control}
          name="is_default"
          render={({ field }) => (
            <label className="flex items-center gap-2 pb-2 text-sm">
              <Switch
                checked={field.value}
                onCheckedChange={field.onChange}
                disabled={inertia.processing}
              />
              Predeterminada
            </label>
          )}
        />
        <Button type="submit" disabled={inertia.processing}>
          {isNew ? (
            <>
              <Plus className="size-4" /> {inertia.processing ? 'Agregando...' : 'Agregar'}
            </>
          ) : inertia.processing ? (
            'Guardando...'
          ) : (
            'Guardar'
          )}
        </Button>
        {!isNew && rate && (
          <AlertDialog>
            <AlertDialogTrigger asChild>
              <Button type="button" variant="ghost" size="icon" disabled={inertia.processing}>
                <Trash2 className="size-4" />
              </Button>
            </AlertDialogTrigger>
            <AlertDialogContent>
              <AlertDialogHeader>
                <AlertDialogTitle>Eliminar tasa de impuesto</AlertDialogTitle>
                <AlertDialogDescription>
                  ¿Eliminar «{rate.name} ({rate.percent}%)»? Esta acción no se puede deshacer.
                </AlertDialogDescription>
              </AlertDialogHeader>
              <AlertDialogFooter>
                <AlertDialogCancel>Cancelar</AlertDialogCancel>
                <AlertDialogAction
                  onClick={() => router.post('/settings/taxes/delete', { id: rate.id })}
                  className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
                >
                  Eliminar
                </AlertDialogAction>
              </AlertDialogFooter>
            </AlertDialogContent>
          </AlertDialog>
        )}
      </form>
    </Form>
  )
}

function Taxes({ taxRates }: Props) {
  const list = taxRates ?? []

  return (
    <>
      <Head title="Configuración — Impuestos" />
      <PageHeader
        title="Configuración"
        description="Datos generales e impuestos del espacio de trabajo"
      />
      <GeneralTabs />
      <div className="max-w-5xl divide-y">
        <FormSection
          icon={Percent}
          title="Tasas de impuesto"
          description="La primera tasa configurada queda como impuesto por defecto."
        >
          {list.length === 0 ? (
            <p className="rounded-lg border border-dashed p-6 text-center text-sm text-muted-foreground">
              No hay tasas de impuesto configuradas. Agrega una abajo.
            </p>
          ) : null}
          {list.map((tr) => (
            <TaxRateForm key={tr.id} rate={tr} />
          ))}
          <TaxRateForm />
        </FormSection>
      </div>
    </>
  )
}

Taxes.layout = (page: React.ReactNode) => <SettingsLayout>{page}</SettingsLayout>
export default Taxes
