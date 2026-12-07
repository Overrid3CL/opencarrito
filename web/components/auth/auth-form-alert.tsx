import { cn } from '@/lib/utils'

export function AuthFormAlert({ children, className }: { children: React.ReactNode; className?: string }) {
  return <p className={cn('text-center text-sm text-destructive', className)}>{children}</p>
}
