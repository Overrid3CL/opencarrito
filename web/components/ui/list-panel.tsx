import * as React from 'react'
import { cn } from '@/lib/utils'

function ListPanel({ className, ...props }: React.ComponentProps<'div'>) {
  return (
    <div
      data-slot="list-panel"
      className={cn('overflow-hidden rounded-lg border', className)}
      {...props}
    />
  )
}

function ListPanelHeader({ className, ...props }: React.ComponentProps<'div'>) {
  return (
    <div
      data-slot="list-panel-header"
      className={cn('px-4 py-3 space-y-1', className)}
      {...props}
    />
  )
}

function ListPanelHeaderRow({ className, ...props }: React.ComponentProps<'div'>) {
  return (
    <div
      data-slot="list-panel-header-row"
      className={cn('flex items-center justify-between gap-3', className)}
      {...props}
    />
  )
}

function ListPanelTitle({ className, ...props }: React.ComponentProps<'p'>) {
  return (
    <p
      data-slot="list-panel-title"
      className={cn('text-base font-semibold leading-snug', className)}
      {...props}
    />
  )
}

function ListPanelDescription({ className, ...props }: React.ComponentProps<'p'>) {
  return (
    <p
      data-slot="list-panel-description"
      className={cn('text-sm text-muted-foreground', className)}
      {...props}
    />
  )
}

function ListPanelItems({ className, ...props }: React.ComponentProps<'ul'>) {
  return (
    <ul
      data-slot="list-panel-items"
      className={cn('divide-y border-t-2', className)}
      {...props}
    />
  )
}

function ListPanelItem({ className, ...props }: React.ComponentProps<'li'>) {
  return (
    <li
      data-slot="list-panel-item"
      className={cn('px-4 py-3 text-sm', className)}
      {...props}
    />
  )
}

export {
  ListPanel,
  ListPanelHeader,
  ListPanelHeaderRow,
  ListPanelTitle,
  ListPanelDescription,
  ListPanelItems,
  ListPanelItem,
}
