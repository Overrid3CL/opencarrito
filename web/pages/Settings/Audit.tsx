import { Head, Link, router } from '@inertiajs/react'
import { Download, LifeBuoy, ScrollText } from 'lucide-react'
import { useState } from 'react'
import { ListPagination } from '@/components/list-pagination'
import { PageHeader } from '@/components/page-header'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import SettingsLayout from '@/layouts/SettingsLayout'
import {
  EMPTY_AUDIT_FILTERS,
  type AuditActorOption,
  type AuditEntryDTO,
  type AuditFilters,
  auditActionLabel,
  auditActorLabel,
  auditDetails,
  auditEntityHref,
  auditEntityTypeLabel,
  buildAuditExportHref,
  buildAuditParams,
  hasAuditFilters,
  normalizeAuditRange,
} from '@/lib/audit'
import { DEFAULT_LIST_PAGE_SIZE } from '@/lib/list-pagination'
import { formatQuotationDate, formatQuotationTime } from '@/lib/format-datetime'
import {
  tableDataRowClassName,
  tableHeadCellClassName,
  tableHeaderRowClassName,
  tableLinkClassName,
} from '@/lib/table-styles'
import type { PageProps } from '@/types'

type Props = PageProps<{
  list: {
    items: AuditEntryDTO[]
    total: number
    page: number
    pageSize: number
    action: string
    actor: string
    from: string
    to: string
  }
  actions: string[]
  actors: AuditActorOption[]
  exportMaxRows: number
}>

const ALL = '__all__'

