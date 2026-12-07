'use client'

import { Link } from '@inertiajs/react'
import type { LucideIcon } from 'lucide-react'
import { ChevronDown } from 'lucide-react'
import { Fragment, type ReactNode } from 'react'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { cn } from '@/lib/utils'
import { organizeDetailActions, type DetailAction } from '@/lib/detail-actions'

export type { DetailAction }

type Props = {
  actions: DetailAction[]
  /** When there are more than two actions, this one stays visible as the primary button. */
  primaryId?: string
  menuLabel?: string
  className?: string
}

function resolveActionButtonVariant(
  action: DetailAction,
  primaryId?: string,
): 'default' | 'outline' | 'ghost' | 'destructive' {
  if (action.variant === 'destructive') return 'destructive'
  if (action.buttonVariant) return action.buttonVariant
  if (action.id === primaryId) return 'default'
  return 'outline'
}

function ActionIcon({ icon: Icon }: { icon: LucideIcon }) {
  return <Icon className="size-4" aria-hidden />
}

function withDisabledTooltip(action: DetailAction, node: ReactNode) {
  if (!action.disabled || !action.disabledReason) {
    return node
  }
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <span
          className="flex flex-1 sm:flex-none"
          // biome-ignore lint/a11y/noNoninteractiveTabindex: permite mostrar el tooltip por teclado sobre un boton deshabilitado
          tabIndex={0}
        >
          {node}
        </span>
      </TooltipTrigger>
      <TooltipContent>{action.disabledReason}</TooltipContent>
    </Tooltip>
  )
}

function ActionButton({
  action,
  variant,
  className,
}: {
  action: DetailAction
  variant: 'default' | 'outline' | 'ghost' | 'destructive'
  className?: string
}) {
  const content = (
    <>
      <ActionIcon icon={action.icon} />
      {action.label}
    </>
  )

  if (action.href) {
    const isInternal = action.href.startsWith('/') && !action.download
    if (isInternal) {
      return withDisabledTooltip(
        action,
        <Button variant={variant} asChild disabled={action.disabled} className={className}>
          <Link href={action.href} target={action.target}>
            {content}
          </Link>
        </Button>,
      )
    }
    return withDisabledTooltip(
      action,
      <Button variant={variant} asChild disabled={action.disabled} className={className}>
        <a
          href={action.href}
          download={action.download || undefined}
          target={action.target}
          rel={action.target === '_blank' ? 'noreferrer' : undefined}
        >
          {content}
        </a>
      </Button>,
    )
  }

  return withDisabledTooltip(
    action,
    <Button variant={variant} onClick={action.onClick} disabled={action.disabled} className={className}>
      {content}
    </Button>,
  )
}

function ActionMenuItem({ action }: { action: DetailAction }) {
  const content = (
    <>
      <ActionIcon icon={action.icon} />
      {action.label}
    </>
  )

  if (action.href) {
    const isInternal = action.href.startsWith('/') && !action.download
    if (isInternal) {
      return withDisabledTooltip(
        action,
        <DropdownMenuItem asChild variant={action.variant} disabled={action.disabled}>
          <Link href={action.href} target={action.target}>
            {content}
          </Link>
        </DropdownMenuItem>,
      )
    }
    return withDisabledTooltip(
      action,
      <DropdownMenuItem asChild variant={action.variant} disabled={action.disabled}>
        <a
          href={action.href}
          download={action.download || undefined}
          target={action.target}
          rel={action.target === '_blank' ? 'noreferrer' : undefined}
        >
          {content}
        </a>
      </DropdownMenuItem>,
    )
  }

  return withDisabledTooltip(
    action,
    <DropdownMenuItem variant={action.variant} onClick={action.onClick} disabled={action.disabled}>
      {content}
    </DropdownMenuItem>,
  )
}

export function DetailActionsMenu({
  actions,
  primaryId,
  menuLabel = 'Acciones',
  className,
}: Props) {
  const visible = organizeDetailActions(actions)
  if (visible.length === 0) return null

  if (visible.length <= 2) {
    return (
      <div className={cn('flex w-full flex-wrap items-center gap-2 sm:w-auto [&>*]:flex-1 sm:[&>*]:flex-none', className)}>
        {visible.map((action) => (
          <ActionButton
            key={action.id}
            action={action}
            variant={resolveActionButtonVariant(action, primaryId)}
            className="flex-1 sm:flex-none"
          />
        ))}
      </div>
    )
  }

  const primary = primaryId ? visible.find((action) => action.id === primaryId) : undefined
  const menuActions = organizeDetailActions(
    primary ? actions.filter((action) => action.id !== primaryId) : actions,
  )

  return (
    <div className={cn('flex w-full flex-wrap items-center gap-2 sm:w-auto [&>*]:flex-1 sm:[&>*]:flex-none', className)}>
      {primary ? (
        <ActionButton
          action={primary}
          variant={resolveActionButtonVariant(primary, primaryId)}
          className="flex-1 sm:flex-none"
        />
      ) : null}
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button variant="outline" className="flex-1 sm:flex-none">
            <ChevronDown className="size-4" aria-hidden />
            {menuLabel}
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" className="w-56">
          {menuActions.map((action) => (
            <Fragment key={action.id}>
              {action.separatorBefore ? <DropdownMenuSeparator /> : null}
              <ActionMenuItem action={action} />
            </Fragment>
          ))}
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
  )
}
