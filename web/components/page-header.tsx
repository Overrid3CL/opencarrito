import { usePage } from '@inertiajs/react'
import type { ReactNode } from 'react'
import { PageBreadcrumb } from '@/components/page-breadcrumb'
import {
  resolvePageBreadcrumbs,
  type BreadcrumbContext,
  type BreadcrumbItem,
} from '@/lib/page-breadcrumbs'
import type { PageProps } from '@/types'

interface PageHeaderProps {
  title: ReactNode
  description?: ReactNode
  icon?: ReactNode
  /** Configuración del listado (ghost icon-only). Preferir sobre `actions` en Index. */
  settings?: ReactNode
  actions?: ReactNode
  breadcrumbs?: BreadcrumbItem[]
  breadcrumbContext?: BreadcrumbContext
}

export function PageHeader({
  title,
  description,
  icon,
  settings,
  actions,
  breadcrumbs,
  breadcrumbContext,
}: PageHeaderProps) {
  const page = usePage<PageProps>()
  const nav = page.props.nav ?? { currentPath: '/', multitenant: false }
  const pathname = nav.currentPath || '/'
  let searchParams: URLSearchParams | undefined
  try {
    searchParams = new URL(page.url, 'http://localhost').searchParams
  } catch {
    searchParams = undefined
  }
  const items =
    breadcrumbs ??
    resolvePageBreadcrumbs(pathname, nav, breadcrumbContext, searchParams)

  const trailing = settings ?? actions

  return (
    <div className="mb-6 flex flex-col gap-2 sm:flex-row sm:items-start sm:justify-between">
      <div className="min-w-0 flex-1">
        <PageBreadcrumb items={items} />
        <div className="flex items-center gap-3">
          {icon ? (
            <span className="flex size-9 shrink-0 items-center justify-center rounded-md bg-primary/10 text-primary [&_svg]:size-5">
              {icon}
            </span>
          ) : null}
          <div className="min-w-0">
            <h1 className="text-2xl font-semibold tracking-tight text-page-heading">{title}</h1>
            {description ? (
              <div className="text-sm text-muted-foreground">{description}</div>
            ) : null}
          </div>
        </div>
      </div>
      {trailing ? <div className="flex w-full shrink-0 flex-wrap items-center gap-2 self-center sm:w-auto">{trailing}</div> : null}
    </div>
  )
}
