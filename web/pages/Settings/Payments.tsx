import { Head, router } from '@inertiajs/react'
import { CreditCard, FlaskConical, ShieldCheck } from 'lucide-react'
import type { FormEvent, ReactNode } from 'react'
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
                <ModeForm
                  gateway={gateway}
                  mode="test"
                  status={gateway.test}
                  locked={locked}
                  errors={errors}
                />
                <ModeForm
                  gateway={gateway}
                  mode="live"
                  status={gateway.live}
                  locked={locked}
                  errors={errors}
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
  errors,
}: {
  gateway: GatewayCard
  mode: 'test' | 'live'
  status: ModeStatus
  locked: boolean
  blocked?: boolean
  errors?: Record<string, string>
}) {
  const title = mode === 'test' ? 'Modo de prueba' : 'Modo real'
  const Icon = mode === 'test' ? FlaskConical : ShieldCheck
  const base = `/settings/payments/${gateway.id}/${mode}`
  return (
    <form
      className="space-y-3 rounded-lg border p-4"
      onSubmit={(event) => postForm(event, `${base}/credentials`)}
    >
      <div className="flex items-center gap-2">
        <Icon className="size-4 text-muted-foreground" aria-hidden />
        <h3 className="text-sm font-medium">{title}</h3>
        <StatusLine status={status} />
      </div>
      {blocked ? <p className="text-sm text-muted-foreground">{liveBlocked}</p> : null}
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
            defaultValue=""
            disabled={locked}
            aria-invalid={Boolean(errors?.[field.key])}
          />
          {errors?.[field.key] ? (
            <p className="text-sm text-destructive">{errors[field.key]}</p>
          ) : null}
        </div>
      ))}
      <div className="flex flex-wrap gap-2">
        <Button type="submit" size="sm" disabled={locked}>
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

function postForm(event: FormEvent<HTMLFormElement>, url: string) {
  event.preventDefault()
  router.post(url, new FormData(event.currentTarget))
}

PaymentsPage.layout = (page: ReactNode) => <SettingsLayout>{page}</SettingsLayout>
