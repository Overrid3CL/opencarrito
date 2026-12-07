import type { ReactNode } from 'react'
import { ListFilter } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'

type Props = {
  open: boolean
  onOpenChange: (open: boolean) => void
  activeCount?: number
  onApply: () => void
  onClear?: () => void
  applyLabel?: string
  children: ReactNode
}

export function ListFiltersPopover({
  open,
  onOpenChange,
  activeCount = 0,
  onApply,
  onClear,
  applyLabel = 'Aplicar',
  children,
}: Props) {
  const showBadge = activeCount > 0

  return (
    <Popover open={open} onOpenChange={onOpenChange}>
      <PopoverTrigger asChild>
        <Button type="button" variant="outline" className="shrink-0 gap-1.5" aria-label="Filtros">
          <ListFilter className="size-4" aria-hidden />
          Filtros
          {showBadge ? (
            <Badge
              variant="default"
              className="flex size-4 items-center justify-center rounded-full p-0 text-[10px]"
            >
              {activeCount > 9 ? '9+' : activeCount}
            </Badge>
          ) : null}
        </Button>
      </PopoverTrigger>
      <PopoverContent align="end" className="w-80 gap-0 p-0">
        <div className="space-y-4 p-4">{children}</div>
        <div className="flex flex-col gap-2 border-t p-3">
          <Button type="button" className="w-full" onClick={onApply}>
            {applyLabel}
          </Button>
          {onClear ? (
            <Button type="button" variant="link" className="h-auto w-full p-0 text-sm" onClick={onClear}>
              Limpiar filtros
            </Button>
          ) : null}
        </div>
      </PopoverContent>
    </Popover>
  )
}
