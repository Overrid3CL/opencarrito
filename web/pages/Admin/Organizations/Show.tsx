import { Head } from '@inertiajs/react'
import { Building2 } from 'lucide-react'
import AppLayout from '@/layouts/AppLayout'
import { PageHeader } from '@/components/page-header'
import { AdminTabs } from '@/components/admin/admin-tabs'
import { ImpersonateButton } from '@/components/admin/impersonate-button'
import { Badge } from '@/components/ui/badge'
import {
  adminOrgRoleLabel,
  adminPlatformActionLabel,
  adminUserLabel,
} from '@/lib/admin'
import { formatQuotationDate } from '@/lib/format-datetime'
import {
  surfacePanelClassName,
  tableDataRowClassName,
  tableHeadCellClassName,
  tableHeadCellRightClassName,
  tableHeaderRowClassName,
} from '@/lib/table-styles'
import type { AdminOrgDetailDTO, PageProps } from '@/types'

type Props = PageProps<{ organization: AdminOrgDetailDTO }>

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div>
      <dt className="text-xs text-muted-foreground">{label}</dt>
      <dd className="mt-0.5 text-sm">{children || '—'}</dd>
    </div>
  )
}

function Show({ organization }: Props) {
  const { org, members, enabledModules, platformActions } = organization
  return (
    <>
      <Head title={`Administración — ${org.name}`} />
      <PageHeader
        title={org.name}
        icon={<Building2 className="size-5" aria-hidden />}
        description="Detalle de la organización y sus miembros."
        breadcrumbs={[
          { label: 'Administración', href: '/admin' },
          { label: 'Organizaciones', href: '/admin/organizations' },
          { label: org.name },
        ]}
      />
      <AdminTabs />

      <section className={`${surfacePanelClassName} p-4`}>
        <h2 className="mb-3 text-sm font-medium">Datos</h2>
        <dl className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <Field label="Slug">{org.slug}</Field>
          <Field label="Razón social">{organization.legalName}</Field>
          <Field label="Creada por">{organization.createdByEmail}</Field>
          <Field label="Alta">{formatQuotationDate(org.createdAt)}</Field>
        </dl>
      </section>

      {platformActions.length > 0 ? (
        <section className="mt-6" data-testid="org-platform-actions">
          <h2 className="mb-3 text-sm font-medium">Acciones de soporte recientes</h2>
          <ul className="divide-y rounded-lg border bg-card text-sm">
            {platformActions.map((a) => (
              <li key={`${a.action}-${a.occurredAt}`} className="flex flex-wrap items-baseline justify-between gap-2 px-4 py-2.5">
                <span>
                  <span className="font-medium">{adminPlatformActionLabel(a.action)}</span>
                  <span className="text-muted-foreground"> · {a.actorEmail}</span>
                  {a.reason ? <span className="text-muted-foreground"> · «{a.reason}»</span> : null}
                </span>
                <span className="text-xs text-muted-foreground">{formatQuotationDate(a.occurredAt)}</span>
              </li>
            ))}
          </ul>
        </section>
      ) : null}

      <section className="mt-6">
        <h2 className="mb-3 text-sm font-medium">Miembros ({members.length})</h2>
        <div className="overflow-x-auto rounded-lg border bg-card">
          <table className="w-full text-sm">
            <thead>
              <tr className={tableHeaderRowClassName}>
                <th className={tableHeadCellClassName}>Usuario</th>
                <th className={tableHeadCellClassName}>Rol en la organización</th>
                <th className={tableHeadCellClassName}>Desde</th>
                <th className={tableHeadCellRightClassName}>Soporte</th>
              </tr>
            </thead>
            <tbody>
              {members.map((m) => (
                <tr key={m.userId} className={tableDataRowClassName}>
                  <td className="px-4 py-2.5">
                    <span className="font-medium">{adminUserLabel(m)}</span>
                    {m.displayName ? <p className="text-xs text-muted-foreground">{m.email}</p> : null}
                  </td>
                  <td className="px-4 py-2.5 text-muted-foreground">{adminOrgRoleLabel(m.role)}</td>
                  <td className="px-4 py-2.5 text-muted-foreground">{formatQuotationDate(m.joinedAt)}</td>
                  <td className="px-4 py-2.5 text-right">
                    {m.canImpersonate ? <ImpersonateButton userId={m.userId} label={adminUserLabel(m)} /> : null}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      <div className="mt-6">
        <section>
          <h2 className="mb-3 text-sm font-medium">Módulos activos</h2>
          {enabledModules.length === 0 ? (
            <p className="text-sm text-muted-foreground">Sin módulos opcionales activos.</p>
          ) : (
            <div className="flex flex-wrap gap-2">
              {enabledModules.map((code) => (
                <Badge key={code} variant="secondary">
                  {code}
                </Badge>
              ))}
            </div>
          )}
        </section>
      </div>
    </>
  )
}

Show.layout = (page: React.ReactNode) => <AppLayout>{page}</AppLayout>
export default Show
