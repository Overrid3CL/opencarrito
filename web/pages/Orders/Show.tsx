import type { ReactNode } from 'react'
import { Head } from '@inertiajs/react'
import AppLayout from '@/layouts/AppLayout'
import { PageHeader } from '@/components/page-header'
import { Badge } from '@/components/ui/badge'
import { formatCLP } from '@/lib/clp'
import { formatQuotationDateTime } from '@/lib/format-datetime'
import {
  NO_PAYMENTS_MESSAGE,
  TEST_ORDER_NOTICE,
  orderStatusLabel,
  paymentEventKindLabel,
  paymentSourceLabel,
  paymentStatusLabel,
  reviewReasonLabel,
  shippingMethodLabel,
} from '@/lib/orders'
import { tableDataRowClassName, tableHeaderRowClassName } from '@/lib/table-styles'
import type { PageProps } from '@/types'

type Item = {
  id: string
  name: string
  unitPrice: number
  quantity: number
  total: number
  imageUrl: string
  url: string
}

type Address = {
  line1: string
  line2: string
  comuna: string
  region: string
  regionName: string
}

type OrderDetail = {
  id: string
  number: number
  status: string
  livemode: boolean
  currency: string
  subtotal: number
  shippingTotal: number
  total: number
  taxIncluded: number
  items: Item[]
  shippingMethod: string
  createdAt: string
  expiresAt: string
  paidAt?: string
  lastPaymentStatus?: string
  customer: { email: string; name: string; phone: string; rut: string }
  address?: Address
  originHost: string
  needsReview: boolean
  reviewReason?: string
}

type PanelEvent = {
  source: string
  kind: string
  fromStatus: string
  toStatus: string
  providerStatus: string
  createdAt: string
}

type PanelPayment = {
  id: string
  attempt: number
  gateway: string
  status: string
  amount: number
  currency: string
  failureReason: string
  providerRef: string
  createdAt: string
  updatedAt: string
  expiresAt: string
  paidAt?: string
  events: PanelEvent[]
}

type Props = PageProps<{
  order: OrderDetail
  payments: PanelPayment[]
}>

