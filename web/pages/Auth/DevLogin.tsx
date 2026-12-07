import { Head } from '@inertiajs/react'
import { zodResolver } from '@hookform/resolvers/zod'
import { AlertTriangle } from 'lucide-react'
import AuthLayout from '@/layouts/AuthLayout'
import { Button } from '@/components/ui/button'
import { Form, FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { useInertiaRHF } from '@/lib/inertia-form'
import { emailOnlySchema } from '@/lib/schemas/auth'
import type { PageProps } from '@/types'

export default function DevLogin({ errors }: PageProps) {
  const { inertia, rhf, submit } = useInertiaRHF({
    inertiaDefaults: {
      email: '',
    },
    rhf: { resolver: zodResolver(emailOnlySchema) },
    serverErrors: errors,
  })

  return (
    <AuthLayout>
      <Head title="Inicio de sesión de desarrollo" />

      <div className="mx-auto w-full max-w-sm space-y-6">
        <div className="space-y-2 text-center">
          <h1 className="text-2xl font-semibold tracking-tight">Inicio de sesión de desarrollo</h1>
          <p className="text-sm text-muted-foreground">Introduce tu correo para entrar</p>
        </div>

        <Alert className="border-amber-500/50 bg-amber-500/5">
          <AlertTriangle className="h-4 w-4 text-amber-600 dark:text-amber-500" />
          <AlertDescription className="text-amber-900 dark:text-amber-200">
            Inicio de sesión de desarrollo. No disponible en producción.
          </AlertDescription>
        </Alert>

        <Form {...rhf}>
          <form onSubmit={submit('post', '/login')} className="space-y-4">
            <FormField
              control={rhf.control}
              name="email"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Correo electrónico</FormLabel>
                  <FormControl>
                    <Input
                      type="email"
                      placeholder="tu@correo.com"
                      autoComplete="email"
                      autoFocus
                      {...field}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <Button type="submit" className="w-full" disabled={inertia.processing}>
              {inertia.processing ? 'Entrando...' : 'Entrar'}
            </Button>
          </form>
        </Form>
      </div>
    </AuthLayout>
  )
}
