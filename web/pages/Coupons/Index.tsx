import type { ReactNode } from 'react'
import { Head, Link, router } from '@inertiajs/react'
import { Plus, Ticket } from 'lucide-react'
import AppLayout from '@/layouts/AppLayout'
import { PageHeader } from '@/components/page-header'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  couponDiscountLabel,
  couponMinSubtotalLabel,
  couponStatusLabel,
  couponStatusTone,
  couponUsesLabel,
  couponValidityLabel,
  type CouponDTO,
} from '@/lib/coupons'
import { semanticBadge } from '@/lib/semantic-styles'
import { tableDataRowClassName, tableHeaderRowClassName } from '@/lib/table-styles'
import type { PageProps } from '@/types'

type Props = PageProps<{ coupons: CouponDTO[] }>

function Index({ coupons }: Props) {
  const list = coupons ?? []
  return (
    <>
      <Head title="Cupones" />
      <PageHeader
        title="Cupones"
        description="Códigos de descuento que tus clientes escriben en el Resumen antes de pagar."
        actions={
          <Button asChild>
            <Link href="/coupons/new">
              <Plus className="size-4" aria-hidden /> Nuevo cupón
            </Link>
          </Button>
        }
      />
      {list.length === 0 ? (
        <div className="max-w-xl rounded-lg border p-6">
          <Ticket className="mb-3 size-5 text-muted-foreground" aria-hidden />
          <p className="text-sm">Aún no tienes cupones. Crea el primero para ofrecer un descuento.</p>
        </div>
      ) : (
        <div className="overflow-x-auto rounded-lg border">
          <table className="w-full text-sm">
            <thead>
              <tr className={tableHeaderRowClassName}>
                <th className="px-3 py-2 text-left font-medium">Código</th>
                <th className="px-3 py-2 text-left font-medium">Descuento</th>
                <th className="px-3 py-2 text-right font-medium">Compra mínima</th>
                <th className="px-3 py-2 text-right font-medium">Usos</th>
                <th className="px-3 py-2 text-left font-medium">Vigencia</th>
                <th className="px-3 py-2 text-left font-medium">Estado</th>
                <th className="px-3 py-2 text-right font-medium">Acciones</th>
              </tr>
            </thead>
            <tbody>
              {list.map((c) => (
                <tr key={c.id} className={tableDataRowClassName}>
                  <td className="px-3 py-2 font-mono text-xs">{c.code}</td>
                  <td className="px-3 py-2">{couponDiscountLabel(c.kind, c.value)}</td>
                  <td className="px-3 py-2 text-right tabular-nums">
                    {couponMinSubtotalLabel(c.minSubtotal)}
                  </td>
                  <td className="px-3 py-2 text-right tabular-nums">
                    {couponUsesLabel(c.uses, c.maxUses)}
                    {c.testUses > 0 ? (
                      <p className="text-xs text-muted-foreground">{c.testUses} en modo de prueba</p>
                    ) : null}
                  </td>
                  <td className="px-3 py-2 text-xs text-muted-foreground">{couponValidityLabel(c.startsAt, c.endsAt)}</td>
                  <td className="px-3 py-2">
                    <Badge variant="outline" className={semanticBadge[couponStatusTone(c.status)]}>
                      {couponStatusLabel(c.status)}
                    </Badge>
                  </td>
                  <td className="px-3 py-2">
                    <div className="flex justify-end gap-2">
                      <Button asChild variant="outline" size="sm">
                        <Link href={`/coupons/${c.id}/edit`}>Editar</Link>
                      </Button>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        onClick={() =>
                          router.post(`/coupons/${c.id}/${c.enabled ? 'disable' : 'enable'}`, {}, { preserveScroll: true })
                        }
                      >
                        {c.enabled ? 'Deshabilitar' : 'Habilitar'}
                      </Button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </>
  )
}

Index.layout = (page: ReactNode) => <AppLayout>{page}</AppLayout>
export default Index
