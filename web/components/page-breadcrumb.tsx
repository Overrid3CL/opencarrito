import { Fragment } from 'react'
import { Link } from '@inertiajs/react'
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from '@/components/ui/breadcrumb'
import type { BreadcrumbItem as BreadcrumbItemType } from '@/lib/page-breadcrumbs'

type PageBreadcrumbProps = {
  items: BreadcrumbItemType[]
}

export function PageBreadcrumb({ items }: PageBreadcrumbProps) {
  if (items.length === 0) {
    return null
  }

  return (
    <Breadcrumb className="mb-4">
      <BreadcrumbList className="min-h-5 text-sm">
        {items.map((item, index) => {
          const isLast = index === items.length - 1
          return (
            // biome-ignore lint/suspicious/noArrayIndexKey: lista estatica y corta; label puede repetirse
            <Fragment key={`${item.label}-${index}`}>
              {index > 0 ? <BreadcrumbSeparator /> : null}
              <BreadcrumbItem>
                {isLast || !item.href ? (
                  <BreadcrumbPage>{item.label}</BreadcrumbPage>
                ) : (
                  <BreadcrumbLink asChild>
                    <Link href={item.href}>{item.label}</Link>
                  </BreadcrumbLink>
                )}
              </BreadcrumbItem>
            </Fragment>
          )
        })}
      </BreadcrumbList>
    </Breadcrumb>
  )
}
