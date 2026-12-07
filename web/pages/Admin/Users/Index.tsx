import { Head, router } from '@inertiajs/react'
import { LockOpen, LogOut, Users } from 'lucide-react'
import { useCallback, useEffect, useState } from 'react'
import AppLayout from '@/layouts/AppLayout'
import { PageHeader } from '@/components/page-header'
import { AdminTabs } from '@/components/admin/admin-tabs'
import { ImpersonateButton } from '@/components/admin/impersonate-button'
import { ListPageToolbar } from '@/components/list-page/list-page-toolbar'
import { SortableHeader } from '@/components/list-page/sortable-header'
import { ListPagination } from '@/components/list-pagination'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from '@/components/ui/alert-dialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { useListReload } from '@/hooks/use-list-reload'
import { adminUserLabel, buildAdminListParams } from '@/lib/admin'
import { parseSort, type SortState } from '@/lib/list-sort'
import { formatQuotationDate, formatQuotationDateTime } from '@/lib/format-datetime'
import { DEFAULT_LIST_PAGE_SIZE } from '@/lib/list-pagination'
import { semanticBadge } from '@/lib/semantic-styles'
import { tableDataRowClassName, tableHeadCellClassName, tableHeadCellRightClassName, tableHeaderRowClassName } from '@/lib/table-styles'
import { cn } from '@/lib/utils'
import type { AdminListPageDTO, AdminUserListDTO, PageProps } from '@/types'

type Props = PageProps<{ list: AdminListPageDTO<AdminUserListDTO> }>

/** Solo viaja el listado en cada búsqueda, orden o página. */
const LIST_ONLY = ['list']
const SEARCH_DEBOUNCE_MS = 300

function Flag({ on, onLabel, offLabel }: { on: boolean; onLabel: string; offLabel: string }) {
  return (
    <Badge variant="outline" className={cn(on ? semanticBadge.success : semanticBadge.neutral)}>
      {on ? onLabel : offLabel}
    </Badge>
  )
}

function RevokeSessionsButton({ user }: { user: AdminUserListDTO }) {
  return (
    <AlertDialog>
      <AlertDialogTrigger asChild>
        <Button type="button" variant="outline" size="sm">
          <LogOut className="size-4" aria-hidden />
          Revocar sesiones
        </Button>
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Revocar todas las sesiones</AlertDialogTitle>
          <AlertDialogDescription>
            Se cerrarán todas las sesiones activas de {adminUserLabel(user)}. Tendrá que iniciar sesión de nuevo.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Cancelar</AlertDialogCancel>
          <AlertDialogAction onClick={() => router.post(`/admin/users/${user.id}/revoke-sessions`, {}, { preserveScroll: true })}>
            Revocar
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}

function Index({ list }: Props) {
  const safe = list ?? { items: [], total: 0, page: 1, pageSize: DEFAULT_LIST_PAGE_SIZE, query: '' }
  const [query, setQuery] = useState(safe.query)
  const sort = parseSort(safe.sort)
  const { reload, reloading } = useListReload('/admin/users', LIST_ONLY)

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

  return (
    <>
      <Head title="Administración — Usuarios" />
      <PageHeader
        title="Usuarios"
        icon={<Users className="size-5" aria-hidden />}
        description="Todas las cuentas de la plataforma."
        breadcrumbs={[{ label: 'Administración', href: '/admin' }, { label: 'Usuarios' }]}
      />
      <AdminTabs />
      <ListPageToolbar
        searchId="admin-user-search"
        searchValue={query}
        onSearchChange={setQuery}
        searchPlaceholder="Correo o nombre…"
      />

      {!hasItems ? (
        <p className="rounded-lg border border-dashed p-8 text-center text-sm text-muted-foreground">
          {query.trim() ? 'Ningún usuario coincide con la búsqueda.' : 'Aún no hay usuarios.'}
        </p>
      ) : (
        <div
          aria-busy={reloading}
          className={`overflow-x-auto rounded-lg border bg-card transition-opacity ${reloading ? 'opacity-60' : ''}`}
        >
          <table className="w-full text-sm">
            <thead>
              <tr className={tableHeaderRowClassName}>
                <SortableHeader column="email" sort={sort} onSort={onSort}>Usuario</SortableHeader>
                <th className={tableHeadCellClassName}>Verificado</th>
                <th className={tableHeadCellClassName}>Bloqueado</th>
                <SortableHeader column="orgs" sort={sort} onSort={onSort}>Organizaciones</SortableHeader>
                <SortableHeader column="activity" sort={sort} onSort={onSort}>Última actividad</SortableHeader>
                <th className={tableHeadCellRightClassName}>Acciones</th>
              </tr>
            </thead>
            <tbody>
              {safe.items.map((u) => (
                <tr key={u.id} className={tableDataRowClassName}>
                  <td className="px-4 py-2.5 lg:py-3">
                    <span className="font-medium">{adminUserLabel(u)}</span>
                    {u.isPlatformAdmin ? (
                      <Badge variant="secondary" className="ml-2">
                        Admin plataforma
                      </Badge>
                    ) : null}
                    {u.displayName ? <p className="text-xs text-muted-foreground">{u.email}</p> : null}
                  </td>
                  <td className="px-4 py-2.5 lg:py-3">
                    <Flag on={u.emailVerified} onLabel="Sí" offLabel="No" />
                  </td>
                  <td className="px-4 py-2.5 lg:py-3">
                    {u.locked ? (
                      <Badge variant="outline" className={semanticBadge.danger} title={formatQuotationDateTime(u.lockedUntil)}>
                        Bloqueado
                      </Badge>
                    ) : (
                      <span className="text-muted-foreground">—</span>
                    )}
                  </td>
                  <td className="px-4 py-2.5 tabular-nums text-muted-foreground lg:py-3">{u.organizationCount}</td>
                  <td className="px-4 py-2.5 text-muted-foreground lg:py-3">
                    {u.lastActivityAt ? formatQuotationDate(u.lastActivityAt) : '—'}
                  </td>
                  <td className="px-4 py-2.5 lg:py-3">
                    <div className="flex flex-wrap items-center justify-end gap-2">
                      {u.locked ? (
                        <Button
                          type="button"
                          variant="outline"
                          size="sm"
                          onClick={() => router.post(`/admin/users/${u.id}/unlock`, {}, { preserveScroll: true })}
                        >
                          <LockOpen className="size-4" aria-hidden />
                          Desbloquear
                        </Button>
                      ) : null}
                      <RevokeSessionsButton user={u} />
                      {u.canImpersonate ? <ImpersonateButton userId={u.id} label={adminUserLabel(u)} /> : null}
                    </div>
                  </td>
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
