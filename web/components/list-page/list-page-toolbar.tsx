import type { ReactNode } from 'react'
import { Input } from '@/components/ui/input'
import { cn } from '@/lib/utils'

type Props = {
  searchValue: string
  onSearchChange: (value: string) => void
  searchPlaceholder: string
  searchId?: string
  inlineFilters?: ReactNode
  filters?: ReactNode
  primaryAction?: ReactNode
  /**
   * En móvil, deja el input de búsqueda en la misma fila que el botón de
   * filtros (búsqueda ocupa el espacio restante, filtros mantiene su tamaño).
   * Por defecto la búsqueda ocupa toda la fila.
   */
  searchInlineOnMobile?: boolean
  className?: string
}

/**
 * Mobile layout (flex-wrap):
 *   Row 1: search (w-full) — o search (flex-1) + filters btn si searchInlineOnMobile
 *   Row 2: inlineFilters (flex-1, caller supplies this class) + filters btn (ml-auto)
 *   Row 3: primaryAction (w-full)
 *
 * Desktop (sm:flex-nowrap, single row):
 *   [Search 320px] [inlineFilters fixed-w OR spacer flex-1] [filters ml-auto] [primaryAction]
 *
 * Each prop is rendered exactly once to avoid duplicate Radix portals.
 */
export function ListPageToolbar({
  searchValue,
  onSearchChange,
  searchPlaceholder,
  searchId = 'list-search',
  inlineFilters,
  filters,
  primaryAction,
  searchInlineOnMobile = false,
  className,
}: Props) {
  return (
    <div className={cn('mb-6 flex flex-wrap items-center gap-3 sm:flex-nowrap', className)}>
      <Input
        id={searchId}
        className={cn(
          'h-10 sm:w-80 sm:flex-none',
          searchInlineOnMobile ? 'min-w-0 flex-1' : 'w-full',
        )}
        value={searchValue}
        onChange={(e) => onSearchChange(e.target.value)}
        placeholder={searchPlaceholder}
      />
      {/* inlineFilters expands (flex-1 from caller) on mobile row 2 and desktop.
          When absent, a desktop-only spacer keeps filters/action right-aligned. */}
      {inlineFilters ? inlineFilters : <div className="hidden sm:block sm:flex-1" />}
      {/* ml-auto pushes the filter button right on desktop; on mobile flex-1
          inlineFilters takes all free space so ml-auto has no visible effect. */}
      {filters ? <div className="ml-auto">{filters}</div> : null}
      {primaryAction ? (
        <div className={cn(
          'w-full [&>*]:w-full sm:w-auto sm:[&>*]:w-auto',
          !filters && 'sm:ml-auto',
        )}>
          {primaryAction}
        </div>
      ) : null}
    </div>
  )
}
