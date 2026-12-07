import { Head, router } from '@inertiajs/react'
import { ChevronDown, ChevronRight, RotateCw, Send } from 'lucide-react'
import { Fragment, useCallback, useState } from 'react'
import AppLayout from '@/layouts/AppLayout'
import { PageHeader } from '@/components/page-header'
import { AdminTabs } from '@/components/admin/admin-tabs'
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
import { formatQuotationDateTime } from '@/lib/format-datetime'
import { DEFAULT_LIST_PAGE_SIZE } from '@/lib/list-pagination'
import { parseSort, type SortState } from '@/lib/list-sort'
import { buildOutboxListParams, outboxChannelLabel, outboxStatusLabel, outboxStatusVariant } from '@/lib/outbox'
import { semanticBadge } from '@/lib/semantic-styles'
import { tableDataRowClassName, tableHeadCellClassName, tableHeadCellRightClassName, tableHeaderRowClassName } from '@/lib/table-styles'
import { cn } from '@/lib/utils'
import type { AdminOutboxListDTO, AdminOutboxMessageDTO, PageProps } from '@/types'

type Props = PageProps<{ list: AdminOutboxListDTO }>

/** Solo viaja el listado en cada filtro, orden o página. */
const LIST_ONLY = ['list']

function RetryButton({ message, status, page }: { message: AdminOutboxMessageDTO; status: string; page: number }) {
  return (
    <AlertDialog>
      <AlertDialogTrigger asChild>
        <Button type="button" variant="outline" size="sm">
          <RotateCw className="size-4" aria-hidden />
          Reintentar
        </Button>
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Reintentar mensaje</AlertDialogTitle>
          <AlertDialogDescription>
            El mensaje para {message.recipient} volverá a la cola con los intentos en cero y saldrá en la próxima pasada del worker. La
            acción queda registrada en la auditoría de la organización.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Cancelar</AlertDialogCancel>
          <AlertDialogAction
            onClick={() => router.post(`/admin/outbox/${message.id}/retry`, { status, page }, { preserveScroll: true })}
          >
            Reintentar
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}

function Index({ list }: Props) {
  const safe: AdminOutboxListDTO = list ?? {
    items: [],
    total: 0,
    page: 1,
    pageSize: DEFAULT_LIST_PAGE_SIZE,
    query: '',
    status: '',
    counts: [],
    maxAttempts: 5,
  }
  const sort = parseSort(safe.sort)
  const { reload, reloading } = useListReload('/admin/outbox', LIST_ONLY)
  const [expanded, setExpanded] = useState<string | null>(null)

  const navigate = useCallback(
    (next: { status?: string; page?: number; pageSize?: number; sort?: SortState }) => {
      reload(
        buildOutboxListParams({
          status: next.status ?? safe.status,
          page: next.page,
          pageSize: next.pageSize ?? safe.pageSize,
          sort: next.sort ?? sort,
        }),
      )
    },
    [reload, safe.status, safe.pageSize, sort],
  )

  const onSort = (next: SortState) => navigate({ sort: next, page: 1 })
  const hasItems = safe.items.length > 0
  const totalAll = safe.counts.reduce((acc, c) => acc + c.count, 0)

  return (
    <>
      <Head title="Administración — Mensajes salientes" />
      <PageHeader
        title="Mensajes salientes"
        icon={<Send className="size-5" aria-hidden />}
        description="Cola de correos y avisos de todas las organizaciones. El cuerpo no se muestra."
        breadcrumbs={[{ label: 'Administración', href: '/admin' }, { label: 'Mensajes salientes' }]}
      />
      <AdminTabs />

      <fieldset className="m-0 mb-4 flex min-w-0 flex-wrap items-center gap-2 border-0 p-0">
        <legend className="sr-only">Filtrar por estado</legend>
        <Button
          type="button"
          size="sm"
          variant={safe.status === '' ? 'default' : 'outline'}
          onClick={() => navigate({ status: '', page: 1 })}
        >
          Todos <span className="ml-1 tabular-nums opacity-70">{totalAll}</span>
        </Button>
        {safe.counts.map((c) => (
          <Button
            key={c.status}
            type="button"
            size="sm"
            variant={safe.status === c.status ? 'default' : 'outline'}
            onClick={() => navigate({ status: c.status, page: 1 })}
          >
            {outboxStatusLabel(c.status)} <span className="ml-1 tabular-nums opacity-70">{c.count}</span>
          </Button>
        ))}
      </fieldset>

      {!hasItems ? (
        <p className="rounded-lg border border-dashed p-8 text-center text-sm text-muted-foreground">
          {safe.status ? 'No hay mensajes en este estado.' : 'Aún no hay mensajes en la cola.'}
        </p>
      ) : (
        <div
          aria-busy={reloading}
          className={`overflow-x-auto rounded-lg border bg-card transition-opacity ${reloading ? 'opacity-60' : ''}`}
        >
          <table className="w-full text-sm">
            <thead>
              <tr className={tableHeaderRowClassName}>
                <th className={tableHeadCellClassName} aria-label="Detalle" />
                <SortableHeader column="status" sort={sort} onSort={onSort}>Estado</SortableHeader>
                <SortableHeader column="channel" sort={sort} onSort={onSort}>Canal</SortableHeader>
                <th className={tableHeadCellClassName}>Destinatario</th>
                <th className={tableHeadCellClassName}>Asunto</th>
                <th className={tableHeadCellClassName}>Organización</th>
                <SortableHeader column="attempts" sort={sort} onSort={onSort}>Intentos</SortableHeader>
                <SortableHeader column="created" sort={sort} onSort={onSort}>Creado</SortableHeader>
                <th className={tableHeadCellRightClassName}>Acciones</th>
              </tr>
            </thead>
            <tbody>
              {safe.items.map((m) => {
                const open = expanded === m.id
                return (
                  <Fragment key={m.id}>
                    <tr className={tableDataRowClassName}>
                      <td className="px-2 py-2.5 lg:py-3">
                        <Button
                          type="button"
                          variant="ghost"
                          size="icon"
                          aria-expanded={open}
                          aria-label={open ? 'Ocultar detalle' : 'Ver detalle'}
                          onClick={() => setExpanded(open ? null : m.id)}
                        >
                          {open ? <ChevronDown className="size-4" aria-hidden /> : <ChevronRight className="size-4" aria-hidden />}
                        </Button>
                      </td>
                      <td className="px-4 py-2.5 lg:py-3">
                        <Badge variant="outline" className={cn(semanticBadge[outboxStatusVariant(m.status)])}>
                          {outboxStatusLabel(m.status)}
                        </Badge>
                      </td>
                      <td className="px-4 py-2.5 lg:py-3">{outboxChannelLabel(m.channel)}</td>
                      <td className="px-4 py-2.5 font-mono text-xs lg:py-3">{m.recipient}</td>
                      <td className="max-w-64 truncate px-4 py-2.5 lg:py-3" title={m.subject}>
                        {m.subject || '—'}
                      </td>
                      <td className="px-4 py-2.5 text-muted-foreground lg:py-3">{m.orgName || m.orgId}</td>
                      <td className="px-4 py-2.5 tabular-nums text-muted-foreground lg:py-3">
                        {m.attempts}/{safe.maxAttempts}
                      </td>
                      <td className="px-4 py-2.5 text-muted-foreground lg:py-3">{formatQuotationDateTime(m.createdAt)}</td>
                      <td className="px-4 py-2.5 lg:py-3">
                        <div className="flex justify-end">
                          {m.canRetry ? <RetryButton message={m} status={safe.status} page={safe.page} /> : null}
                        </div>
                      </td>
                    </tr>
                    {open ? (
                      <tr className="border-b bg-muted/30">
                        <td />
                        <td colSpan={8} className="px-4 py-3 text-xs">
                          <dl className="grid gap-x-6 gap-y-1 sm:grid-cols-[auto_1fr]">
                            <dt className="text-muted-foreground">Último error</dt>
                            <dd className="break-words font-mono">{m.lastError || '—'}</dd>
                            {m.nextAttemptAt ? (
                              <>
                                <dt className="text-muted-foreground">Próximo intento</dt>
                                <dd>{formatQuotationDateTime(m.nextAttemptAt)}</dd>
                              </>
                            ) : null}
                            {m.sentAt ? (
                              <>
                                <dt className="text-muted-foreground">Enviado</dt>
                                <dd>{formatQuotationDateTime(m.sentAt)}</dd>
                              </>
                            ) : null}
                            <dt className="text-muted-foreground">Id</dt>
                            <dd className="font-mono">{m.id}</dd>
                          </dl>
                        </td>
                      </tr>
                    ) : null}
                  </Fragment>
                )
              })}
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
