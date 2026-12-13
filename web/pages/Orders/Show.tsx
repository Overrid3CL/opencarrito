import { useState, type ReactNode } from 'react'
import { Head } from '@inertiajs/react'
import AppLayout from '@/layouts/AppLayout'
import { PageHeader } from '@/components/page-header'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { formatCLP } from '@/lib/clp'
import { discountAmountLabel, orderDiscountLabel } from '@/lib/coupons'
import { formatQuotationDateTime } from '@/lib/format-datetime'
import { formatWeight } from '@/lib/shipping'
import { chosenOptionsText, type ChosenOption } from '@/lib/product-options'
import {
  INVOICE_CARD_TITLE,
  NO_PAYMENTS_MESSAGE,
  TEST_ORDER_NOTICE,
  fulfillmentActionLabel,
  formatRut,
  fulfillmentLabel,
  orderStatusLabel,
  paymentEventKindLabel,
  paymentSourceLabel,
  paymentStatusLabel,
  reviewReasonLabel,
  shippingMethodLabel,
} from '@/lib/orders'
import { tableDataRowClassName, tableHeaderRowClassName } from '@/lib/table-styles'
import type { PageProps } from '@/types'
import { CancelDialog } from './CancelDialog'
import { FulfillDialog } from './FulfillDialog'

type Item = {
  id: string
  name: string
  unitPrice: number
  quantity: number
  options: ChosenOption[]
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

type Invoice = {
  businessName: string
  rut: string
  activity: string
  line1: string
  comuna: string
  region: string
  regionName: string
}

type Tracking = {
  carrier: string
  number: string
  url: string
}

type OrderDetail = {
  id: string
  number: number
  status: string
  livemode: boolean
  currency: string
  subtotal: number
  discountTotal: number
  couponCode: string
  shippingTotal: number
  shippingZone?: string
  shippingWeightGrams?: number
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
  invoice: Invoice | null
  originHost: string
  needsReview: boolean
  reviewReason?: string
  fulfillmentStatus: string
  fulfilledAt?: string
  tracking: Tracking | null
  cancelledAt?: string
  cancelReason?: string
  can: { cancel: boolean; fulfill: boolean; editTracking: boolean }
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
  const [cancelOpen, setCancelOpen] = useState(false)
  const [fulfillOpen, setFulfillOpen] = useState(false)
  const [trackingOpen, setTrackingOpen] = useState(false)
  const deliveryLabel = fulfillmentLabel(
    order.status,
    order.fulfillmentStatus,
    order.shippingMethod,
  )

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
        {order.can.fulfill ? (
          <Button size="sm" onClick={() => setFulfillOpen(true)}>
            {fulfillmentActionLabel(order.shippingMethod)}
          </Button>
        ) : null}
        {order.can.editTracking ? (
          <Button size="sm" variant="outline" onClick={() => setTrackingOpen(true)}>
            Editar seguimiento
          </Button>
        ) : null}
        {order.can.cancel ? (
          <Button size="sm" variant="destructive" onClick={() => setCancelOpen(true)}>
            Cancelar pedido
          </Button>
        ) : null}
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
                  // El mismo producto puede ir en varias líneas; lo elegido las distingue.
                  <tr key={`${item.id}|${chosenOptionsText(item.options)}`} className={tableDataRowClassName}>
                    <td className="px-3 py-2">
                      {item.name}
                      {item.options.length > 0 ? (
                        <p className="text-xs text-muted-foreground">{chosenOptionsText(item.options)}</p>
                      ) : null}
                    </td>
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
            {order.discountTotal > 0 ? (
              <>
                <dt className="text-muted-foreground">{orderDiscountLabel(order.couponCode)}</dt>
                <dd className="text-right tabular-nums">{discountAmountLabel(order.discountTotal)}</dd>
              </>
            ) : null}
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

          {order.invoice ? (
            <section className="space-y-2" aria-labelledby="invoice-title">
              <h2 id="invoice-title" className="text-sm font-medium">
                {INVOICE_CARD_TITLE}
              </h2>
              <dl className="space-y-1 text-sm">
                <div>
                  <dt className="text-muted-foreground">Razón social</dt>
                  <dd>{order.invoice.businessName}</dd>
                </div>
                <div>
                  <dt className="text-muted-foreground">RUT</dt>
                  <dd>{formatRut(order.invoice.rut)}</dd>
                </div>
                <div>
                  <dt className="text-muted-foreground">Giro</dt>
                  <dd>{order.invoice.activity}</dd>
                </div>
                <div>
                  <dt className="text-muted-foreground">Dirección</dt>
                  <dd>
                    {order.invoice.line1}
                    <br />
                    {order.invoice.comuna}, {order.invoice.regionName}
                  </dd>
                </div>
              </dl>
            </section>
          ) : null}

          <section className="space-y-2">
            <h2 className="text-sm font-medium">Entrega</h2>
            <p className="text-sm">{shippingMethodLabel(order.shippingMethod)}</p>
            {order.shippingZone ? (
              <p className="text-sm text-muted-foreground">
                Zona {order.shippingZone} · {formatWeight(order.shippingWeightGrams ?? 0)}
              </p>
            ) : null}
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
            {order.status === 'paid' ? (
              <div className="space-y-1 text-sm">
                <p>
                  {deliveryLabel}
                  {order.fulfilledAt
                    ? ` el ${formatQuotationDateTime(order.fulfilledAt)}`
                    : ''}
                </p>
                {order.tracking ? (
                  <dl className="space-y-1">
                    {order.tracking.carrier ? (
                      <div>
                        <dt className="text-muted-foreground">Transportista</dt>
                        <dd>{order.tracking.carrier}</dd>
                      </div>
                    ) : null}
                    {order.tracking.number ? (
                      <div>
                        <dt className="text-muted-foreground">Número</dt>
                        <dd>{order.tracking.number}</dd>
                      </div>
                    ) : null}
                    {order.tracking.url ? (
                      <div>
                        <dt className="text-muted-foreground">Seguimiento</dt>
                        <dd>
                          <a
                            href={order.tracking.url}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="underline"
                          >
                            Ver enlace
                          </a>
                        </dd>
                      </div>
                    ) : null}
                  </dl>
                ) : null}
              </div>
            ) : null}
            {order.status === 'cancelled' ? (
              <div className="space-y-1 text-sm">
                <p>
                  Cancelado
                  {order.cancelledAt ? ` el ${formatQuotationDateTime(order.cancelledAt)}` : ''}
                </p>
                {order.cancelReason ? <p>{order.cancelReason}</p> : null}
              </div>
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

      <CancelDialog
        open={cancelOpen}
        onOpenChange={setCancelOpen}
        orderId={order.id}
        status={order.status}
      />
      <FulfillDialog
        open={fulfillOpen}
        onOpenChange={setFulfillOpen}
        orderId={order.id}
        shippingMethod={order.shippingMethod}
        mode="fulfill"
      />
      <FulfillDialog
        open={trackingOpen}
        onOpenChange={setTrackingOpen}
        orderId={order.id}
        shippingMethod={order.shippingMethod}
        mode="tracking"
        initial={order.tracking}
      />
    </>
  )
}

Show.layout = (page: ReactNode) => <AppLayout>{page}</AppLayout>
export default Show
