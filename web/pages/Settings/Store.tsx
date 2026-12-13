import { Head, router, useForm } from '@inertiajs/react'
import { Copy, FileText, Globe, KeyRound, Store, Truck } from 'lucide-react'
import { useState } from 'react'
import type { ReactNode } from 'react'
import SettingsLayout from '@/layouts/SettingsLayout'
import { PageHeader } from '@/components/page-header'
import { FormActionsBar, FormSection, OptionalMark } from '@/components/form-section'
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
import { Checkbox } from '@/components/ui/checkbox'
import { Form, FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { useInertiaRHF } from '@/lib/inertia-form'
import { INVOICE_OPTION_LABEL, INVOICE_OPTION_NOTE, installSnippet } from '@/lib/store-settings'
import type { PageProps } from '@/types'

type StoreSettings = {
  publicName: string
  notificationEmail: string
  deliveryEnabled: boolean
  shippingFlatCost: number
  pickupEnabled: boolean
  pickupInstructions: string
  invoiceEnabled: boolean
}

type Props = PageProps<{
  store: StoreSettings
  domains: { id: string; host: string }[]
  keys: { test: string; live: string }
  apiUrl: string
  widgetUrl: string
}>

type StoreForm = {
  public_name: string
  notification_email: string
  delivery_enabled: boolean
  shipping_flat_cost: string
  pickup_enabled: boolean
  pickup_instructions: string
  invoice_enabled: boolean
}

const SETTINGS_URL = '/settings/store'

function CopyButton({ value }: { value: string }) {
  const [copied, setCopied] = useState(false)
  return (
    <Button
      type="button"
      variant="outline"
      size="sm"
      onClick={() => {
        void navigator.clipboard.writeText(value).then(() => {
          setCopied(true)
          window.setTimeout(() => setCopied(false), 2000)
        })
      }}
    >
      <Copy className="size-4" />
      {copied ? 'Copiado' : 'Copiar'}
    </Button>
  )
}

function StoreSettingsPage({ store, domains, keys, apiUrl, widgetUrl, errors }: Props) {
  const { rhf, submit } = useInertiaRHF<StoreForm>({
    inertiaDefaults: {
      public_name: store.publicName,
      notification_email: store.notificationEmail,
      delivery_enabled: store.deliveryEnabled,
      shipping_flat_cost: String(store.shippingFlatCost),
      pickup_enabled: store.pickupEnabled,
      pickup_instructions: store.pickupInstructions,
      invoice_enabled: store.invoiceEnabled,
    },
    serverErrors: errors,
  })
  const domainForm = useForm({ host: '' })
  const [rotate, setRotate] = useState<'test' | 'live' | null>(null)
  const snippet = installSnippet(keys.test, apiUrl)

  return (
    <>
      <Head title="Configuración — Tienda" />
      <PageHeader title="Tienda" description="Cómo se presenta tu comercio en el checkout." />

      <Form {...rhf}>
        <form onSubmit={submit('post', SETTINGS_URL, { preserveScroll: true })}>
          <div className="max-w-5xl divide-y">
            <FormSection
              icon={Store}
              title="Datos"
              description="El nombre que ve el comprador y el correo donde llegan los avisos."
            >
              <FormField
                control={rhf.control}
                name="public_name"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>
                      Nombre público <span className="text-destructive">*</span>
                    </FormLabel>
                    <FormControl>
                      <Input autoComplete="organization" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={rhf.control}
                name="notification_email"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>
                      Correo de avisos
                      <OptionalMark />
                    </FormLabel>
                    <FormControl>
                      <Input type="email" autoComplete="email" placeholder="ventas@tu-tienda.cl" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </FormSection>

            <FormSection
              icon={Truck}
              title="Entrega"
              description="Al menos un método tiene que quedar habilitado. El costo de despacho es un entero en pesos."
            >
              <FormField
                control={rhf.control}
                name="delivery_enabled"
                render={({ field }) => (
                  <FormItem className="flex items-center gap-2 space-y-0">
                    <FormControl>
                      <Checkbox
                        checked={field.value}
                        onCheckedChange={(checked) => field.onChange(checked === true)}
                      />
                    </FormControl>
                    <FormLabel>Despacho a domicilio</FormLabel>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={rhf.control}
                name="shipping_flat_cost"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Costo de despacho</FormLabel>
                    <FormControl>
                      <Input inputMode="numeric" placeholder="3990" aria-describedby="shipping-flat-note" {...field} />
                    </FormControl>
                    <p id="shipping-flat-note" className="text-sm text-muted-foreground">
                      Solo se usa con el modo de costo fijo. Con despacho por zonas, el costo sale de las tarifas de
                      cada zona (Configuración → Despacho).
                    </p>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={rhf.control}
                name="pickup_enabled"
                render={({ field }) => (
                  <FormItem className="flex items-center gap-2 space-y-0">
                    <FormControl>
                      <Checkbox
                        checked={field.value}
                        onCheckedChange={(checked) => field.onChange(checked === true)}
                      />
                    </FormControl>
                    <FormLabel>Retiro en tienda</FormLabel>
                  </FormItem>
                )}
              />
              <FormField
                control={rhf.control}
                name="pickup_instructions"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>
                      Instrucciones de retiro
                      <OptionalMark />
                    </FormLabel>
                    <FormControl>
                      <Textarea rows={3} placeholder="Lunes a viernes de 10 a 18" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </FormSection>

            <FormSection icon={FileText} title="Factura" description={INVOICE_OPTION_NOTE}>
              <FormField
                control={rhf.control}
                name="invoice_enabled"
                render={({ field }) => (
                  <FormItem className="flex items-center gap-2 space-y-0">
                    <FormControl>
                      <Checkbox
                        checked={field.value}
                        onCheckedChange={(checked) => field.onChange(checked === true)}
                      />
                    </FormControl>
                    <FormLabel>{INVOICE_OPTION_LABEL}</FormLabel>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </FormSection>
          </div>
          <FormActionsBar>
            <Button type="submit">Guardar</Button>
          </FormActionsBar>
        </form>
      </Form>

      <div className="max-w-5xl divide-y">
        <FormSection
          icon={Globe}
          title="Dominios"
          description="Sitios desde los que el widget puede llamar a la tienda. Se guardan sin www ni puerto."
        >
          <form
            className="flex flex-col gap-2 sm:flex-row"
            onSubmit={(event) => {
              event.preventDefault()
              domainForm.post(`${SETTINGS_URL}/domains`, { preserveScroll: true })
            }}
          >
            <Input
              name="host"
              value={domainForm.data.host}
              placeholder="https://www.tu-tienda.cl"
              onChange={(event) => domainForm.setData('host', event.target.value)}
              aria-invalid={Boolean(domainForm.errors.host || errors?.host)}
            />
            <Button type="submit" variant="secondary" disabled={domainForm.processing}>
              Agregar
            </Button>
          </form>
          {domainForm.errors.host || errors?.host ? (
            <p className="text-sm text-destructive">{domainForm.errors.host || errors?.host}</p>
          ) : null}
          {domains.length === 0 ? (
            <p className="text-sm text-muted-foreground">Todavía no hay dominios. En modo de prueba, localhost igual funciona.</p>
          ) : (
            <ul className="divide-y rounded-lg border">
              {domains.map((domain) => (
                <li key={domain.id} className="flex items-center justify-between gap-3 px-3 py-2">
                  <span className="font-mono text-sm">{domain.host}</span>
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    onClick={() => router.post(`${SETTINGS_URL}/domains/${domain.id}/delete`, {}, { preserveScroll: true })}
                  >
                    Eliminar
                  </Button>
                </li>
              ))}
            </ul>
          )}
        </FormSection>

        <FormSection
          icon={KeyRound}
          title="Instalación"
          description="Pega este fragmento en tu sitio. La clave de prueba acepta localhost; la real, solo los dominios de arriba."
        >
          <KeyRow label="Clave de prueba" value={keys.test} onRotate={() => setRotate('test')} />
          <KeyRow label="Clave real" value={keys.live} onRotate={() => setRotate('live')} />
          <div className="space-y-2">
            <div className="flex items-center justify-between gap-2">
              <p className="text-sm font-medium">Fragmento</p>
              <CopyButton value={snippet} />
            </div>
            <pre className="overflow-x-auto rounded-lg border bg-muted/40 p-3 text-xs">{snippet}</pre>
            <p className="text-xs text-muted-foreground">
              El script del widget se sirve en <span className="font-mono">{widgetUrl}</span>. El fragmento usa la clave de
              prueba.
            </p>
          </div>
        </FormSection>
      </div>

      <AlertDialog open={rotate != null} onOpenChange={(open) => (!open ? setRotate(null) : undefined)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Rotar clave {rotate === 'live' ? 'real' : 'de prueba'}</AlertDialogTitle>
            <AlertDialogDescription>
              La clave actual deja de funcionar de inmediato. Hay que actualizar el fragmento en el sitio.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => {
                if (rotate) {
                  router.post(`${SETTINGS_URL}/keys/${rotate}/rotate`, {}, { preserveScroll: true })
                }
                setRotate(null)
              }}
            >
              Rotar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  )
}

function KeyRow({ label, value, onRotate }: { label: string; value: string; onRotate: () => void }) {
  return (
    <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
      <div className="min-w-0 flex-1">
        <p className="text-sm font-medium">{label}</p>
        <p className="truncate font-mono text-sm text-muted-foreground">{value}</p>
      </div>
      <div className="flex gap-2">
        <CopyButton value={value} />
        <Button type="button" variant="outline" size="sm" onClick={onRotate}>
          Rotar
        </Button>
      </div>
    </div>
  )
}

StoreSettingsPage.layout = (page: ReactNode) => <SettingsLayout>{page}</SettingsLayout>
export default StoreSettingsPage
