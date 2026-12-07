import { ArrowDown, ArrowUp, ArrowUpDown as ArrowsSort } from 'lucide-react'
import { ariaSort, nextSort, type SortState } from '@/lib/list-sort'
import { tableHeadCellClassName } from '@/lib/table-styles'
import { cn } from '@/lib/utils'

type Props = {
  /** Clave pública de la columna; tiene que existir en el `ListSort` del servidor. */
  column: string
  sort: SortState
  onSort: (next: SortState) => void
  children: React.ReactNode
  align?: 'left' | 'right'
  className?: string
}

/**
 * Cabecera de tabla que ordena al hacer clic.
 *
 * Es un `<th scope="col">` con un `<button>` dentro, y no un `<th>` clicable:
 * así se alcanza con el tabulador, responde a Enter y Espacio sin código extra
 * y se anuncia como control. `aria-sort` cuenta el estado a un lector de
 * pantalla, que si no solo vería cambiar el ícono.
 *
 * La flecha vive siempre en el marcado —tenue cuando la columna no es la
 * activa— para que el ancho de la columna no salte al ordenar.
 */
export function SortableHeader({
  column,
  sort,
  onSort,
  children,
  align = 'left',
  className,
}: Props) {
  const active = sort.by === column
  const Icon = !active ? ArrowsSort : sort.dir === 'asc' ? ArrowUp : ArrowDown

  return (
    <th
      scope="col"
      aria-sort={ariaSort(sort, column)}
      className={cn(tableHeadCellClassName, 'p-0', className)}
    >
      <button
        type="button"
        onClick={() => onSort(nextSort(sort, column))}
        className={cn(
          'flex w-full items-center gap-1.5 px-4 py-2.5 text-left transition-colors hover:text-foreground focus-visible:outline-none focus-visible:ring-3 focus-visible:ring-ring/50 lg:py-3',
          align === 'right' && 'justify-end text-right',
          active && 'font-medium text-foreground',
        )}
      >
        <span>{children}</span>
        <Icon
          className={cn('size-3.5 shrink-0', active ? 'text-foreground' : 'opacity-40')}
          aria-hidden
        />
      </button>
    </th>
  )
}
