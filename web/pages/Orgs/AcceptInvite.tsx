import { Head, useForm } from '@inertiajs/react'
import { AuthFormHeader } from '@/components/auth/auth-form-header'
import { AuthFormShell } from '@/components/auth/auth-form-shell'
import { Button } from '@/components/ui/button'
import { Field, FieldGroup } from '@/components/ui/field'
import AuthLayout from '@/layouts/AuthLayout'
import type { PageProps } from '@/types'

type Props = PageProps<{ orgName: string; role: string; token: string }>

function AcceptInvite({ orgName, role, token, errors }: Props) {
  const form = useForm({ token })
  return (
    <>
      <Head title="Invitación" />
      <AuthFormShell>
        <AuthFormHeader title="Aceptar invitación" />
        <p className="text-center text-sm text-muted-foreground">
          Te invitaron a <strong>{orgName}</strong> como <strong>{role}</strong>.
        </p>
        <form
          onSubmit={(e) => {
            e.preventDefault()
            form.post('/invitations/accept')
          }}
        >
          <FieldGroup>
            {errors?.token && <p className="text-center text-sm text-destructive">{String(errors.token)}</p>}
            <Field>
              <Button type="submit" className="w-full" disabled={form.processing}>
                {form.processing ? 'Aceptando...' : 'Aceptar'}
              </Button>
            </Field>
          </FieldGroup>
        </form>
      </AuthFormShell>
    </>
  )
}

AcceptInvite.layout = (page: React.ReactNode) => <AuthLayout>{page}</AuthLayout>

export default AcceptInvite
