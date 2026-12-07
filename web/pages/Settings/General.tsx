import { Head, Link } from '@inertiajs/react'
import { zodResolver } from '@hookform/resolvers/zod'
import { Building2, Coins, Receipt, Tags } from 'lucide-react'
import SettingsLayout from '@/layouts/SettingsLayout'
import { PageHeader } from '@/components/page-header'
import { GeneralTabs } from '@/components/settings/general-tabs'
import { Button } from '@/components/ui/button'
import { Form, FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { FormActionsBar, FormSection, OptionalMark } from '@/components/form-section'
import { IndustryRadioGroup } from '@/components/industry-radio-group'
import { OrgLogoUpload } from '@/components/settings/org-logo-upload'
import { useInertiaRHF } from '@/lib/inertia-form'
import { decimalPlaces, formatMoney } from '@/lib/money'
import { DEFAULT_INDUSTRY, orgSettingsSchema, type IndustryCode } from '@/lib/schemas/org'
import type { IndustryOption, OrgSettingsDTO, PageProps, ViewerRoleDTO } from '@/types'

type Props = PageProps<{
  org: OrgSettingsDTO
  viewer: ViewerRoleDTO
  industries: IndustryOption[]
  logoUrl?: string
}>

const CURRENCY_LABELS: Record<string, string> = {
  USD: 'Dólar estadounidense (USD)',
  EUR: 'Euro (EUR)',
  CLP: 'Peso chileno (CLP)',
}

const INDUSTRY_LABEL_ID = 'settings-industry-label'

function General({ org, industries, logoUrl, errors }: Props) {
  const { inertia, rhf, submit } = useInertiaRHF({
    inertiaDefaults: {
      name: org.name,
      legal_name: org.legalName ?? '',
      industry_code: (org.industryCode || DEFAULT_INDUSTRY) as IndustryCode,
      trade_name: org.tradeName ?? '',
      address_line1: org.addressLine1 ?? '',
      city: org.city ?? '',
      province: org.province ?? '',
      email: org.email ?? '',
      phone: org.phone ?? '',
    },
    rhf: { resolver: zodResolver(orgSettingsSchema) },
    serverErrors: errors,
  })

  const currency = org.currency || 'USD'
  const currencyLabel = CURRENCY_LABELS[currency] ?? currency

  return (
    <>
      <Head title="Configuración — General" />
      <PageHeader
        title="Configuración"
        description="Datos generales e impuestos del espacio de trabajo"
      />
      <GeneralTabs />
      <Form {...rhf}>
        <form onSubmit={submit('post', '/settings/general', { preserveScroll: true })}>
          <div className="max-w-5xl divide-y">
            <FormSection
              icon={Building2}
              title="Espacio de trabajo"
              description="Nombre con el que se identifica tu organización."
            >
              <div className="grid gap-4 md:grid-cols-2">
                <FormField
                  control={rhf.control}
                  name="name"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>
                        Nombre del espacio <span className="text-destructive">*</span>
                      </FormLabel>
                      <FormControl>
                        <Input placeholder="Ej. Taller López" autoComplete="organization" {...field} />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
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
                        <Input placeholder="Ej. Servicios López SpA" {...field} />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>
              <OrgLogoUpload logoUrl={logoUrl} />
            </FormSection>

            <FormSection
              icon={Tags}
              title="Rubro"
              description="Define el vocabulario de la aplicación: cómo se llama lo que atiendes (clientes, pacientes, estudiantes…)."
            >
              <FormField
                control={rhf.control}
                name="industry_code"
                render={({ field, fieldState }) => (
                  <FormItem>
                    <FormLabel id={INDUSTRY_LABEL_ID} htmlFor={undefined}>
                      Rubro de la organización <span className="text-destructive">*</span>
                    </FormLabel>
                    <IndustryRadioGroup
                      industries={industries}
                      value={field.value}
                      onValueChange={field.onChange}
                      labelId={INDUSTRY_LABEL_ID}
                      name={field.name}
                      invalid={!!fieldState.error}
                    />
                    <FormMessage />
                  </FormItem>
                )}
              />
              <p className="text-xs text-muted-foreground">
                Solo cambia los textos; tus datos y rutas siguen igual. El cambio queda en el registro de
                auditoría.
              </p>
            </FormSection>

            <FormSection
              icon={Receipt}
              title="Identidad"
              description="Nombre comercial y datos de contacto de la organización."
            >
              <div className="grid gap-4 md:grid-cols-2">
                <FormField
                  control={rhf.control}
                  name="trade_name"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>
                        Nombre comercial
                        <OptionalMark />
                      </FormLabel>
                      <FormControl>
                        <Input placeholder="Ej. Taller López" {...field} />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={rhf.control}
                  name="address_line1"
                  render={({ field }) => (
                    <FormItem className="md:col-span-2">
                      <FormLabel>
                        Dirección
                        <OptionalMark />
                      </FormLabel>
                      <FormControl>
                        <Input placeholder="Ej. Av. Providencia 1234, Of. 5" {...field} />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={rhf.control}
                  name="city"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>
                        Ciudad / Comuna
                        <OptionalMark />
                      </FormLabel>
                      <FormControl>
                        <Input placeholder="Ej. Santiago" {...field} />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={rhf.control}
                  name="province"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>
                        Región
                        <OptionalMark />
                      </FormLabel>
                      <FormControl>
                        <Input placeholder="Ej. Metropolitana" {...field} />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={rhf.control}
                  name="email"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>
                        Correo
                        <OptionalMark />
                      </FormLabel>
                      <FormControl>
                        <Input type="email" className="font-mono" placeholder="contacto@empresa.cl" {...field} />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={rhf.control}
                  name="phone"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>
                        Teléfono
                        <OptionalMark />
                      </FormLabel>
                      <FormControl>
                        <Input className="font-mono" placeholder="+56 9 1234 5678" {...field} />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>
            </FormSection>

            <FormSection
              icon={Coins}
              title="Moneda e impuestos"
              description="Configuración regional aplicada a montos y tasas."
            >
              <dl className="space-y-3 text-sm">
                <div className="flex justify-between gap-4">
                  <dt className="text-muted-foreground">Moneda</dt>
                  <dd>{currencyLabel}</dd>
                </div>
                <div className="flex justify-between gap-4">
                  <dt className="text-muted-foreground">Decimales</dt>
                  <dd>{decimalPlaces(currency)}</dd>
                </div>
                <div className="flex justify-between gap-4">
                  <dt className="text-muted-foreground">Impuesto por defecto</dt>
                  <dd>
                    {org.defaultTaxRate ? (
                      `${org.defaultTaxRate.name} (${org.defaultTaxRate.percent}%)`
                    ) : (
                      <span className="text-muted-foreground">
                        Sin tasa configurada —{' '}
                        <Link href="/settings/taxes" className="text-primary underline-offset-4 hover:underline">
                          configurar impuestos
                        </Link>
                      </span>
                    )}
                  </dd>
                </div>
              </dl>
              <p className="text-xs text-muted-foreground">
                Ejemplo de formato: {formatMoney(1234567, currency)}
              </p>
            </FormSection>
          </div>

          <FormActionsBar>
            <Button type="submit" disabled={inertia.processing}>
              Guardar cambios
            </Button>
          </FormActionsBar>
        </form>
      </Form>
    </>
  )
}

General.layout = (page: React.ReactNode) => <SettingsLayout>{page}</SettingsLayout>
export default General
