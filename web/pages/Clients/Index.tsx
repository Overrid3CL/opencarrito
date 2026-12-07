import { useCallback, useEffect, useState } from 'react'
import { Head, Link, router } from '@inertiajs/react'
import { Users } from 'lucide-react'
import AppLayout from '@/layouts/AppLayout'
import { PageHeader } from '@/components/page-header'
import { ListFilterField } from '@/components/list-page/list-filter-field'
import { ListFiltersPopover } from '@/components/list-page/list-filters-popover'
import { ListPageToolbar } from '@/components/list-page/list-page-toolbar'
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import type { PageProps } from '@/types'
import { ClientListEmptyState } from '@/components/clients/ClientListEmptyState'
import { ClientTypePill } from '@/components/clients/ClientTypePill'
import { ListPagination } from '@/components/list-pagination'
import { SortableHeader } from '@/components/list-page/sortable-header'
import { useTerminology } from '@/hooks/use-terminology'
import { useClientLabels } from '@/pages/Clients/labels'
import { useFilterDraft } from '@/hooks/use-filter-draft'
import { usePermissions } from '@/hooks/use-permissions'
import { PERM } from '@/lib/permissions'
import { useListReload } from '@/hooks/use-list-reload'
import { parseSort, withSort, type SortState } from '@/lib/list-sort'
import { appendPageParams, DEFAULT_LIST_PAGE_SIZE } from '@/lib/list-pagination'
import { formatQuotationDate } from '@/lib/format-datetime'
import { semanticBannerWarning } from '@/lib/semantic-styles'
import { tableDataRowClassName, tableHeaderRowClassName, tableLinkClassName } from '@/lib/table-styles'

type ListItem = {
  id: string
  name: string
  taxId: string
  clientType: string
  clientTypeLabel: string
  locationCount: number
  lastActivityAt: string
  primaryContactEmail: string
  primaryContactPhone: string
}

type Props = PageProps<{
  list: {
    items: ListItem[]
    total: number
    page: number
    pageSize: number
    query: string
    typeFilter: string
    /** Orden aplicado por el servidor ({by:'', dir:''} = por defecto). */
    sort?: { by: string; dir: string }
  }
  orgWarning?: string
}>

/** Solo viaja el listado: el vocabulario (nav.terms) y los permisos ya los tiene el cliente. */
const LIST_ONLY = ['list']
const EMPTY_FILTER = '__all__'
const SEARCH_DEBOUNCE_MS = 300

function buildFilterParams(
  query: string,
  typeFilter: string,
  page?: number,
  pageSize?: number,
  sort?: SortState,
): Record<string, string | number> {
  const params: Record<string, string | number> = {}
  const q = query.trim()
  if (q) params.q = q
  if (typeFilter) params.type = typeFilter
  appendPageParams(params, page ?? 1, pageSize ?? DEFAULT_LIST_PAGE_SIZE)
  return sort ? withSort(params, sort) : params
}

function formatLastActivity(iso: string): string {
  return formatQuotationDate(iso)
}

