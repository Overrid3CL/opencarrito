'use client'

import { Link, usePage } from '@inertiajs/react'
import { resolveTeamTabs } from '@/lib/settings-nav'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import type { PageProps } from '@/types'

/** Pestañas Miembros / Roles de la sección Equipo (navegación por ruta). */
export function TeamTabs() {
  const { nav } = usePage<PageProps>().props
  const currentPath = nav.currentPath
  const tabs = resolveTeamTabs(nav)
  const active =
    tabs.find((t) => currentPath === t.url || currentPath?.startsWith(`${t.url}/`))?.code ??
    tabs[0]?.code

  return (
    // Misma mecánica que GeneralTabs: cada pestaña es un `Link` y el estado
    // activo sale de la ruta, así que `onValueChange` es no-op.
    <Tabs value={active} onValueChange={() => {}} className="mb-6">
      <TabsList
        variant="line"
        className="h-auto w-full justify-start overflow-x-auto overflow-y-hidden"
      >
        {tabs.map((tab) => {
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