function Show({ order, payments }: Props) {
  const attempts = payments ?? []
  return (
    <>
      <Head title={`Pedido ${order.number}`} />
      <PageHeader
        title={`Pedido ${order.number}`}
        description={orderStatusLabel(order.status)}
        breadcrumbContext={{ orderNumber: order.number }}
      />

      <div className="mb-6 flex flex-wrap items-center gap-2">
        <Badge variant="outline">{orderStatusLabel(order.status)}</Badge>
        {order.needsReview ? <Badge variant="destructive">Requiere revisión</Badge> : null}
      </div>

      {!order.livemode ? (
        <p role="status" className="mb-4 rounded-lg border bg-muted px-4 py-3 text-sm">
          {TEST_ORDER_NOTICE}
        </p>
      ) : null}

      {order.needsReview ? (
        <div
          role="alert"
          className="mb-6 rounded-lg border border-destructive/40 bg-destructive/10 px-4 py-3 text-sm"
        >
          <p className="font-medium text-destructive">Este pedido requiere revisión</p>
          <p className="mt-1">{reviewReasonLabel(order.reviewReason ?? '')}</p>
        </div>
      ) : null}

      <div className="grid gap-6 lg:grid-cols-[minmax(0,2fr)_minmax(16rem,1fr)]">
        <section className="space-y-3">
          <h2 className="text-sm font-medium">Líneas</h2>
          <div className="overflow-x-auto rounded-lg border">
            <table className="w-full text-sm">
              <thead>
                <tr className={tableHeaderRowClassName}>
                  <th className="px-3 py-2 text-left font-medium">Producto</th>
                  <th className="px-3 py-2 text-right font-medium">Precio</th>
                  <th className="px-3 py-2 text-right font-medium">Cantidad</th>
                  <th className="px-3 py-2 text-right font-medium">Total</th>
                </tr>
              </thead>
              <tbody>
                {order.items.map((item) => (
                  <tr key={item.id} className={tableDataRowClassName}>
                    <td className="px-3 py-2">{item.name}</td>
                    <td className="px-3 py-2 text-right tabular-nums">
                      {formatCLP(item.unitPrice)}
                    </td>
                    <td className="px-3 py-2 text-right tabular-nums">{item.quantity}</td>
                    <td className="px-3 py-2 text-right tabular-nums">{formatCLP(item.total)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <dl className="grid grid-cols-2 gap-y-1 text-sm sm:max-w-xs sm:ml-auto">
            <dt className="text-muted-foreground">Subtotal</dt>
            <dd className="text-right tabular-nums">{formatCLP(order.subtotal)}</dd>
            <dt className="text-muted-foreground">Envío</dt>
            <dd className="text-right tabular-nums">{formatCLP(order.shippingTotal)}</dd>
            <dt className="font-medium">Total</dt>
            <dd className="text-right font-medium tabular-nums">{formatCLP(order.total)}</dd>
            <dt className="text-muted-foreground">IVA incluido</dt>
            <dd className="text-right tabular-nums">{formatCLP(order.taxIncluded)}</dd>
          </dl>
        </section>

        <div className="space-y-6">
          <section className="space-y-2">
            <h2 className="text-sm font-medium">Comprador</h2>
            <dl className="space-y-1 text-sm">
              <div>
                <dt className="text-muted-foreground">Nombre</dt>
                <dd>{order.customer.name}</dd>
              </div>
              <div>
                <dt className="text-muted-foreground">Correo</dt>
                <dd>{order.customer.email}</dd>
              </div>
              {order.customer.phone ? (
                <div>
                  <dt className="text-muted-foreground">Teléfono</dt>
                  <dd>{order.customer.phone}</dd>
                </div>
              ) : null}
              {order.customer.rut ? (
                <div>
                  <dt className="text-muted-foreground">RUT</dt>
                  <dd>{order.customer.rut}</dd>
                </div>
              ) : null}
            </dl>
          </section>

          <section className="space-y-2">
            <h2 className="text-sm font-medium">Entrega</h2>
            <p className="text-sm">{shippingMethodLabel(order.shippingMethod)}</p>
            {order.address ? (
              <address className="text-sm not-italic">
                {order.address.line1}
                {order.address.line2 ? (
                  <>
                    <br />
                    {order.address.line2}
                  </>
                ) : null}
                <br />
                {order.address.comuna}, {order.address.regionName}
              </address>
            ) : null}
          </section>

          <section className="space-y-1 text-sm">
            <h2 className="text-sm font-medium">Fechas</h2>
            <p>Creado {formatQuotationDateTime(order.createdAt)}</p>
            <p>Vence {formatQuotationDateTime(order.expiresAt)}</p>
            {order.paidAt ? <p>Pagado {formatQuotationDateTime(order.paidAt)}</p> : null}
            {order.originHost ? (
              <p className="text-muted-foreground">Origen {order.originHost}</p>
            ) : null}
          </section>
        </div>
      </div>

      <section className="mt-8 space-y-4">
        <h2 className="text-sm font-medium">Pagos</h2>
        {attempts.length === 0 ? (
          <p className="text-sm text-muted-foreground">{NO_PAYMENTS_MESSAGE}</p>
        ) : (
          <ol className="space-y-4">
            {attempts.map((payment) => (
              <li key={payment.id} className="rounded-lg border p-4">
                <div className="flex flex-wrap items-baseline justify-between gap-2">
                  <p className="text-sm font-medium">
                    Intento {payment.attempt}
                    <span className="ml-2 font-normal text-muted-foreground">
                      {payment.gateway}
                    </span>
                  </p>
                  <p className="text-sm">{paymentStatusLabel(payment.status)}</p>
                </div>
                <dl className="mt-3 grid gap-x-6 gap-y-1 text-sm sm:grid-cols-2">
                  <div>
                    <dt className="text-muted-foreground">Monto</dt>
                    <dd className="tabular-nums">{formatCLP(payment.amount)}</dd>
                  </div>
                  <div>
                    <dt className="text-muted-foreground">Referencia</dt>
                    <dd>{payment.providerRef || '—'}</dd>
                  </div>
                  <div>
                    <dt className="text-muted-foreground">Creado</dt>
                    <dd>{formatQuotationDateTime(payment.createdAt)}</dd>
                  </div>
                  {payment.paidAt ? (
                    <div>
                      <dt className="text-muted-foreground">Pagado</dt>
                      <dd>{formatQuotationDateTime(payment.paidAt)}</dd>
                    </div>
                  ) : null}
                  {payment.failureReason ? (
                    <div>
                      <dt className="text-muted-foreground">Motivo</dt>
                      <dd>{payment.failureReason}</dd>
                    </div>
                  ) : null}
                </dl>
                {payment.events.length > 0 ? (
                  <ol className="mt-4 space-y-2 border-t pt-3 text-sm">
                    {payment.events.map((event) => (
                      <li key={`${event.createdAt}-${event.kind}-${event.toStatus}`}>
                        <span className="text-muted-foreground">
                          {formatQuotationDateTime(event.createdAt)}
                        </span>{' '}
                        {paymentEventKindLabel(event.kind)} · {paymentSourceLabel(event.source)}
                        {event.fromStatus || event.toStatus
                          ? ` · ${event.fromStatus ? paymentStatusLabel(event.fromStatus) : '—'} → ${event.toStatus ? paymentStatusLabel(event.toStatus) : '—'}`
                          : ''}
                        {event.providerStatus ? ` · pasarela ${event.providerStatus}` : ''}
                      </li>
                    ))}
                  </ol>
                ) : null}
              </li>
            ))}
          </ol>
        )}
      </section>
    </>
  )
}

Show.layout = (page: ReactNode) => <AppLayout>{page}</AppLayout>
export default Show
