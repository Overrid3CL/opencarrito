import type { ReactNode } from 'react'
import { cn } from '@/lib/utils'

export function AuthFormShell({ children, className }: { children: ReactNode; className?: string }) {
  return <div className={cn('flex w-full flex-col gap-6', className)}>{children}</div>
}
