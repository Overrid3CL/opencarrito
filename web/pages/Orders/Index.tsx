import { useEffect, useState, type ReactNode } from 'react'
import { Head, Link } from '@inertiajs/react'
import { ShoppingBag } from 'lucide-react'
import AppLayout from '@/layouts/AppLayout'
import { PageHeader } from '@/components/page-header'
import { ListPageToolbar } from '@/components/list-page/list-page-toolbar'
import { ListPagination } from '@/components/list-pagination'
import { Badge } from '@/components/ui/badge'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { useListReload } from '@/hooks/use-list-reload'
import { formatCLP } from '@/lib/clp'
import { formatQuotationDateTime } from '@/lib/format-datetime'
import {
  EMPTY_ORDERS_MESSAGE,
  FULFILLMENT_FILTER_LABELS,
  INVOICE_BADGE_LABEL,
  INVOICE_FILTER_LABELS,
  ORDER_STATUS_LABELS,
  STORE_SETTINGS_HREF,
  STORE_SETTINGS_LABEL,
  TEST_MODE_NOTICE,
  fulfillmentLabel,
  orderStatusLabel,
} from '@/lib/orders'
import { tableDataRowClassName, tableHeaderRowClassName } from '@/lib/table-styles'
import type { PageProps } from '@/types'

type OrderRow = {
  id: string
  number: number
  status: keyof typeof ORDER_STATUS_LABELS
  total: number
  customerName: string
  customerEmail: string
  needsReview: boolean
  createdAt: string
  fulfillmentStatus: string
  shippingMethod: string
  hasInvoice: boolean
}

type Filters = {
  mode: 'live' | 'test'
  status: string
  fulfillment: string
  review: boolean
  invoice: boolean
  q: string
}

type Props = PageProps<{
  orders: OrderRow[]
  filters: Filters
  pagination: { page: number; perPage: number; total: number }
}>

const LIST_ONLY = ['orders', 'filters', 'pagination']

