import { Head } from '@inertiajs/react'
import { zodResolver } from '@hookform/resolvers/zod'
import { AuthFormHeader } from '@/components/auth/auth-form-header'
import { AuthFormShell } from '@/components/auth/auth-form-shell'
import { Button } from '@/components/ui/button'
import { Form, FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { IndustryRadioGroup } from '@/components/industry-radio-group'
import { Input } from '@/components/ui/input'
import AuthLayout from '@/layouts/AuthLayout'
import { useInertiaRHF } from '@/lib/inertia-form'
import { DEFAULT_INDUSTRY, orgCreateSchema, type IndustryCode } from '@/lib/schemas/org'
import type { IndustryOption, PageProps } from '@/types'

type Props = PageProps<{
  name: string
  /** Rubro preseleccionado; el servidor lo repite al repintar tras un error. */
  industryCode: string
  industries: IndustryOption[]
}>

const INDUSTRY_LABEL_ID = 'industry-code-label'

function CreateOrganization({ name, industryCode, industries, errors }: Props) {
  const { inertia, rhf, submit } = useInertiaRHF({
    inertiaDefaults: {
      name: name || '',
      industry_code: (industryCode || DEFAULT_INDUSTRY) as IndustryCode,
    },
    rhf: { resolver: zodResolver(orgCreateSchema) },
    serverErrors: errors,
  })

  return (
    <AuthLayout>
      <Head title="Crea tu espacio de trabajo" />
      <AuthFormShell>
        <AuthFormHeader
          title="Crea tu espacio de trabajo"
          description="Cuéntanos a qué te dedicas y elige un nombre. Podrás invitar a tu equipo después."
        />
        <Form {...rhf}>
          <form
            className="space-y-4"
            onSubmit={submit('post', '/onboarding/organization', { resetOnSuccess: false })}
          >
            <FormField
              control={rhf.control}
              name="industry_code"
              render={({ field, fieldState }) => (
                <FormItem>
                  {/* El grupo se etiqueta por aria-labelledby: un <label for> que
                      apunte al contenedor del radiogroup no lo asocia. */}
                  <FormLabel id={INDUSTRY_LABEL_ID} htmlFor={undefined}>
                    ¿A qué te dedicas?
                  </FormLabel>
                  <IndustryRadioGroup
                    industries={industries}
                    value={field.value ?? DEFAULT_INDUSTRY}
                    onValueChange={field.onChange}
                    labelId={INDUSTRY_LABEL_ID}
                    name={field.name}
                    invalid={!!fieldState.error}
                  />
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={rhf.control}
              name="name"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Nombre del espacio</FormLabel>
                  <FormControl>
                    <Input placeholder="Ej. Taller López" autoComplete="organization" {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <Button type="submit" className="w-full" disabled={inertia.processing}>
              Continuar
            </Button>
          </form>
        </Form>
      </AuthFormShell>
    </AuthLayout>
  )
}

export default CreateOrganization
