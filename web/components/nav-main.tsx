import { Link } from '@inertiajs/react'
import { ChevronRight } from 'lucide-react'
import type { ReactNode } from 'react'
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from '@/components/ui/collapsible'
import {
  SidebarGroup,
  SidebarGroupLabel,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarMenuSub,
  SidebarMenuSubButton,
  SidebarMenuSubItem,
  useSidebar,
} from '@/components/ui/sidebar'
import { cn } from '@/lib/utils'

export type NavMainSubItem = {
  title: string
  url: string
  icon?: ReactNode
}

export type NavMainItem = {
  title: string
  url: string
  icon: ReactNode
  destructive?: boolean
  /** Fuerza el estado activo (p. ej. secciones que abarcan varias rutas). */
  active?: boolean
  items?: NavMainSubItem[]
}

function isNavActive(currentPath: string, href: string) {
  if (currentPath === href) return true
  if (href.includes('?') || currentPath.includes('?')) return false
  return href !== '/' && currentPath.startsWith(href)
}

function isSubNavActive(currentPath: string, href: string) {
  return currentPath === href
}

/** Abre el grupo cuando la ruta coincide con un hijo o con la URL base del menú. */
function isCollapsibleOpen(currentPath: string, item: NavMainItem) {
  if (!item.items?.length) return false
  return (
    item.items.some((sub) => isSubNavActive(currentPath, sub.url)) ||
    (item.url !== '/' && currentPath.startsWith(item.url))
  )
}

export function NavMain({
  items,
  currentPath,
  activePath,
  label = 'Navegación',
}: {
  items: NavMainItem[]
  currentPath: string
  activePath?: string
  label?: string
}) {
  const resolvedPath = activePath ?? currentPath
  const { isMobile, setOpenMobile } = useSidebar()
  const handleNavClick = () => { if (isMobile) setOpenMobile(false) }
  return (
    <SidebarGroup>
      <SidebarGroupLabel>{label}</SidebarGroupLabel>
      <SidebarMenu>
        {items.map((item) => {
          if (item.items?.length) {
            const groupOpen = isCollapsibleOpen(resolvedPath, item)
            return (
              <Collapsible
                key={item.title}
                asChild
                defaultOpen={groupOpen}
                className="group/collapsible"
              >
                <SidebarMenuItem>
                  <CollapsibleTrigger asChild>
                    <SidebarMenuButton tooltip={item.title}>
                      {item.icon}
                      <span
                        className={cn(
                          item.destructive && 'text-destructive',
                        )}
                      >
                        {item.title}
                      </span>
                      <ChevronRight className="ml-auto transition-transform duration-200 group-data-[state=open]/collapsible:rotate-90" />
                    </SidebarMenuButton>
                  </CollapsibleTrigger>
                  <CollapsibleContent>
                    <SidebarMenuSub>
                      {item.items.map((subItem) => {
                        const subActive = isSubNavActive(resolvedPath, subItem.url)
                        return (
                          <SidebarMenuSubItem key={subItem.url}>
                            <SidebarMenuSubButton asChild isActive={subActive}>
                              <Link href={subItem.url} prefetch onClick={handleNavClick}>
                                {subItem.icon}
                                <span
                                  className={cn(
                                    subActive && 'font-medium',
                                  )}
                                >
                                  {subItem.title}
                                </span>
                              </Link>
                            </SidebarMenuSubButton>
                          </SidebarMenuSubItem>
                        )
                      })}
                    </SidebarMenuSub>
                  </CollapsibleContent>
                </SidebarMenuItem>
              </Collapsible>
            )
          }

          const active = item.active ?? isNavActive(resolvedPath, item.url)
          return (
            <SidebarMenuItem key={item.url}>
              <SidebarMenuButton asChild isActive={active} tooltip={item.title}>
                <Link href={item.url} prefetch onClick={handleNavClick}>
                  {item.icon}
                  <span
                    className={cn(
                      item.destructive && !active && 'text-destructive',
                      active && 'font-medium',
                    )}
                  >
                    {item.title}
                  </span>
                </Link>
              </SidebarMenuButton>
            </SidebarMenuItem>
          )
        })}
      </SidebarMenu>
    </SidebarGroup>
  )
}
