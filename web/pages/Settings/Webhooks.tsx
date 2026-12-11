import { Head, router, useForm } from '@inertiajs/react'
import { Copy, Webhook } from 'lucide-react'
import type { ReactNode } from 'react'
import { FormSection } from '@/components/form-section'
import { PageHeader } from '@/components/page-header'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import SettingsLayout from '@/layouts/SettingsLayout'
import { formatQuotationDateTime } from '@/lib/format-datetime'
import { webhookModeLabel } from '@/lib/webhooks'
import type { PageProps } from '@/types'

type EndpointCard = {
  mode: 'test' | 'live' | string
  url: string
  enabled: boolean
  configured: boolean
}

type DeliveryRow = {
  id: string
  createdAt: string
  type: string
  orderId?: string
  orderNumber?: number
  livemode: boolean
  status: string
  statusLabel: string
  attempts: number
  lastError: string
  canRetry: boolean
}

type TestResult = {
  mode: string
  message: string
}

type Props = PageProps<{
  test: EndpointCard
  live: EndpointCard
  deliveries: DeliveryRow[]
  secretsKeyConfigured: boolean
  allowPrivateHosts: boolean
  revealedSecret?: string
  revealedMode?: string
  testResult?: TestResult
}>

export default function WebhooksPage({
  test,
  live,
  deliveries,
  secretsKeyConfigured,
  revealedSecret,
  revealedMode,
  testResult,
  errors,
}: Props) {
  const locked = !secretsKeyConfigured
  return (
    <>
      <Head title="Webhooks" />
      <div className="mx-auto w-full max-w-5xl">
        <PageHeader
          title="Webhooks"
          description="Avisos firmados a tu sistema cuando un pedido se paga."
          icon={<Webhook className="size-5" aria-hidden />}
        />
        {locked ? (
          <p role="alert" className="mb-6 text-sm text-destructive">
            Falta configurar OPENCARRITO_SECRETS_KEY en el servidor.
          </p>
        ) : null}
        {errors?.form ? (
          <p role="alert" className="mb-6 text-sm text-destructive">
            {errors.form}
          </p>
        ) : null}
        {revealedSecret ? (
          <div
            role="status"
            className="mb-6 space-y-2 rounded-lg border border-amber-300 bg-amber-50 p-4 text-sm"
          >
            <p className="font-medium">
              Secreto del modo {revealedMode === 'live' ? 'real' : 'de prueba'}
            </p>
            <p>No lo volveremos a mostrar. Cópialo ahora y guárdalo en tu servidor.</p>
            <div className="flex flex-wrap items-center gap-2">
              <code className="break-all rounded bg-white px-2 py-1 font-mono text-xs">
                {revealedSecret}
              </code>
              <Button
                type="button"
                size="sm"
                variant="outline"
                onClick={() => void navigator.clipboard.writeText(revealedSecret)}
              >
                <Copy className="mr-1 size-3.5" aria-hidden />
                Copiar
              </Button>
            </div>
          </div>
        ) : null}
        {testResult ? (
          <p role="status" className="mb-6 text-sm">
            {testResult.message}
          </p>
        ) : null}
        <div className="divide-y">
          <ModeSection endpoint={test} locked={locked} />
          <ModeSection endpoint={live} locked={locked} />
          <FormSection
            icon={Webhook}
            title="Entregas recientes"
            description="Las últimas 25 entregas de ambos modos."
          >
            {deliveries.length === 0 ? (
              <p className="text-sm text-muted-foreground">
                Todavía no hay entregas. Aparecerán aquí cuando un pedido pagado
                dispare un webhook o envíes un evento de prueba (el de prueba no
                queda en esta lista).
              </p>
            ) : (
              <div className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                  <thead>
                    <tr className="border-b text-muted-foreground">
                      <th className="py-2 pr-3 font-medium">Fecha</th>
                      <th className="py-2 pr-3 font-medium">Tipo</th>
                      <th className="py-2 pr-3 font-medium">Pedido</th>
                      <th className="py-2 pr-3 font-medium">Modo</th>
                      <th className="py-2 pr-3 font-medium">Estado</th>
                      <th className="py-2 pr-3 font-medium">Intentos</th>
                      <th className="py-2 pr-3 font-medium">Error</th>
                      <th className="py-2 font-medium" />
                    </tr>
                  </thead>
                  <tbody>
                    {deliveries.map((row) => (
                      <tr key={row.id} className="border-b last:border-0">
                        <td className="py-2 pr-3 whitespace-nowrap">
                          {formatQuotationDateTime(row.createdAt)}
                        </td>
                        <td className="py-2 pr-3 font-mono text-xs">{row.type}</td>
                        <td className="py-2 pr-3">
                          {row.orderId ? (
                            <a className="underline" href={`/orders/${row.orderId}`}>
                              #{row.orderNumber || '—'}
                            </a>
                          ) : (
                            '—'
                          )}
                        </td>
                        <td className="py-2 pr-3">{webhookModeLabel(row.livemode)}</td>
                        <td className="py-2 pr-3">{row.statusLabel}</td>
                        <td className="py-2 pr-3">{row.attempts}</td>
                        <td className="py-2 pr-3 text-muted-foreground">{row.lastError || '—'}</td>
                        <td className="py-2">
                          {row.canRetry ? (
                            <Button
                              type="button"
                              size="sm"
                              variant="outline"
                              onClick={() =>
                                router.post(`/settings/webhooks/deliveries/${row.id}/retry`)
                              }
                            >
                              Reenviar
                            </Button>
                          ) : null}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </FormSection>
        </div>
      </div>
    </>
  )
}

function ModeSection({ endpoint, locked }: { endpoint: EndpointCard; locked: boolean }) {
  const mode = endpoint.mode === 'live' ? 'live' : 'test'
  const title = mode === 'test' ? 'Modo de prueba' : 'Modo real'
  const form = useForm({
    url: endpoint.url ?? '',
    enabled: endpoint.enabled ? 'true' : 'false',
  })
  const base = `/settings/webhooks/${mode}`

  return (
    <FormSection
      icon={Webhook}
      title={title}
      description="La dirección recibe todos los eventos. El secreto se muestra una sola vez."
    >
      <form
        className="space-y-3"
        onSubmit={(event) => {
          event.preventDefault()
          form.post(base, { preserveScroll: true })
        }}
      >
        <div className="space-y-1">
          <label className="text-sm font-medium" htmlFor={`webhook-url-${mode}`}>
            Dirección
          </label>
          <Input
            id={`webhook-url-${mode}`}
            name="url"
            type="url"
            autoComplete="off"
            placeholder="https://tu-tienda.cl/hooks/opencarrito"
            value={form.data.url}
            disabled={locked || form.processing}
            aria-invalid={Boolean(form.errors.url)}
            onChange={(event) => form.setData('url', event.target.value)}
          />
          {form.errors.url ? <p className="text-sm text-destructive">{form.errors.url}</p> : null}
        </div>
        <label className="flex items-center gap-2 text-sm">
          <input
            type="checkbox"
            name="enabled"
            checked={form.data.enabled === 'true'}
            disabled={locked || form.processing}
            onChange={(event) => form.setData('enabled', event.target.checked ? 'true' : 'false')}
          />
          Habilitado
        </label>
        <div className="flex flex-wrap gap-2">
          <Button type="submit" size="sm" disabled={locked || form.processing}>
            Guardar
          </Button>
          {endpoint.configured ? (
            <>
              <Button
                type="button"
                size="sm"
                variant="outline"
                disabled={locked}
                onClick={() => {
                  if (
                    !window.confirm(
                      'Las entregas firmadas con el secreto anterior dejarán de verificarse en tu servidor',
                    )
                  ) {
                    return
                  }
                  router.post(`${base}/secret`)
                }}
              >
                Regenerar secreto
              </Button>
              <Button
                type="button"
                size="sm"
                variant="outline"
                disabled={locked}
                onClick={() => router.post(`${base}/test`)}
              >
                Enviar evento de prueba
              </Button>
            </>
          ) : null}
        </div>
      </form>
    </FormSection>
  )
}

WebhooksPage.layout = (page: ReactNode) => <SettingsLayout>{page}</SettingsLayout>
