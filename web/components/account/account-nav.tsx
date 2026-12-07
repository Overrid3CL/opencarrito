import { usePage } from '@inertiajs/react'
import { Bell, KeyRound, LayoutDashboard, Shield, TriangleAlert, User } from 'lucide-react'
import { NavMain } from '@/components/nav-main'
import type { AccountDTO, PageProps } from '@/types'

const items = [
  { title: 'Resumen', url: '/account', icon: <LayoutDashboard className="size-4" /> },
  { title: 'Perfil', url: '/account?tab=profile', icon: <User className="size-4" /> },
  { title: 'Acceso', url: '/account?tab=access', icon: <KeyRound className="size-4" /> },
  { title: 'Seguridad', url: '/account?tab=security', icon: <Shield className="size-4" /> },
  { title: 'Notificaciones', url: '/account?tab=notifications', icon: <Bell className="size-4" /> },
  {
    title: 'Privacidad',
    url: '/account?tab=privacy',
    icon: <TriangleAlert className="size-4" />,
    destructive: true,
  },
]

function resolveActiveTab(account: AccountDTO | undefined, currentPath: string, override?: string) {
  if (override) return override
  if (account?.tab) return account.tab
  if (currentPath.startsWith('/account/2fa')) return 'security'
  return 'summary'
}

function tabToActivePath(tab: string) {
  return tab === 'summary' ? '/account' : `/account?tab=${tab}`
}

export function AccountNav({ activeTab }: { activeTab?: string }) {
  const { nav, account } = usePage<PageProps<{ account?: AccountDTO }>>().props
  const tab = resolveActiveTab(account, nav.currentPath, activeTab)
  return (
    <NavMain
      items={items}
      currentPath={nav.currentPath}
      activePath={tabToActivePath(tab)}
      label="MI CUENTA"
    />
  )
}
