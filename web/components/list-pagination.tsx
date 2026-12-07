import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { LIST_PAGE_SIZE_OPTIONS } from '@/lib/list-pagination'
import { cn } from '@/lib/utils'

type Props = {
  page: number
  pageSize: number
  total: number
  onPageChange: (page: number) => void
  onPageSizeChange: (pageSize: number) => void
  className?: string
  /** Oculta el selector de tamaño (p. ej. tablas embebidas en fichas sin soporte en backend). */
  showPageSizeSelector?: boolean
  /** Tamaños ofrecidos. Por defecto los del listado de servidor. */
  pageSizeOptions?: readonly number[]
  /** Id del selector, para que dos paginadores en la misma página no colisionen. */
  pageSizeId?: string
}

export function ListPagination({
  page,
  pageSize,
  total,
  onPageChange,
  onPageSizeChange,
  className,
  showPageSizeSelector = true,
  pageSizeOptions = LIST_PAGE_SIZE_OPTIONS,
  pageSizeId = 'list-page-size',
}: Props) {
  const totalPages = Math.max(1, Math.ceil(total / pageSize))

  return (
    <div
      className={cn(
        'mt-4 flex flex-wrap items-center justify-between gap-3 text-sm text-muted-foreground',
        className,
      )}
    >
      <div className="flex flex-wrap items-center gap-3">
        <span>
          {total} en total · página {page} de {totalPages}
        </span>
        {showPageSizeSelector ? (
          <div className="flex items-center gap-2">
            <Label htmlFor={pageSizeId} className="sr-only">
              Registros por página
            </Label>
            <Select
              value={String(pageSize)}
              onValueChange={(value) => onPageSizeChange(Number.parseInt(value, 10))}
            >
              <SelectTrigger id={pageSizeId} className="w-[5.5rem] bg-background">
                <SelectValue />
              </SelectTrigger>
              <SelectContent align="start">
                <SelectGroup>
                  {pageSizeOptions.map((size) => (
                    <SelectItem key={size} value={String(size)}>
                      {size}
                    </SelectItem>
                  ))}
                </SelectGroup>
              </SelectContent>
            </Select>
            <span className="whitespace-nowrap">por página</span>
          </div>
        ) : null}
      </div>
      <div className="flex gap-2">
        <Button
          type="button"
          variant="outline"
          disabled={page <= 1}
          onClick={() => onPageChange(page - 1)}
        >
          Anterior
        </Button>
        <Button
          type="button"
          variant="outline"
          disabled={page >= totalPages}
          onClick={() => onPageChange(page + 1)}
        >
          Siguiente
        </Button>
      </div>
    </div>
  )
}
