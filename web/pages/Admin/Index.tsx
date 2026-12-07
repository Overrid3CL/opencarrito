import { Head, Link } from '@inertiajs/react'
import { Shield } from 'lucide-react'
import AppLayout from '@/layouts/AppLayout'
import { PageHeader } from '@/components/page-header'
import { AdminTabs } from '@/components/admin/admin-tabs'
import { adminUserLabel } from '@/lib/admin'
import { formatQuotationDate } from '@/lib/format-datetime'
import {
  surfacePanelClassName,
  tableDataRowClassName,
  tableHeadCellClassName,
  tableHeaderRowClassName,
  tableLinkClassName,
} from '@/lib/table-styles'
import type { AdminOverviewDTO, PageProps } from '@/types'

type Props = PageProps<{ overview: AdminOverviewDTO }>

function Kpi({ label, value, hint }: { label: string; value: number; hint?: string }) {
  return (
    <div className={`${surfacePanelClassName} p-4`}>
      <p className="text-sm text-muted-foreground">{label}</p>
      <p className="mt-1 text-2xl font-semibold tabular-nums">{value}</p>
      {hint ? <p className="mt-1 text-xs text-muted-foreground">{hint}</p> : null}
    </div>
  )
}

function Index({ overview }: Props) {
  const recentHint = `últimos ${overview.recentDays} días`
  return (
    <>
      <Head title="Administración" />
      <PageHeader
        title="Administración"
        icon={<Shield className="size-5" aria-hidden />}
        description="Panel de la plataforma: organizaciones y usuarios de todos los tenants."
        breadcrumbs={[{ label: 'Administración' }]}
      />
      <AdminTabs />

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <Kpi label="Organizaciones" value={overview.organizations} hint={`+${overview.newOrganizations} en ${recentHint}`} />
        <Kpi label="Usuarios" value={overview.users} hint={`+${overview.newUsers} en ${recentHint}`} />
        <Kpi label="Cuentas bloqueadas" value={overview.lockedUsers} />
      </div>

      <div className="mt-8 grid gap-6 lg:grid-cols-2">
        <section>
          <h2 className="mb-3 text-sm font-medium">Altas recientes: organizaciones</h2>
          <div className="overflow-x-auto rounded-lg border bg-card">
            <table className="w-full text-sm">
              <thead>
                <tr className={tableHeaderRowClassName}>
                  <th className={tableHeadCellClassName}>Organización</th>
                  <th className={tableHeadCellClassName}>Alta</th>
                </tr>
              </thead>
              <tbody>
                {overview.recentOrganizations.map((o) => (
                  <tr key={o.id} className={tableDataRowClassName}>
                    <td className="px-4 py-2.5">
                      <Link href={`/admin/organizations/${o.id}`} className={tableLinkClassName}>
                        {o.name}
                      </Link>
                      <p className="text-xs text-muted-foreground">{o.slug}</p>
                    </td>
                    <td className="px-4 py-2.5 text-muted-foreground">{formatQuotationDate(o.createdAt)}</td>
                  </tr>
                ))}
                {overview.recentOrganizations.length === 0 ? (
                  <tr>
                    <td colSpan={2} className="px-4 py-6 text-center text-muted-foreground">
                      Sin organizaciones.
                    </td>
                  </tr>
                ) : null}
              </tbody>
            </table>
          </div>
        </section>

        <section>
          <h2 className="mb-3 text-sm font-medium">Altas recientes: usuarios</h2>
          <div className="overflow-x-auto rounded-lg border bg-card">
            <table className="w-full text-sm">
              <thead>
                <tr className={tableHeaderRowClassName}>
                  <th className={tableHeadCellClassName}>Usuario</th>
                  <th className={tableHeadCellClassName}>Organizaciones</th>
                  <th className={tableHeadCellClassName}>Alta</th>
                </tr>
              </thead>
              <tbody>
                {overview.recentUsers.map((u) => (
                  <tr key={u.id} className={tableDataRowClassName}>
                    <td className="px-4 py-2.5">
                      <span className="font-medium">{adminUserLabel(u)}</span>
                      {u.displayName ? <p className="text-xs text-muted-foreground">{u.email}</p> : null}
                    </td>
                    <td className="px-4 py-2.5 text-muted-foreground">{u.organizationCount}</td>
                    <td className="px-4 py-2.5 text-muted-foreground">{formatQuotationDate(u.createdAt)}</td>
                  </tr>
                ))}
                {overview.recentUsers.length === 0 ? (
                  <tr>
                    <td colSpan={3} className="px-4 py-6 text-center text-muted-foreground">
                      Sin usuarios.
                    </td>
                  </tr>
                ) : null}
              </tbody>
            </table>
          </div>
        </section>
      </div>
    </>
  )
}

Index.layout = (page: React.ReactNode) => <AppLayout>{page}</AppLayout>
export default Index
