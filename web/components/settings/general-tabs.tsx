'use client'

import { Link, usePage } from '@inertiajs/react'
import { resolveGeneralTabs } from '@/lib/settings-nav'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import type { PageProps } from '@/types'

export function GeneralTabs() {
  const { nav } = usePage<PageProps>().props
  const currentPath = nav.currentPath
  const tabs = resolveGeneralTabs(nav)
  const active =
    tabs.find((t) => currentPath === t.url || currentPath?.startsWith(`${t.url}/`))?.code ??
    tabs[0]?.code

  return (
    // Navegación por ruta: cada pestaña es un `Link` (asChild) que hace la
    // visita Inertia; el estado activo se deriva de la ruta vía `value`, así
    // que `onValueChange` es no-op para no navegar dos veces.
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
