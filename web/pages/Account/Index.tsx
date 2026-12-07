import { Head, Link, useForm } from '@inertiajs/react'
import { Bell, ChevronRight } from 'lucide-react'
import AppLayout from '@/layouts/AppLayout'
import AccountLayout from '@/layouts/AccountLayout'
import { PageHeader } from '@/components/page-header'
import { SecurityActivity } from '@/components/account/security-activity'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { FormItem } from '@/components/ui/form'
import { Label } from '@/components/ui/label'
import type { AccountDTO } from '@/types'
import type { PageProps } from '@/types'

type Props = PageProps<{ account: AccountDTO }>

const sectionMeta: Record<string, { title: string; description: string }> = {
  summary: { title: 'Mi cuenta', description: 'Resumen de tu perfil y membresía' },
  profile: { title: 'Perfil', description: 'Nombre visible y avatar' },
  security: { title: 'Seguridad', description: 'Sesiones activas' },
  notifications: { title: 'Notificaciones', description: 'Preferencias de correo' },
  privacy: { title: 'Privacidad', description: 'Exportar o eliminar tu cuenta' },
}

// WorkOS handles authentication - password/2FA removed

function Index({ account }: Props) {
  const tab = account.tab || 'summary'
  const meta = sectionMeta[tab] ?? sectionMeta.summary
  const profile = useForm({ display_name: account.displayName })

  return (
    <>
      <Head title={`Mi cuenta — ${meta.title}`} />
      <PageHeader
        title={meta.title}
        description={tab === 'summary' ? account.email : meta.description}
        breadcrumbContext={{ accountTab: tab }}
      />
      {tab === 'summary' && (
        <dl className="grid gap-2 text-sm">
          <div>
            <dt className="text-muted-foreground">Correo</dt>
            <dd>{account.email}</dd>
          </div>
          <div>
            <dt className="text-muted-foreground">Rol</dt>
            <dd>{account.role}</dd>
          </div>
          <div>
            <dt className="text-muted-foreground">Miembro desde</dt>
            <dd>{account.memberSince}</dd>
          </div>
          <div>
            <dt className="text-muted-foreground">Autenticación</dt>
            <dd>WorkOS AuthKit</dd>
          </div>
        </dl>
      )}
      {tab === 'profile' && (
        <form
          className="max-w-lg space-y-4"
          onSubmit={(e) => {
            e.preventDefault()
            profile.post('/account/profile')
          }}
        >
          <FormItem>
            <Label>Nombre visible</Label>
            <Input
              value={profile.data.display_name}
              onChange={(e) => profile.setData('display_name', e.target.value)}
            />
          </FormItem>
          <Button type="submit" disabled={profile.processing}>
            {profile.processing ? 'Guardando...' : 'Guardar cambios'}
          </Button>
        </form>
      )}
      {/* WorkOS handles password/2FA/OAuth - access tab removed */}
      {tab === 'security' && (
        <div className="space-y-4">
          <p className="text-sm">Sesiones activas: {account.sessions.length}</p>
          <Link href="/account/sessions/revoke-all" method="post" as="button">
            <Button variant="outline">Cerrar otras sesiones</Button>
          </Link>
          <SecurityActivity events={account.activity} />
        </div>
      )}
      {tab === 'notifications' && <NotificationsForm defaultProduct={account.notifyProduct} />}
      {tab === 'privacy' && (
        <div className="space-y-4">
          <a href="/account/export" className="text-sm text-primary">
            Exportar datos (JSON)
          </a>
        </div>
      )}
    </>
  )
}

function NotificationsForm({ defaultProduct }: { defaultProduct: boolean }) {
  const form = useForm({ notify_product: defaultProduct ? '1' : '0' })
  return (
    <div className="max-w-lg space-y-6">
      <form
        onSubmit={(e) => {
          e.preventDefault()
          form.post('/account/notifications')
        }}
      >
        <label className="flex items-center gap-2 text-sm">
          <input
            type="checkbox"
            checked={form.data.notify_product === '1'}
            onChange={(e) => form.setData('notify_product', e.target.checked ? '1' : '0')}
          />
          Notificaciones de producto
        </label>
        <Button type="submit" className="mt-4" disabled={form.processing}>
          {form.processing ? 'Guardando...' : 'Guardar cambios'}
        </Button>
      </form>

      <Link
        href="/settings/notifications"
        className="flex items-center gap-4 rounded-lg border bg-muted/20 p-4 transition-colors hover:bg-muted/40"
      >
        <div className="flex size-10 shrink-0 items-center justify-center rounded-md border bg-background">
          <Bell className="size-5 text-muted-foreground" />
        </div>
        <div className="min-w-0 flex-1">
          <p className="text-sm font-medium">Notificaciones en la app</p>
          <p className="text-sm text-muted-foreground">
            Elige qué avisos quieres recibir en la campana.
          </p>
        </div>
        <ChevronRight className="size-4 shrink-0 text-muted-foreground" />
      </Link>
    </div>
  )
}

Index.layout = (page: React.ReactNode) => (
  <AppLayout>
    <AccountLayout>{page}</AccountLayout>
  </AppLayout>
)
export default Index
