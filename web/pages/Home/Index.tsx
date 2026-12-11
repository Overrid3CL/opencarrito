import { Head, Link, usePage } from '@inertiajs/react'
import { ArrowRight, Package, Settings2, ShoppingBag } from 'lucide-react'
import AppLayout from '@/layouts/AppLayout'
import { usePermissions } from '@/hooks/use-permissions'
import { formatQuotationDate } from '@/lib/format-datetime'
import { PERM } from '@/lib/permissions'
import type { HomeProps, PageProps } from '@/types'

type Props = PageProps<HomeProps>

function greetingForHour(hour: number) {
  if (hour < 12) return 'Buenos días'
  if (hour < 19) return 'Buenas tardes'
  return 'Buenas noches'
}

type Shortcut = {
  title: string
  description: string
  href: string
  icon: typeof ShoppingBag
}

function Index({ dashboard }: Props) {
  const { auth } = usePage<PageProps>().props
  const { can } = usePermissions()
  const userName = auth.user?.displayName?.split(' ')[0] ?? 'equipo'
  // Hora local del navegador a propósito: el saludo habla de la hora de quien
  // mira la pantalla, no de un dato de la tienda.
  const greeting = greetingForHour(new Date().getHours())
  const dateLabel = formatQuotationDate(dashboard.todayDate)

  const shortcuts: Shortcut[] = []
  if (can(PERM.orderView)) {
    shortcuts.push({
      title: 'Pedidos',
      description: 'Revisa y gestiona los pedidos de la tienda',
      href: '/orders',
      icon: ShoppingBag,
    })
  }
  if (can(PERM.catalogView)) {
    shortcuts.push({
      title: 'Catálogo',
      description: 'Productos y precios que usa el carrito',
      href: '/catalog',
      icon: Package,
    })
  }
  if (can(PERM.storeManage)) {
    shortcuts.push({
      title: 'Tienda',
      description: 'Dominios, claves y datos de la tienda',
      href: '/settings/store',
      icon: Settings2,
    })
  }

  return (
    <>
      <Head title="Inicio" />
      <AppLayout>
        <div className="space-y-6">
          <section className="space-y-1">
            <p className="text-sm text-muted-foreground capitalize">{dateLabel}</p>
            <h1 className="text-2xl font-semibold tracking-tight">
              {greeting}, {userName}
            </h1>
            <p className="text-sm text-muted-foreground">{dashboard.orgName}</p>
          </section>

          {shortcuts.length > 0 ? (
            <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
              {shortcuts.map((item) => {
                const Icon = item.icon
                return (
                  <Link
                    key={item.href}
                    href={item.href}
                    className="flex items-center justify-between gap-4 rounded-lg border bg-card p-5 transition-colors hover:bg-row-hover"
                  >
                    <div className="flex items-center gap-4">
                      <div className="flex size-11 shrink-0 items-center justify-center rounded-md border bg-background">
                        <Icon className="size-5 text-muted-foreground" aria-hidden />
                      </div>
                      <div>
                        <p className="font-medium">{item.title}</p>
                        <p className="text-sm text-muted-foreground">{item.description}</p>
                      </div>
                    </div>
                    <ArrowRight className="size-4 shrink-0 text-muted-foreground" aria-hidden />
                  </Link>
                )
              })}
            </div>
          ) : null}
        </div>
      </AppLayout>
    </>
  )
}

export default Index
