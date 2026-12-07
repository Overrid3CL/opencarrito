import { Head, Link } from '@inertiajs/react'
import { Building2 } from 'lucide-react'
import { useCallback, useEffect, useState } from 'react'
import AppLayout from '@/layouts/AppLayout'
import { PageHeader } from '@/components/page-header'
import { AdminTabs } from '@/components/admin/admin-tabs'
import { ListPageToolbar } from '@/components/list-page/list-page-toolbar'
import { SortableHeader } from '@/components/list-page/sortable-header'
import { ListPagination } from '@/components/list-pagination'
import { useListReload } from '@/hooks/use-list-reload'
import { parseSort, type SortState } from '@/lib/list-sort'
import { buildAdminListParams } from '@/lib/admin'
import { formatQuotationDate } from '@/lib/format-datetime'
import { DEFAULT_LIST_PAGE_SIZE } from '@/lib/list-pagination'
import {
  tableDataRowClassName,
  tableHeaderRowClassName,
  tableLinkClassName,
} from '@/lib/table-styles'
import type { AdminListPageDTO, AdminOrgListDTO, PageProps } from '@/types'

type Props = PageProps<{ list: AdminListPageDTO<AdminOrgListDTO> }>

/** Solo viaja el listado en cada filtro, orden o página. */
const LIST_ONLY = ['list']
const SEARCH_DEBOUNCE_MS = 300

function Index({ list }: Props) {
  const safe = list ?? { items: [], total: 0, page: 1, pageSize: DEFAULT_LIST_PAGE_SIZE, query: '' }
  const [query, setQuery] = useState(safe.query)
  const sort = parseSort(safe.sort)
  const { reload, reloading } = useListReload('/admin/organizations', LIST_ONLY)

  useEffect(() => {
    setQuery(safe.query)
  }, [safe.query])

  const navigate = useCallback(
    (next: { query?: string; page?: number; pageSize?: number; sort?: SortState }) => {
      reload(
        buildAdminListParams({
          query: next.query ?? query,
          page: next.page,
          pageSize: next.pageSize ?? safe.pageSize,
          sort: next.sort ?? sort,
        }),
      )
    },
    [reload, query, safe.pageSize, sort],
  )

  useEffect(() => {
    if (query.trim() === safe.query.trim()) return
    const timer = window.setTimeout(() => navigate({ query, page: 1 }), SEARCH_DEBOUNCE_MS)
    return () => window.clearTimeout(timer)
  }, [query, safe.query, navigate])

  const onSort = (next: SortState) => navigate({ sort: next, page: 1 })
  const hasItems = safe.items.length > 0
  const hasFilters = Boolean(query.trim())

  return (
    <>
      <Head title="Administración — Organizaciones" />
      <PageHeader
        title="Organizaciones"
        icon={<Building2 className="size-5" aria-hidden />}
        description="Todos los tenants de la plataforma."
        breadcrumbs={[{ label: 'Administración', href: '/admin' }, { label: 'Organizaciones' }]}
      />
      <AdminTabs />
      <ListPageToolbar
        searchId="admin-org-search"
        searchValue={query}
        onSearchChange={setQuery}
        searchPlaceholder="Nombre o slug…"
        searchInlineOnMobile
      />

      {!hasItems ? (
        <p className="rounded-lg border border-dashed p-8 text-center text-sm text-muted-foreground">
          {hasFilters ? 'Ninguna organización coincide con la búsqueda.' : 'Aún no hay organizaciones.'}
        </p>
      ) : (
        <div
          aria-busy={reloading}
          className={`overflow-x-auto rounded-lg border bg-card transition-opacity ${reloading ? 'opacity-60' : ''}`}
        >
          <table className="w-full text-sm">
            <thead>
              <tr className={tableHeaderRowClassName}>
                <SortableHeader column="name" sort={sort} onSort={onSort}>Organización</SortableHeader>
                <SortableHeader column="members" sort={sort} onSort={onSort}>Miembros</SortableHeader>
                <SortableHeader column="created" sort={sort} onSort={onSort}>Alta</SortableHeader>
              </tr>
            </thead>
            <tbody>
              {safe.items.map((o) => (
                <tr key={o.id} className={tableDataRowClassName}>
                  <td className="px-4 py-2.5 lg:py-3">
                    <Link href={`/admin/organizations/${o.id}`} className={tableLinkClassName} prefetch>
                      {o.name}
                    </Link>
                    <p className="text-xs text-muted-foreground">{o.slug}</p>
                  </td>
                  <td className="px-4 py-2.5 tabular-nums text-muted-foreground lg:py-3">{o.memberCount}</td>
                  <td className="px-4 py-2.5 text-muted-foreground lg:py-3">{formatQuotationDate(o.createdAt)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {hasItems ? (
        <ListPagination
          page={safe.page}
          pageSize={safe.pageSize}
          total={safe.total}
          onPageChange={(page) => navigate({ page })}
          onPageSizeChange={(pageSize) => navigate({ page: 1, pageSize })}
        />
      ) : null}
    </>
  )
}

Index.layout = (page: React.ReactNode) => <AppLayout>{page}</AppLayout>
export default Index