function Index({ list, orgWarning }: Props) {
  const labels = useClientLabels()
  const { lower } = useTerminology()
  const { can } = usePermissions()
  const canCreate = can(PERM.clientCreate)
  const safeList = list ?? { items: [], total: 0, page: 1, pageSize: DEFAULT_LIST_PAGE_SIZE, query: '', typeFilter: '' }
  const [query, setQuery] = useState(safeList.query)
  const [typeFilter, setTypeFilter] = useState(safeList.typeFilter)
  const sort = parseSort(safeList.sort)
  const { reload, reloading } = useListReload('/clients', LIST_ONLY)

  const appliedSecondary = { typeFilter }
  const { draft, setDraft, open: filtersOpen, setOpen: setFiltersOpen } = useFilterDraft(appliedSecondary)

  useEffect(() => {
    setQuery(safeList.query)
    setTypeFilter(safeList.typeFilter)
  }, [safeList.query, safeList.typeFilter])

  const navigate = useCallback(
    (next: { query?: string; typeFilter?: string; page?: number; pageSize?: number; sort?: SortState }) => {
      reload(
        buildFilterParams(
          next.query ?? query,
          next.typeFilter ?? typeFilter,
          next.page,
          next.pageSize ?? safeList.pageSize,
          next.sort ?? sort,
        ),
      )
    },
    [reload, query, typeFilter, safeList.pageSize, sort],
  )

  useEffect(() => {
    const trimmed = query.trim()
    if (trimmed === safeList.query.trim()) return
    const timer = window.setTimeout(() => {
      navigate({ query, page: 1 })
    }, SEARCH_DEBOUNCE_MS)
    return () => window.clearTimeout(timer)
  }, [query, safeList.query, navigate])

  const hasActiveFilters = Boolean(query.trim() || typeFilter)
  const secondaryActiveCount = typeFilter ? 1 : 0

  const clearSecondaryFilters = () => {
    setTypeFilter('')
    navigate({ typeFilter: '', page: 1 })
    setFiltersOpen(false)
  }

  const clearAllFilters = () => {
    setQuery('')
    setTypeFilter('')
    router.get('/clients', {}, { preserveState: true })
  }

  const applySecondaryFilters = () => {
    const nextType = draft.typeFilter === EMPTY_FILTER ? '' : draft.typeFilter
    setTypeFilter(nextType)
    navigate({ typeFilter: nextType, page: 1 })
    setFiltersOpen(false)
  }

  const onSort = (next: SortState) => navigate({ sort: next, page: 1 })

  const newClientHref = '/clients/create'

  const hasItems = safeList.items.length > 0
  const showToolbar = hasItems || hasActiveFilters

  return (
    <>
      <Head title={labels.clientPlural} />
      <PageHeader
        title={labels.clientPlural}
        icon={<Users className="size-5" aria-hidden />}
        description={`Directorio de ${lower('clientPlural')}.`}
      />
      {orgWarning ? <p className={`${semanticBannerWarning} mb-4`}>{orgWarning}</p> : null}
      {showToolbar ? (
        <ListPageToolbar
          searchId="client-search"
          searchValue={query}
          onSearchChange={setQuery}
          searchPlaceholder="Nombre, RUT, contacto…"
          searchInlineOnMobile
          filters={
            <ListFiltersPopover
              open={filtersOpen}
              onOpenChange={setFiltersOpen}
              activeCount={secondaryActiveCount}
              onApply={applySecondaryFilters}
              onClear={secondaryActiveCount > 0 ? clearSecondaryFilters : undefined}
            >
              <ListFilterField label="Tipo">
                <Select
                  value={draft.typeFilter || EMPTY_FILTER}
                  onValueChange={(v) => setDraft((d) => ({ ...d, typeFilter: v === EMPTY_FILTER ? '' : v }))}
                >
                  <SelectTrigger className="w-full">
                    <SelectValue placeholder="Todos" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectGroup>
                      <SelectItem value={EMPTY_FILTER}>Todos</SelectItem>
                      <SelectItem value="persona_natural">Persona natural</SelectItem>
                      <SelectItem value="empresa">Empresa</SelectItem>
                    </SelectGroup>
                  </SelectContent>
                </Select>
              </ListFilterField>
            </ListFiltersPopover>
          }
          primaryAction={
            hasItems && canCreate ? (
              <Button asChild>
                <Link href={newClientHref}>{labels.actionCreate}</Link>
              </Button>
            ) : null
          }
        />
      ) : null}

      {!hasItems ? (
        <ClientListEmptyState
          labels={labels}
          hasActiveFilters={hasActiveFilters}
          createUrl={canCreate ? newClientHref : undefined}
          onClearFilters={clearAllFilters}
        />
      ) : (
        <>
          {/* Mobile cards */}
          <div className="sm:hidden space-y-2">
            {safeList.items.map((c) => (
              <Link
                key={c.id}
                href={`/clients/${c.id}`}
                prefetch
                className="block rounded-lg border bg-card p-3 transition-colors hover:bg-row-hover"
              >
                <div className="flex flex-wrap items-center gap-2">
                  <span className={tableLinkClassName}>{c.name}</span>
                  <ClientTypePill clientType={c.clientType} />
                </div>
                {c.clientType === 'empresa' && c.taxId ? (
                  <p className="text-xs text-muted-foreground">{c.taxId}</p>
                ) : null}
                <p className="mt-0.5 text-sm text-muted-foreground">
                  {c.primaryContactEmail || c.primaryContactPhone || '—'}
                </p>
              </Link>
            ))}
          </div>
          {/* Desktop table */}
          <div
            aria-busy={reloading}
            className={`hidden sm:block overflow-x-auto rounded-lg border bg-card transition-opacity ${reloading ? 'opacity-60' : ''}`}
          >
            <table className="w-full text-sm">
              <thead>
                <tr className={tableHeaderRowClassName}>
                  <SortableHeader column="name" sort={sort} onSort={onSort}>Nombre</SortableHeader>
                  <SortableHeader column="type" sort={sort} onSort={onSort}>Tipo</SortableHeader>
                  <SortableHeader column="contact" sort={sort} onSort={onSort}>Contacto</SortableHeader>
                  <SortableHeader column="activity" sort={sort} onSort={onSort}>Última actividad</SortableHeader>
                </tr>
              </thead>
              <tbody>
                {safeList.items.map((c) => (
                  <tr key={c.id} className={tableDataRowClassName}>
                    <td className="px-4 py-2.5 lg:py-3">
                      <Link href={`/clients/${c.id}`} className={tableLinkClassName} prefetch>
                        {c.name}
                      </Link>
                      {c.clientType === 'empresa' && c.taxId ? (
                        <p className="text-xs text-muted-foreground">{c.taxId}</p>
                      ) : null}
                    </td>
                    <td className="px-4 py-2.5 lg:py-3">
                      <ClientTypePill clientType={c.clientType} />
                    </td>
                    <td className="px-4 py-2.5 lg:py-3 text-muted-foreground">
                      {c.primaryContactEmail || c.primaryContactPhone || '—'}
                    </td>
                    <td className="px-4 py-2.5 lg:py-3 text-muted-foreground">{formatLastActivity(c.lastActivityAt)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}
      {hasItems ? (
        <ListPagination
          page={safeList.page}
          pageSize={safeList.pageSize}
          total={safeList.total}
          onPageChange={(page) => navigate({ page })}
          onPageSizeChange={(pageSize) => navigate({ page: 1, pageSize })}
        />
      ) : null}
    </>
  )
}

Index.layout = (p: React.ReactNode) => <AppLayout>{p}</AppLayout>
export default Index
