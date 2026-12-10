import { Head, router, useForm } from '@inertiajs/react'
import { CreditCard, FlaskConical, ShieldCheck } from 'lucide-react'
import type { ReactNode } from 'react'
import { PageHeader } from '@/components/page-header'
import { FormSection } from '@/components/form-section'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import SettingsLayout from '@/layouts/SettingsLayout'
import type { PageProps } from '@/types'

type CredentialField = {
  key: string
  label: string
  secret: boolean
}

type ModeStatus = {
  configured: boolean
  enabled: boolean
  hint: string
}

type GatewayCard = {
  id: string
  label: string
  fields: CredentialField[]
  liveAvailable: boolean
  test: ModeStatus
  live: ModeStatus
}

type Props = PageProps<{
  gateways: GatewayCard[]
  secretsKeyConfigured: boolean
}>

const liveBlocked =
  'El modo real se podrá habilitar cuando esta pasarela esté verificada con una compra de prueba.'

function emptyCredentials(fields: CredentialField[]): Record<string, string> {
  const values: Record<string, string> = {}
  for (const field of fields) {
    values[field.key] = ''
  }
  return values
}

export default function PaymentsPage({ gateways, secretsKeyConfigured, errors }: Props) {
  const locked = !secretsKeyConfigured
  return (
    <>
      <Head title="Pagos" />
      <div className="mx-auto w-full max-w-5xl">
        <PageHeader
          title="Pagos"
          description="Claves de cada pasarela, en modo de prueba y modo real."
          icon={<CreditCard className="size-5" aria-hidden />}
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
        {gateways.length === 0 ? (
          <p className="text-sm text-muted-foreground">No hay pasarelas configurables.</p>
        ) : (
          <div className="divide-y">
            {gateways.map((gateway) => (
              <FormSection
                key={gateway.id}
                icon={CreditCard}
                title={gateway.label}
                description="Las claves se reemplazan completas al guardar. El navegador no las vuelve a mostrar."
              >
                <ModeForm gateway={gateway} mode="test" status={gateway.test} locked={locked} />
                <ModeForm
                  gateway={gateway}
                  mode="live"
                  status={gateway.live}
                  locked={locked}
                  blocked={!gateway.liveAvailable}
                />
              </FormSection>
            ))}
          </div>
        )}
      </div>
    </>
  )
}

function ModeForm({
  gateway,
  mode,
  status,
  locked,
  blocked,
}: {
  gateway: GatewayCard
  mode: 'test' | 'live'
  status: ModeStatus
  locked: boolean
  blocked?: boolean
}) {
  const title = mode === 'test' ? 'Modo de prueba' : 'Modo real'
  const Icon = mode === 'test' ? FlaskConical : ShieldCheck
  const base = `/settings/payments/${gateway.id}/${mode}`
  const form = useForm(emptyCredentials(gateway.fields))

  return (
    <form
      className="space-y-3 rounded-lg border p-4"
      onSubmit={(event) => {
        event.preventDefault()
        form.post(`${base}/credentials`, {
          preserveScroll: true,
          onSuccess: () => form.reset(),
        })
      }}
    >
      <div className="flex items-center gap-2">
        <Icon className="size-4 text-muted-foreground" aria-hidden />
        <h3 className="text-sm font-medium">{title}</h3>
        <StatusLine status={status} />
      </div>
      {blocked ? <p className="text-sm text-muted-foreground">{liveBlocked}</p> : null}
      {form.errors.form ? <p className="text-sm text-destructive">{form.errors.form}</p> : null}
      {gateway.fields.map((field) => (
        <div key={field.key} className="space-y-1">
          <label className="text-sm font-medium" htmlFor={`${gateway.id}-${mode}-${field.key}`}>
            {field.label}
          </label>
          <Input
            id={`${gateway.id}-${mode}-${field.key}`}
            name={field.key}
            type={field.secret ? 'password' : 'text'}
            autoComplete="off"
            value={form.data[field.key] ?? ''}
            disabled={locked || form.processing}
            aria-invalid={Boolean(form.errors[field.key])}
            onChange={(event) => form.setData(field.key, event.target.value)}
          />
          {form.errors[field.key] ? (
            <p className="text-sm text-destructive">{form.errors[field.key]}</p>
          ) : null}
        </div>
      ))}
      <div className="flex flex-wrap gap-2">
        <Button type="submit" size="sm" disabled={locked || form.processing}>
          Guardar credenciales
        </Button>
        {status.enabled ? (
          <Button
            type="button"
            size="sm"
            variant="outline"
            disabled={locked}
            onClick={() => router.post(`${base}/disable`)}
          >
            Deshabilitar
          </Button>
        ) : null}
        {!status.enabled && !(mode === 'live' && blocked) ? (
          <Button
            type="button"
            size="sm"
            variant="outline"
            disabled={locked || !status.configured}
            onClick={() => router.post(`${base}/enable`)}
          >
            Habilitar
          </Button>
        ) : null}
      </div>
    </form>
  )
}

function StatusLine({ status }: { status: ModeStatus }) {
  if (!status.configured) {
    return <span className="text-sm text-muted-foreground">Sin credenciales</span>
  }
  const state = status.enabled ? 'Habilitada' : 'Deshabilitada'
  const hint = status.hint ? ` · ${status.hint}` : ''
  return (
    <span className="text-sm text-muted-foreground">
      Configurado · {state}
      {hint}
    </span>
  )
}

PaymentsPage.layout = (page: ReactNode) => <SettingsLayout>{page}</SettingsLayout>
