import { Building2, UserRound } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { cn } from '@/lib/utils'

export const CLIENT_TYPE_PERSONA = 'persona_natural'
export const CLIENT_TYPE_EMPRESA = 'empresa'

export type ClientTypeValue = typeof CLIENT_TYPE_PERSONA | typeof CLIENT_TYPE_EMPRESA | string

export function clientTypeLabel(type: ClientTypeValue): string {
  if (type === CLIENT_TYPE_EMPRESA) return 'Empresa'
  if (type === CLIENT_TYPE_PERSONA) return 'Persona natural'
  return type
}

function isEmpresa(type: ClientTypeValue): boolean {
  return type === CLIENT_TYPE_EMPRESA
}

type ClientTypePillProps = {
  clientType: ClientTypeValue
  className?: string
  showIcon?: boolean
}

export function ClientTypePill({ clientType, className, showIcon = true }: ClientTypePillProps) {
  const empresa = isEmpresa(clientType)
  const label = clientTypeLabel(clientType)
  const Icon = empresa ? Building2 : UserRound

  return (
    <Badge
      variant="outline"
      className={cn(
        'gap-1 font-normal',
        empresa
          ? 'border-indigo-200 bg-indigo-50 text-indigo-800 dark:border-indigo-900 dark:bg-indigo-950/60 dark:text-indigo-200'
          : 'border-slate-200 bg-slate-50 text-slate-700 dark:border-slate-700 dark:bg-slate-900/60 dark:text-slate-200',
        className,
      )}
    >
      {showIcon ? <Icon aria-hidden className="size-3 shrink-0" /> : null}
      {label}
    </Badge>
  )
}