function Index({ orders, filters, pagination }: Props) {
  const rows = orders ?? []
  const mode: Filters['mode'] = filters?.mode === 'test' ? 'test' : 'live'
  const status = filters?.status ?? ''
  const fulfillment = filters?.fulfillment ?? ''
  const review = Boolean(filters?.review)
  const invoice = Boolean(filters?.invoice)
  const filterQ = filters?.q ?? ''
  const current: Filters = { mode, status, fulfillment, review, invoice, q: filterQ }
  const page = pagination ?? { page: 1, perPage: 25, total: 0 }
  const [query, setQuery] = useState(filterQ)
  const { reload } = useListReload('/orders', LIST_ONLY)

  useEffect(() => {
    setQuery(filterQ)
  }, [filterQ])

  useEffect(() => {
    const handle = window.setTimeout(() => {
      if (query.trim() === filterQ) return
      reload(listParams({ mode, status, fulfillment, review, invoice, q: filterQ }, 1, query.trim()))
    }, 300)
    return () => window.clearTimeout(handle)
  }, [query, filterQ, mode, status, fulfillment, review, invoice, reload])

  const unfiltered =
    current.q === '' &&
    current.status === '' &&
    current.fulfillment === '' &&
    !current.review &&
    !current.invoice
  const showInstall = rows.length === 0 && unfiltered

  return (
    <>
      <Head title="Pedidos" />
      <PageHeader
        title="Pedidos"
        description="Los pedidos de la tienda, del más reciente al más antiguo."
      />

      <div className="mb-4 flex flex-wrap items-center gap-3">
        <Select
          value={current.mode}
          onValueChange={(mode) =>
            reload(
              listParams({ ...current, mode: mode === 'test' ? 'test' : 'live' }, 1, query.trim()),
            )
          }
        >
          <SelectTrigger className="w-[180px]" aria-label="Reales o de prueba">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="live">Reales</SelectItem>
            <SelectItem value="test">De prueba</SelectItem>
          </SelectContent>
        </Select>
      </div>

      {current.mode === 'test' ? (
        <p
          role="status"
          className="mb-4 rounded-lg border bg-muted px-4 py-3 text-sm text-foreground"
        >
          {TEST_MODE_NOTICE}
        </p>
      ) : null}

      {showInstall ? (
        <div className="max-w-xl rounded-lg border p-6">
          <ShoppingBag className="mb-3 size-5 text-muted-foreground" aria-hidden />
          <p className="text-sm">{EMPTY_ORDERS_MESSAGE}</p>
          <Link
            href={STORE_SETTINGS_HREF}
            className="mt-3 inline-block text-sm font-medium underline"
          >
            {STORE_SETTINGS_LABEL}
          </Link>
        </div>
      ) : (
        <div className="space-y-4">
          <ListPageToolbar
            searchValue={query}
            onSearchChange={setQuery}
            searchPlaceholder="Número, nombre o correo"
            inlineFilters={
              <>
                <Select
                  value={current.status || 'all'}
                  onValueChange={(status) =>
                    reload(
                      listParams(
                        { ...current, status: status === 'all' ? '' : status },
                        1,
                        query.trim(),
                      ),
                    )
                  }
                >
                  <SelectTrigger className="w-[200px]" aria-label="Estado">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">Todos los estados</SelectItem>
                    {Object.entries(ORDER_STATUS_LABELS).map(([value, label]) => (
                      <SelectItem key={value} value={value}>
                        {label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <Select
                  value={current.fulfillment || 'all'}
                  onValueChange={(fulfillment) =>
                    reload(
                      listParams(
                        {
                          ...current,
                          fulfillment: fulfillment === 'all' ? '' : fulfillment,
                        },
                        1,
                        query.trim(),
                      ),
                    )
                  }
                >
                  <SelectTrigger className="w-[180px]" aria-label="Entrega">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {Object.entries(FULFILLMENT_FILTER_LABELS).map(([value, label]) => (
                      <SelectItem key={value || 'all'} value={value || 'all'}>
                        {label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <Select
                  value={current.review ? 'review' : 'all'}
                  onValueChange={(review) =>
                    reload(listParams({ ...current, review: review === 'review' }, 1, query.trim()))
                  }
                >
                  <SelectTrigger className="w-[180px]" aria-label="Revisión">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">Todos</SelectItem>
                    <SelectItem value="review">Por revisar</SelectItem>
                  </SelectContent>
                </Select>
                <Select
                  value={current.invoice ? 'invoice' : 'all'}
                  onValueChange={(value) =>
                    reload(listParams({ ...current, invoice: value === 'invoice' }, 1, query.trim()))
                  }
                >
                  <SelectTrigger className="w-[180px]" aria-label="Factura">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">{INVOICE_FILTER_LABELS.all}</SelectItem>
                    <SelectItem value="invoice">{INVOICE_FILTER_LABELS.invoice}</SelectItem>
                  </SelectContent>
                </Select>
              </>
            }
          />
          {rows.length === 0 ? (
            <p className="text-sm text-muted-foreground">Ningún pedido coincide con la búsqueda.</p>
          ) : (
            <div className="overflow-x-auto rounded-lg border">
              <table className="w-full text-sm">
                <thead>
                  <tr className={tableHeaderRowClassName}>
                    <th className="px-3 py-2 text-left font-medium">Número</th>
                    <th className="px-3 py-2 text-left font-medium">Fecha</th>
                    <th className="px-3 py-2 text-left font-medium">Comprador</th>
                    <th className="px-3 py-2 text-left font-medium">Correo</th>
                    <th className="px-3 py-2 text-right font-medium">Total</th>
                    <th className="px-3 py-2 text-left font-medium">Estado</th>
                    <th className="px-3 py-2 text-left font-medium">Entrega</th>
                  </tr>
                </thead>
                <tbody>
                  {rows.map((order) => (
                    <tr key={order.id} className={tableDataRowClassName}>
                      <td className="px-3 py-2">
                        <Link
                          href={`/orders/${order.id}`}
                          className="font-medium underline-offset-4 hover:underline"
                        >
                          {order.number}
                        </Link>
                        {order.needsReview ? (
                          <Badge variant="destructive" className="ml-2">
                            Revisión
                          </Badge>
                        ) : null}
                        {order.hasInvoice ? (
                          <Badge variant="secondary" className="ml-2">
                            {INVOICE_BADGE_LABEL}
                          </Badge>
                        ) : null}
                      </td>
                      <td className="px-3 py-2 whitespace-nowrap">
                        {formatQuotationDateTime(order.createdAt)}
                      </td>
                      <td className="px-3 py-2">{order.customerName}</td>
                      <td className="px-3 py-2">{order.customerEmail}</td>
                      <td className="px-3 py-2 text-right tabular-nums">
                        {formatCLP(order.total)}
                      </td>
                      <td className="px-3 py-2">{orderStatusLabel(order.status)}</td>
                      <td className="px-3 py-2">
                        {fulfillmentLabel(
                          order.status,
                          order.fulfillmentStatus,
                          order.shippingMethod,
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
          <ListPagination
            page={page.page}
            pageSize={page.perPage}
            total={page.total}
            showPageSizeSelector={false}
            onPageChange={(next) => reload(listParams(current, next, query.trim()))}
            onPageSizeChange={() => undefined}
          />
        </div>
      )}
    </>
  )
}

function listParams(filters: Filters, page: number, q: string) {
  return {
    mode: filters.mode === 'test' ? 'test' : 'live',
    status: filters.status,
    fulfillment: filters.fulfillment,
    review: filters.review ? '1' : '',
    invoice: filters.invoice ? '1' : '',
    q,
    page,
  }
}

Index.layout = (page: ReactNode) => <AppLayout>{page}</AppLayout>
export default Index
