import type { LucideIcon } from 'lucide-react'

export type DetailAction = {
  id: string
  label: string
  icon: LucideIcon
  href?: string
  onClick?: () => void
  variant?: 'default' | 'destructive'
  /** Variante del botón visible fuera del menú desplegable. */
  buttonVariant?: 'default' | 'outline' | 'ghost'
  hidden?: boolean
  separatorBefore?: boolean
  download?: boolean
  target?: string
  disabled?: boolean
  /** Shown in a tooltip when the action is disabled. */
  disabledReason?: string
}

/** Acciones comunes en pantallas de detalle, en orden fijo. */
export const STANDARD_DETAIL_ACTION_IDS = [
  'edit',
  'pdf',
  'duplicate',
  'delete',
  'retire',
  'archive',
  'void',
  'print',
] as const

function standardActionIndex(id: string): number {
  const index = STANDARD_DETAIL_ACTION_IDS.indexOf(id as (typeof STANDARD_DETAIL_ACTION_IDS)[number])
  return index === -1 ? Number.MAX_SAFE_INTEGER : index
}

function isStandardAction(id: string): boolean {
  return standardActionIndex(id) !== Number.MAX_SAFE_INTEGER
}

/** Ordena acciones estándar y separa las específicas del módulo con un divisor. */
export function organizeDetailActions(actions: DetailAction[]): DetailAction[] {
  const visible = actions.filter((action) => !action.hidden)
  const standard: DetailAction[] = []
  const contextual: DetailAction[] = []

  for (const action of visible) {
    if (isStandardAction(action.id)) {
      standard.push({ ...action, separatorBefore: false })
    } else {
      contextual.push(action)
    }
  }

  standard.sort((a, b) => standardActionIndex(a.id) - standardActionIndex(b.id))

  if (standard.length === 0) {
    return contextual
  }

  if (contextual.length === 0) {
    return standard
  }

  const [firstContextual, ...restContextual] = contextual
  return [
    ...standard,
    { ...firstContextual, separatorBefore: true },
    ...restContextual.map((action) => ({ ...action, separatorBefore: false })),
  ]
}
