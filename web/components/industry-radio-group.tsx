import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { cn } from '@/lib/utils'
import type { IndustryOption } from '@/types'

type Props = {
  industries: IndustryOption[]
  value: string
  onValueChange: (code: string) => void
  /** Id del elemento que etiqueta al grupo (aria-labelledby). */
  labelId: string
  name?: string
  invalid?: boolean
  disabled?: boolean
  className?: string
}

/**
 * Selector de rubro (industria): una opción por perfil de
 * `internal/platform/industry`, con su descripción. Lo usan el alta de la
 * organización y Configuración > General.
 */
export function IndustryRadioGroup({
  industries,
  value,
  onValueChange,
  labelId,
  name,
  invalid,
  disabled,
  className,
}: Props) {
  return (
    <RadioGroup
      aria-labelledby={labelId}
      aria-invalid={invalid}
      className={cn('grid gap-3 sm:grid-cols-2', className)}
      value={value}
      onValueChange={onValueChange}
      name={name}
      disabled={disabled}
    >
      {industries.map((option) => {
        const itemId = `${labelId}-${option.code}`
        const selected = value === option.code
        return (
          <label
            key={option.code}
            htmlFor={itemId}
            className={cn(
              'flex cursor-pointer items-start gap-3 rounded-lg border p-4 text-left transition-colors',
              'hover:bg-accent/40 has-[button:focus-visible]:ring-3 has-[button:focus-visible]:ring-ring/50',
              selected ? 'border-primary bg-accent/40' : 'border-input',
              disabled && 'cursor-not-allowed opacity-60',
            )}
          >
            <RadioGroupItem
              id={itemId}
              value={option.code}
              // El componente compartido estiliza el punto con `data-checked`,
              // pero Radix emite `data-state`: se corrige aquí para no tocar el
              // ui/ que comparten otros formularios.
              className="mt-0.5 data-[state=checked]:border-primary data-[state=checked]:bg-primary"
            />
            <span className="grid flex-1 gap-1">
              <span className="text-sm font-medium leading-none">{option.label}</span>
              {option.description ? (
                <span className="text-sm text-muted-foreground">{option.description}</span>
              ) : null}
            </span>
          </label>
        )
      })}
    </RadioGroup>
  )
}
