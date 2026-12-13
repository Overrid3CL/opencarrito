import { useEffect, useState, type ReactNode } from 'react'
import { Head, Link } from '@inertiajs/react'
import { Package } from 'lucide-react'
import AppLayout from '@/layouts/AppLayout'
import { PageHeader } from '@/components/page-header'
import { ListPageToolbar } from '@/components/list-page/list-page-toolbar'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { ListPagination } from '@/components/list-pagination'
import { useListReload } from '@/hooks/use-list-reload'
import { formatCLP } from '@/lib/clp'
import { formatWeight } from '@/lib/shipping'
import { describeOptions, type CatalogOption } from '@/lib/product-options'
import { formatQuotationDate } from '@/lib/format-datetime'
import { tableDataRowClassName, tableHeaderRowClassName } from '@/lib/table-styles'
import type { PageProps } from '@/types'

type Item = {
  id: string
  name: string
  price: number
  url: string
  imageUrl: string
  description: string
  maxQuantity: number | null
  weightGrams: number
  options: CatalogOption[]
  archivedAt: string
  updatedAt: string
  active: boolean
}

type LastSync = {
  created: number
  updated: number
  unchanged: number
  archived: number
  total: number
  createdAt: string
}

type Props = PageProps<{
  list: {
    items: Item[]
    total: number
    page: number
    pageSize: number
    query: string
    status: string
    synced: boolean
    lastSync: LastSync | null
    apiKeysUrl: string
    emptyMessage: string
  }
}>

const LIST_ONLY = ['list']

function Index({ list }: Props) {
  const safe = list ?? {
    items: [],
    total: 0,
    page: 1,
    pageSize: 50,
    query: '',
    status: 'active',
    synced: false,
    lastSync: null,
    apiKeysUrl: '/settings/api-keys',
    emptyMessage: '',
  }
  const [query, setQuery] = useState(safe.query)
  const { reload } = useListReload('/catalog', LIST_ONLY)

  useEffect(() => {
    setQuery(safe.query)
  }, [safe.query])

  useEffect(() => {
    const handle = window.setTimeout(() => {
      if (query.trim() === safe.query) return
      reload({ q: query.trim(), status: safe.status, page: 1 })
    }, 300)
    return () => window.clearTimeout(handle)
  }, [query, safe.query, safe.status, reload])

  return (
    <>
      <Head title="Catálogo" />
      <PageHeader
        title="Catálogo"
        description="Los productos y precios que el checkout usa. Se sincroniza desde tu sitio; aquí no se editan."
      />

      {!safe.synced ? (
        <div className="max-w-xl rounded-lg border p-6">
          <Package className="mb-3 size-5 text-muted-foreground" aria-hidden />
          <p className="text-sm">{safe.emptyMessage}</p>
          <Link href={safe.apiKeysUrl} className="mt-3 inline-block text-sm font-medium underline">
            Configuración → API keys
          </Link>
        </div>
      ) : (
        <div className="space-y-4">
          {safe.lastSync ? (
            <p className="text-sm text-muted-foreground">
              Última sincronización {formatQuotationDate(safe.lastSync.createdAt)}: {safe.lastSync.created} nuevos,{' '}
              {safe.lastSync.updated} actualizados, {safe.lastSync.unchanged} sin cambios, {safe.lastSync.archived}{' '}
              archivados. Quedaron {safe.lastSync.total} activos.
            </p>
          ) : null}
          <ListPageToolbar
            searchValue={query}
            onSearchChange={setQuery}
            searchPlaceholder="Buscar por nombre o identificador"
            inlineFilters={
              <Select
                value={safe.status}
                onValueChange={(status) => reload({ q: query.trim(), status, page: 1 })}
              >
                <SelectTrigger className="w-[160px]" aria-label="Estado">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="active">Activos</SelectItem>
                  <SelectItem value="archived">Archivados</SelectItem>
                  <SelectItem value="all">Todos</SelectItem>
                </SelectContent>
              </Select>
            }
          />
          {safe.items.length === 0 ? (
            <p className="text-sm text-muted-foreground">Ningún producto coincide con la búsqueda.</p>
          ) : (
            <div className="overflow-x-auto rounded-lg border">
              <table className="w-full text-sm">
                <thead>
                  <tr className={tableHeaderRowClassName}>
                    <th className="px-3 py-2 text-left font-medium">Identificador</th>
                    <th className="px-3 py-2 text-left font-medium">Nombre</th>
                    <th className="px-3 py-2 text-right font-medium">Precio</th>
                    <th className="px-3 py-2 text-left font-medium">Estado</th>
                  </tr>
                </thead>
                <tbody>
                  {safe.items.map((item) => (
                    <tr key={item.id} className={tableDataRowClassName}>
                      <td className="px-3 py-2 font-mono text-xs">{item.id}</td>
                      <td className="px-3 py-2">
                        {item.name}
                        {item.weightGrams > 0 ? (
                          <p className="text-xs text-muted-foreground">Peso: {formatWeight(item.weightGrams)}</p>
                        ) : null}
                        {describeOptions(item.options).map((line) => (
                          <p key={line} className="text-xs text-muted-foreground">
                            {line}
                          </p>
                        ))}
                      </td>
                      <td className="px-3 py-2 text-right tabular-nums">{formatCLP(item.price)}</td>
                      <td className="px-3 py-2">{item.active ? 'Activo' : 'Archivado'}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
          <ListPagination
            page={safe.page}
            pageSize={safe.pageSize}
            total={safe.total}
            showPageSizeSelector={false}
            onPageChange={(page) => reload({ q: query.trim(), status: safe.status, page })}
            onPageSizeChange={() => undefined}
          />
        </div>
      )}
    </>
  )
}

Index.layout = (page: ReactNode) => <AppLayout>{page}</AppLayout>
export default Index
