import { Link, usePage } from '@inertiajs/react'
import { Building2, LayoutDashboard, Send, Users } from 'lucide-react'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import type { PageProps } from '@/types'

const TABS = [
  { code: 'overview', title: 'Resumen', url: '/admin', icon: LayoutDashboard },
  { code: 'organizations', title: 'Organizaciones', url: '/admin/organizations', icon: Building2 },
  { code: 'users', title: 'Usuarios', url: '/admin/users', icon: Users },
  { code: 'outbox', title: 'Mensajes salientes', url: '/admin/outbox', icon: Send },
] as const

function activeTab(path: string): string {
  if (path.startsWith('/admin/organizations')) return 'organizations'
  if (path.startsWith('/admin/users')) return 'users'
  if (path.startsWith('/admin/outbox')) return 'outbox'
  return 'overview'
}

/** Navegación del panel de plataforma (misma mecánica que GeneralTabs). */
export function AdminTabs() {
  const { nav } = usePage<PageProps>().props
  return (
    <Tabs value={activeTab(nav.currentPath)} onValueChange={() => {}} className="mb-6">
      <TabsList variant="line" className="h-auto w-full justify-start overflow-x-auto overflow-y-hidden">
        {TABS.map((tab) => {
          const Icon = tab.icon
          return (
            <TabsTrigger key={tab.code} value={tab.code} asChild>
              <Link href={tab.url} prefetch>
                <Icon />
                {tab.title}
              </Link>
            </TabsTrigger>
          )
        })}
      </TabsList>
    </Tabs>
  )
}