function Audit({ list, actions, actors, exportMaxRows }: Props) {
  const applied: AuditFilters = {
    action: list.action,
    actor: list.actor,
    from: list.from,
    to: list.to,
  }
  const [draft, setDraft] = useState<AuditFilters>(applied)

  const go = (filters: AuditFilters, page = 1, pageSize = list.pageSize) => {
    router.get('/settings/audit', buildAuditParams(normalizeAuditRange(filters), page, pageSize), {
      preserveState: true,
      preserveScroll: true,
    })
  }

  const update = (patch: Partial<AuditFilters>) => {
    const next = { ...draft, ...patch }
    setDraft(next)
    go(next)
  }

  const clear = () => {
    setDraft(EMPTY_AUDIT_FILTERS)
    go(EMPTY_AUDIT_FILTERS)
  }

  const filtered = hasAuditFilters(applied)
  const items = list.items ?? []

  return (
    <>
      <Head title="Configuración — Auditoría" />
      <PageHeader
        title="Auditoría"
        icon={<ScrollText className="size-5" aria-hidden />}
        description="Quién hizo qué en tu organización: miembros, configuración, impuestos, clientes y suscripción."
      />

      <div className="mb-6 flex flex-wrap items-end gap-3">
        <div className="grid gap-1.5">
          <Label htmlFor="audit-action">Acción</Label>
          <Select
            value={draft.action || ALL}
            onValueChange={(v) => update({ action: v === ALL ? '' : v })}
          >
            <SelectTrigger id="audit-action" className="w-64 bg-background">
              <SelectValue placeholder="Todas" />
            </SelectTrigger>
            <SelectContent>
              <SelectGroup>
                <SelectItem value={ALL}>Todas</SelectItem>
                {actions.map((code) => (
                  <SelectItem key={code} value={code}>
                    {auditActionLabel(code)}
                  </SelectItem>
                ))}
              </SelectGroup>
            </SelectContent>
          </Select>
        </div>
        <div className="grid gap-1.5">
          <Label htmlFor="audit-actor">Actor</Label>
          <Select
            value={draft.actor || ALL}
            onValueChange={(v) => update({ actor: v === ALL ? '' : v })}
          >
            <SelectTrigger id="audit-actor" className="w-64 bg-background">
              <SelectValue placeholder="Todos" />
            </SelectTrigger>
            <SelectContent>
              <SelectGroup>
                <SelectItem value={ALL}>Todos</SelectItem>
                {actors.map((actor) => (
                  <SelectItem key={actor.id} value={actor.id}>
                    {auditActorLabel({ actorType: actor.type, actorLabel: actor.label })}
                  </SelectItem>
                ))}
              </SelectGroup>
            </SelectContent>
          </Select>
        </div>
        <div className="grid gap-1.5">
          <Label htmlFor="audit-from">Desde</Label>
          <Input
            id="audit-from"
            type="date"
            className="w-40 bg-background"
            value={draft.from}
            max={draft.to || undefined}
            onChange={(e) => update({ from: e.target.value })}
          />
        </div>
        <div className="grid gap-1.5">
          <Label htmlFor="audit-to">Hasta</Label>
          <Input
            id="audit-to"
            type="date"
            className="w-40 bg-background"
            value={draft.to}
            min={draft.from || undefined}
            onChange={(e) => update({ to: e.target.value })}
          />
        </div>
        {filtered ? (
          <Button type="button" variant="ghost" onClick={clear}>
            Limpiar filtros
          </Button>
        ) : null}
        <Button asChild variant="outline" className="ml-auto">
          <a href={buildAuditExportHref(applied)} download>
            <Download className="size-4" aria-hidden />
            Exportar CSV
          </a>
        </Button>
      </div>
      <p className="-mt-4 mb-6 text-xs text-muted-foreground">
        La exportación incluye los eventos filtrados (hasta {exportMaxRows.toLocaleString('es-CL')} filas, los
        más recientes primero).
      </p>

      {items.length === 0 ? (
        <div className="rounded-lg border border-dashed bg-card p-8 text-center text-sm text-muted-foreground">
          {filtered
            ? 'No hay eventos que coincidan con los filtros.'
            : 'Aún no hay eventos registrados. Las acciones administrativas aparecerán aquí.'}
        </div>
      ) : (
        <div className="overflow-x-auto rounded-lg border bg-card">
          <table className="w-full text-sm">
            <thead>
              <tr className={tableHeaderRowClassName}>
                <th className={tableHeadCellClassName}>Fecha</th>
                <th className={tableHeadCellClassName}>Actor</th>
                <th className={tableHeadCellClassName}>Acción</th>
                <th className={tableHeadCellClassName}>Entidad</th>
                <th className={tableHeadCellClassName}>IP</th>
              </tr>
            </thead>
            <tbody>
              {items.map((entry) => {
                const href = auditEntityHref(entry.entityType, entry.entityId, entry.action)
                const details = auditDetails(entry)
                const entityName = entry.entityLabel || auditEntityTypeLabel(entry.entityType)
                return (
                  <tr key={entry.id} className={tableDataRowClassName}>
                    <td className="whitespace-nowrap px-4 py-2.5 text-muted-foreground lg:py-3">
                      {formatQuotationDate(entry.occurredAt)} {formatQuotationTime(entry.occurredAt)}
                    </td>
                    <td className="px-4 py-2.5 lg:py-3">
                      <span>{auditActorLabel(entry)}</span>
                      {entry.viaSupport ? (
                        <span className="ml-2 inline-flex items-center gap-1 rounded-full bg-amber-100 px-2 py-0.5 text-xs text-amber-800 dark:bg-amber-950 dark:text-amber-200">
                          <LifeBuoy className="size-3" aria-hidden />
                          vía soporte
                        </span>
                      ) : null}
                    </td>
                    <td className="px-4 py-2.5 lg:py-3">
                      <p>{auditActionLabel(entry.action)}</p>
                      {details ? <p className="text-xs text-muted-foreground">{details}</p> : null}
                    </td>
                    <td className="px-4 py-2.5 lg:py-3">
                      {href ? (
                        <Link href={href} className={tableLinkClassName}>
                          {entityName}
                        </Link>
                      ) : (
                        <span className="text-muted-foreground">{entityName || '—'}</span>
                      )}
                    </td>
                    <td className="whitespace-nowrap px-4 py-2.5 font-mono text-xs text-muted-foreground lg:py-3">
                      {entry.ip || '—'}
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      )}

      {items.length > 0 ? (
        <ListPagination
          page={list.page}
          pageSize={list.pageSize ?? DEFAULT_LIST_PAGE_SIZE}
          total={list.total}
          onPageChange={(page) => go(applied, page)}
          onPageSizeChange={(size) => go(applied, 1, size)}
        />
      ) : null}
    </>
  )
}

Audit.layout = (page: React.ReactNode) => <SettingsLayout>{page}</SettingsLayout>

export default Audit
